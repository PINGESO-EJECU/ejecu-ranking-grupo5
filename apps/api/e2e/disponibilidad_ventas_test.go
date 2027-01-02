//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestConsultasSeRecuperanCuandoVuelveG9(t *testing.T) {
	productos := servidorProductosConCostos(t)
	venta := ventaConfirmada(idVenta1, "2026-11-10T12:00:00Z",
		detalleVenta(idCafe, "Cafe", 3, 2500, 1500))
	ventas := servidorVentasG9(t, [][]map[string]any{{venta}}, nil)

	var caido atomic.Bool
	g9 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if caido.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		ventas.Config.Handler.ServeHTTP(w, r)
	}))
	t.Cleanup(g9.Close)
	t.Cleanup(iniciar(t, "test", baseDePrueba(t), "PRODUCTOS_URL="+productos.URL, "VENTAS_URL="+g9.URL))

	const periodo = "?desde=2026-11-10&hasta=2026-11-10"
	for _, ruta := range []string{"/api/v1/rankings/productos", "/api/v1/rentabilidad/total"} {
		t.Run(ruta, func(t *testing.T) {
			antes := consultarJSON[json.RawMessage](t, ruta+periodo)
			caido.Store(true)
			cuerpo := consultar(t, ruta+periodo, http.StatusServiceUnavailable)
			caido.Store(false)
			var problema struct {
				Status int    `json:"status"`
				Detail string `json:"detail"`
			}
			if err := json.Unmarshal([]byte(cuerpo), &problema); err != nil {
				t.Fatalf("respuesta de error: %v", err)
			}
			if problema.Status != http.StatusServiceUnavailable || problema.Detail == "" {
				t.Fatalf("la respuesta debe indicar que el proveedor no está disponible: %s", cuerpo)
			}
			despues := consultarJSON[json.RawMessage](t, ruta+periodo)
			if string(antes) != string(despues) {
				t.Fatalf("la respuesta tras recuperarse G9 cambió: antes %s, después %s", antes, despues)
			}
		})
	}
}

func TestRentabilidadRechazaVentasInconsistentesDeG9(t *testing.T) {
	const fecha = "2026-11-13"
	const listado = "/api/ventas"
	const detalle = listado + "/" + idVenta1
	consulta := "/api/v1/rentabilidad/total?desde=" + fecha + "&hasta=" + fecha
	venta := ventaConfirmada(idVenta1, fecha+"T15:00:00Z",
		detalleVenta(idCafe, "Cafe", 3, 2500, 1500))
	ventas := servidorVentasG9(t, [][]map[string]any{{venta}}, nil)
	productos := servidorProductosConCostos(t)
	base := baseDePrueba(t)
	conexion, err := pgx.Connect(t.Context(), base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conexion.Close(context.Background()) })

	const contarResultados = `
		SELECT count(*) FROM resultados_analiticos
		WHERE tipo = 'rentabilidad'
		  AND (desde AT TIME ZONE 'America/Santiago')::date = $1::text::date
	`
	filasGuardadas := func(t *testing.T) int {
		t.Helper()
		var total int
		if err := conexion.QueryRow(t.Context(), contarResultados, fecha).Scan(&total); err != nil {
			t.Fatal(err)
		}
		return total
	}

	for _, caso := range []struct {
		nombre string
		ruta   string
		pagina string
		cuerpo string
	}{
		{"paginación inválida", listado, "1", `{"pagina":2,"tamano":100,"total":0,"items":[]}`},
		{"venta sin identificador", listado, "1", `{"pagina":1,"tamano":100,"total":1,"items":[{"estado":"emitida","fecha":"2026-11-13T15:00:00Z"}]}`},
		{"segunda página vacía", listado, "2", `{"pagina":2,"tamano":1,"total":2,"items":[]}`},
		{"detalle con JSON inválido", detalle, "", `{"id":`},
		{"detalle de otra venta", detalle, "", `{"id":"` + idVenta2 + `","estado":"confirmada"}`},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			antes := filasGuardadas(t)
			var respuestaEnviada atomic.Bool
			g9 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				pagina := r.URL.Query().Get("pagina")
				switch {
				case r.URL.Path == caso.ruta && pagina == caso.pagina:
					respuestaEnviada.Store(true)
					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(w, caso.cuerpo)
				case caso.pagina == "2" && r.URL.Path == listado && pagina == "1":
					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(w, `{"pagina":1,"tamano":1,"total":2,"items":[{"id":"`+
						idVenta1+`","estado":"emitida","fecha":"2026-11-13T15:00:00Z"}]}`)
				default:
					ventas.Config.Handler.ServeHTTP(w, r)
				}
			}))
			t.Cleanup(g9.Close)
			t.Cleanup(iniciar(t, "test", base, "PRODUCTOS_URL="+productos.URL, "VENTAS_URL="+g9.URL))

			consultar(t, consulta, http.StatusServiceUnavailable)
			if !respuestaEnviada.Load() {
				t.Fatal("G5 no llegó a recibir la respuesta inconsistente preparada para este caso")
			}
			if despues := filasGuardadas(t); despues != antes {
				t.Fatalf("se guardó un resultado parcial: %d filas antes, %d después", antes, despues)
			}
		})
	}
}
