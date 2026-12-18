//go:build e2e

package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/api"
)

func TestRentabilidadBinarioReal(t *testing.T) {
	productos := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"productos": []map[string]any{
				{"id": "11111111-1111-4111-8111-111111111111", "sku": "A-1", "departamento_id": "d1", "nombre": "Cafe", "costo_unitario": 0, "tipo_impuesto": "afecto", "permite_venta": true, "activo": true},
				{"id": "22222222-2222-4222-8222-222222222222", "sku": "B-1", "departamento_id": "d1", "nombre": "Te", "costo_unitario": 0, "tipo_impuesto": "afecto", "permite_venta": true, "activo": true},
			},
			"total": 2,
		})
	}))
	defer productos.Close()

	ventas := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("desplazamiento") != "0" {
			_ = json.NewEncoder(w).Encode([]any{})
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{{
			"id": "venta-1", "vendedor_id": "v1", "fecha": "2026-11-10T12:00:00Z",
			"medio_pago": "efectivo", "estado": "confirmada", "total": 340000,
			"detalles": []map[string]any{
				{"producto_id": "11111111-1111-4111-8111-111111111111", "nombre": "Cafe", "cantidad": 84, "precio_unitario": 2500, "costo_unitario": 1500, "subtotal": 210000},
				{"producto_id": "22222222-2222-4222-8222-222222222222", "nombre": "Te", "cantidad": 52, "precio_unitario": 2500, "costo_unitario": 0, "subtotal": 130000},
			},
		}})
	}))
	defer ventas.Close()

	cerrar := iniciar(t, "test", baseDePrueba(t), "PRODUCTOS_URL="+productos.URL, "VENTAS_URL="+ventas.URL)
	t.Cleanup(cerrar)
	consultar(t, "/readyz", http.StatusOK)

	const ranking = "/api/v1/rankings/productos"
	const margen = "/api/v1/rentabilidad/productos"
	const total = "/api/v1/rentabilidad/total"
	const conVentas = "?desde=2026-11-10&hasta=2026-11-10"
	const sinVentas = "?desde=2026-11-11&hasta=2026-11-11"
	const invertido = "?desde=2026-11-11&hasta=2026-11-10"

	t.Run("ranking ordenado y limite", func(t *testing.T) {
		filas := consultarJSON[[]api.RankingProducto](t, ranking+conVentas)
		if len(filas) != 2 || filas[0].Posicion != 1 || filas[1].Posicion != 2 ||
			filas[0].UnidadesVendidas != 84 || filas[1].UnidadesVendidas != 52 {
			t.Fatalf("ranking inesperado: %+v", filas)
		}
		limitadas := consultarJSON[[]api.RankingProducto](t, ranking+conVentas+"&limite=1")
		if len(limitadas) != 1 || limitadas[0].ProductoID != filas[0].ProductoID {
			t.Fatalf("el limite debe conservar solo el primer producto: %+v", limitadas)
		}
	})

	t.Run("margen y porcentaje opcional", func(t *testing.T) {
		filas := consultarJSON[[]map[string]json.RawMessage](t, margen+conVentas)
		if len(filas) != 2 || filas[0]["margen_porcentaje"] != nil || filas[1]["margen_porcentaje"] != nil {
			t.Fatalf("el porcentaje debe omitirse por defecto: %v", filas)
		}
		filas = consultarJSON[[]map[string]json.RawMessage](t, margen+conVentas+"&incluir_porcentaje=true")
		if len(filas) != 2 || string(filas[0]["margen_clp"]) != "84000" ||
			string(filas[0]["margen_porcentaje"]) != "40" ||
			string(filas[1]["costos_clp"]) != "null" || string(filas[1]["margen_clp"]) != "null" ||
			string(filas[1]["margen_porcentaje"]) != "null" {
			t.Fatalf("margenes incorrectos con costo conocido y desconocido: %v", filas)
		}
	})

	t.Run("total incompleto y periodo vacio", func(t *testing.T) {
		resumen := consultarJSON[map[string]json.RawMessage](t, total+conVentas)
		if string(resumen["ingresos_totales_clp"]) != "340000" ||
			string(resumen["costos_totales_clp"]) != "null" || string(resumen["resultado_total_clp"]) != "null" {
			t.Fatalf("el total con costo faltante debe conservar ingresos: %v", resumen)
		}
		resumen = consultarJSON[map[string]json.RawMessage](t, total+sinVentas)
		if string(resumen["ingresos_totales_clp"]) != "0" ||
			string(resumen["costos_totales_clp"]) != "0" || string(resumen["resultado_total_clp"]) != "0" {
			t.Fatalf("el periodo vacio debe devolver ceros: %v", resumen)
		}
		for _, ruta := range []string{ranking, margen} {
			filas := consultarJSON[[]json.RawMessage](t, ruta+sinVentas)
			if filas == nil || len(filas) != 0 {
				t.Fatalf("%s debe devolver una lista vacia: %v", ruta, filas)
			}
		}
	})

	t.Run("rango invertido", func(t *testing.T) {
		for _, ruta := range []string{ranking, margen, total} {
			cuerpo := consultar(t, ruta+invertido, http.StatusBadRequest)
			var problema struct {
				Status int    `json:"status"`
				Detail string `json:"detail"`
			}
			if err := json.Unmarshal([]byte(cuerpo), &problema); err != nil {
				t.Fatalf("%s: %v", ruta, err)
			}
			if problema.Status != http.StatusBadRequest || problema.Detail == "" {
				t.Fatalf("%s debe explicar el error: %s", ruta, cuerpo)
			}
		}
	})
}

