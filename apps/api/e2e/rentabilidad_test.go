//go:build e2e

package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/api"
)

func TestRentabilidadBinarioReal(t *testing.T) {
	cerrar := iniciar(t, "test", baseDePrueba(t))
	t.Cleanup(cerrar)
	consultar(t, "/readyz", http.StatusOK)

	const ranking = "/api/v1/rankings/productos"
	const margen = "/api/v1/rentabilidad/productos"
	const total = "/api/v1/rentabilidad/total"
	const conVentas = "?desde=2026-11-10&hasta=2026-11-10"
	const sinVentas = "?desde=2026-11-11&hasta=2026-11-11"
	const invertido = "?desde=2026-11-11&hasta=2026-11-10"

	t.Run("ranking ordenado y límite", func(t *testing.T) {
		filas := consultarJSON[[]api.RankingProducto](t, ranking+conVentas)
		if len(filas) != 2 || filas[0].Posicion != 1 || filas[1].Posicion != 2 ||
			filas[0].UnidadesVendidas != 84 || filas[1].UnidadesVendidas != 52 {
			t.Fatalf("ranking inesperado: %+v", filas)
		}
		limitadas := consultarJSON[[]api.RankingProducto](t, ranking+conVentas+"&limite=1")
		if len(limitadas) != 1 || limitadas[0].ProductoID != filas[0].ProductoID {
			t.Fatalf("el límite debe conservar solo el primer producto: %+v", limitadas)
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
			t.Fatalf("márgenes incorrectos con costo conocido y desconocido: %v", filas)
		}
	})

	t.Run("total incompleto y período vacío", func(t *testing.T) {
		resumen := consultarJSON[map[string]json.RawMessage](t, total+conVentas)
		if string(resumen["ingresos_totales_clp"]) != "340000" ||
			string(resumen["costos_totales_clp"]) != "null" || string(resumen["resultado_total_clp"]) != "null" {
			t.Fatalf("el total con costo faltante debe conservar ingresos: %v", resumen)
		}
		resumen = consultarJSON[map[string]json.RawMessage](t, total+sinVentas)
		if string(resumen["ingresos_totales_clp"]) != "0" ||
			string(resumen["costos_totales_clp"]) != "0" || string(resumen["resultado_total_clp"]) != "0" {
			t.Fatalf("el período vacío debe devolver ceros: %v", resumen)
		}
		for _, ruta := range []string{ranking, margen} {
			filas := consultarJSON[[]json.RawMessage](t, ruta+sinVentas)
			if filas == nil || len(filas) != 0 {
				t.Fatalf("%s debe devolver una lista vacía: %v", ruta, filas)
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
