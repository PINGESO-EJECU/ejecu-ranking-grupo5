//go:build e2e

package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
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