func consultarJSON[T any](t *testing.T, ruta string) T {
	t.Helper()
	cuerpo := consultar(t, ruta, http.StatusOK)
	var salida T
	if err := json.Unmarshal([]byte(cuerpo), &salida); err != nil {
		t.Fatalf("%s: %v", ruta, err)
	}
	return salida
}

const (
	idCafe = "11111111-1111-4111-8111-111111111111"
	idTe   = "22222222-2222-4222-8222-222222222222"
	idPan  = "33333333-3333-4333-8333-333333333333"
)

func detalleVenta(productoID, nombre string, cantidad, precio, costo int64) map[string]any {
	return map[string]any{
		"producto_id": productoID, "nombre": nombre, "cantidad": cantidad,
		"precio_unitario": precio, "costo_unitario": costo, "subtotal": cantidad * precio,
	}
}

func ventaConfirmada(id, fecha string, detalles ...map[string]any) map[string]any {
	var total int64
	for _, detalle := range detalles {
		total += detalle["subtotal"].(int64)
	}
	return map[string]any{
		"id": id, "vendedor_id": "v1", "fecha": fecha, "medio_pago": "efectivo",
		"estado": "confirmada", "total": total, "detalles": detalles,
	}
}

// servidorVentasPaginado simula un G9 que repite una venta entre la página 0 y
// la siguiente. La página 0 trae 100 ventas para que el cliente pida la
// próxima: 99 posteriores a todos los períodos consultados y venta-1. La
// página siguiente repite venta-1 y agrega venta-2.
func servidorVentasPaginado(t *testing.T, segundaPagina *atomic.Int32) *httptest.Server {
	t.Helper()
	venta1 := ventaConfirmada("venta-1", "2026-11-10T15:00:00Z",
		detalleVenta(idCafe, "Cafe", 10, 2500, 1500),
		detalleVenta(idTe, "Te", 4, 2000, 800),
	)
	venta2 := ventaConfirmada("venta-2", "2026-11-10T12:00:00Z",
		detalleVenta(idTe, "Te", 8, 2000, 800),
		detalleVenta(idPan, "Pan", 3, 1000, 700),
	)
	primera := make([]map[string]any, 0, 100)
	for i := 1; i <= 99; i++ {
		primera = append(primera, ventaConfirmada(fmt.Sprintf("relleno-%03d", i), "2026-11-12T12:00:00Z",
			detalleVenta(idPan, "Pan", 1, 1000, 700),
		))
	}
	primera = append(primera, venta1)

	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var lote []map[string]any
		switch r.URL.Query().Get("desplazamiento") {
		case "0":
			lote = primera
		case "100":
			segundaPagina.Add(1)
			lote = []map[string]any{venta1, venta2}
		default:
			lote = []map[string]any{}
		}
		_ = json.NewEncoder(w).Encode(lote)
	}))
	t.Cleanup(servidor.Close)
	return servidor
}

func servidorProductosConCostos(t *testing.T) *httptest.Server {
	t.Helper()
	producto := func(id, sku, nombre string, costo int64) map[string]any {
		return map[string]any{
			"id": id, "sku": sku, "departamento_id": "d1", "nombre": nombre, "costo_unitario": costo,
			"tipo_impuesto": "afecto", "permite_venta": true, "activo": true,
		}
	}
	cuerpo, err := json.Marshal(map[string]any{
		"productos": []map[string]any{
			producto(idCafe, "A-1", "Cafe", 1500),
			producto(idTe, "B-1", "Te", 800),
			producto(idPan, "C-1", "Pan", 700),
		},
		"total": 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(cuerpo)
	}))
	t.Cleanup(servidor.Close)
	return servidor
}

type margenInforme struct {
	Nombre           string   `json:"nombre"`
	IngresosCLP      int64    `json:"ingresos_clp"`
	CostosCLP        *int64   `json:"costos_clp"`
	MargenCLP        *int64   `json:"margen_clp"`
	MargenPorcentaje *float64 `json:"margen_porcentaje"`
}

type totalInforme struct {
	IngresosTotalesCLP int64  `json:"ingresos_totales_clp"`
	CostosTotalesCLP   *int64 `json:"costos_totales_clp"`
	ResultadoTotalCLP  *int64 `json:"resultado_total_clp"`
}

func textoEntero(valor *int64) string {
	if valor == nil {
		return "null"
	}
	return strconv.FormatInt(*valor, 10)
}

func textoPorcentaje(valor *float64) string {
	if valor == nil {
		return "null"
	}
	return strconv.FormatFloat(*valor, 'f', -1, 64)
}

// seccionPeriodo describe un período válido sin ids ni fechas absolutas.
func seccionPeriodo(t *testing.T, titulo, consulta string) string {
	t.Helper()
	var informe strings.Builder
	fmt.Fprintf(&informe, "\n## %s\n\n### Ranking por unidades\n\n", titulo)
	ranking := consultarJSON[[]api.RankingProducto](t, "/api/v1/rankings/productos"+consulta)
	if len(ranking) == 0 {
		informe.WriteString("- Sin productos\n")
	}
	for _, fila := range ranking {
		fmt.Fprintf(&informe, "%d. %s: %d unidades\n", fila.Posicion, fila.Nombre, fila.UnidadesVendidas)
	}
	informe.WriteString("\n### Margen por producto\n\n")
	margenes := consultarJSON[[]margenInforme](t, "/api/v1/rentabilidad/productos"+consulta+"&incluir_porcentaje=true")
	if len(margenes) == 0 {
		informe.WriteString("- Sin productos\n")
	}
	for _, fila := range margenes {
		fmt.Fprintf(&informe, "- %s: ingresos %d, costos %s, margen %s, porcentaje %s\n", fila.Nombre,
			fila.IngresosCLP, textoEntero(fila.CostosCLP), textoEntero(fila.MargenCLP), textoPorcentaje(fila.MargenPorcentaje))
	}
	total := consultarJSON[totalInforme](t, "/api/v1/rentabilidad/total"+consulta)
	fmt.Fprintf(&informe, "\n### Total\n\n- Ingresos %d, costos %s, resultado %s\n",
		total.IngresosTotalesCLP, textoEntero(total.CostosTotalesCLP), textoEntero(total.ResultadoTotalCLP))
	return informe.String()
}

// TestRentabilidadVentaRepetidaEntrePaginas comprueba que una venta entregada
// en dos páginas de G9 se cuenta una sola vez y compara el informe con el golden.
func TestRentabilidadVentaRepetidaEntrePaginas(t *testing.T) {
	var segundaPagina atomic.Int32
	ventas := servidorVentasPaginado(t, &segundaPagina)
	productos := servidorProductosConCostos(t)
	cerrar := iniciar(t, "test", baseDePrueba(t), "PRODUCTOS_URL="+productos.URL, "VENTAS_URL="+ventas.URL)
	t.Cleanup(cerrar)
	consultar(t, "/readyz", http.StatusOK)

	informe := "# Rentabilidad con venta repetida entre páginas\n" +
		seccionPeriodo(t, "Período con ventas", "?desde=2026-11-10&hasta=2026-11-10")
	if segundaPagina.Load() == 0 {
		t.Fatal("el cliente no pidió la página con desplazamiento=100")
	}
	informe += seccionPeriodo(t, "Período sin ventas", "?desde=2026-11-11&hasta=2026-11-11")
	informe += "\n## Período invertido\n\n"
	for _, ruta := range []string{"/api/v1/rankings/productos", "/api/v1/rentabilidad/productos", "/api/v1/rentabilidad/total"} {
		consultar(t, ruta+"?desde=2026-11-11&hasta=2026-11-10", http.StatusBadRequest)
		informe += "- " + ruta + ": 400\n"
	}

	golden, err := os.ReadFile("testdata/rentabilidad.golden.md")
	if err != nil {
		t.Fatal(err)
	}
	if informe != string(golden) {
		t.Fatalf("golden distinto:\n%s", informe)
	}
}
