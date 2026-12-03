package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRentabilidadSimuladaNoSeSirveEnProduccion(t *testing.T) {
	mux, _ := Nueva(nil, "prod")
	for _, ruta := range []string{
		"/api/v1/rankings/productos",
		"/api/v1/rentabilidad/productos",
		"/api/v1/rentabilidad/total",
	} {
		t.Run(ruta, func(t *testing.T) {
			respuesta := httptest.NewRecorder()
			peticion := httptest.NewRequest(http.MethodGet, ruta+"?desde=2026-11-10&hasta=2026-11-10", nil)
			mux.ServeHTTP(respuesta, peticion)
			if respuesta.Code != http.StatusServiceUnavailable {
				t.Fatalf("esperaba 503 sin datos de demo en producción, recibí %d: %s", respuesta.Code, respuesta.Body)
			}
			if respuesta.Header().Get("Content-Type") != "application/problem+json" {
				t.Fatalf("el 503 debe usar application/problem+json: %v", respuesta.Header())
			}
		})
	}
}

func TestRentabilidadSimulada(t *testing.T) {
	mux, _ := Nueva(nil, "test")

	const periodo = "?desde=2026-11-10&hasta=2026-11-10"
	const vacio = "?desde=2026-11-11&hasta=2026-11-11"
	const ranking = "/api/v1/rankings/productos"
	const productos = "/api/v1/rentabilidad/productos"
	const total = "/api/v1/rentabilidad/total"

	var filasRanking []struct {
		UnidadesVendidas int64 `json:"unidades_vendidas"`
	}
	leerRentabilidad(t, mux, ranking+periodo, &filasRanking)
	if len(filasRanking) != 2 || filasRanking[0].UnidadesVendidas <= filasRanking[1].UnidadesVendidas {
		t.Fatalf("ranking fuera de orden: %+v", filasRanking)
	}
	leerRentabilidad(t, mux, ranking+periodo+"&limite=1", &filasRanking)
	if len(filasRanking) != 1 {
		t.Fatalf("límite no aplicado: %+v", filasRanking)
	}
	leerRentabilidad(t, mux, ranking+vacio, &filasRanking)
	if filasRanking == nil || len(filasRanking) != 0 {
		t.Fatalf("el período sin ventas debe devolver []: %+v", filasRanking)
	}

	const porcentaje = "margen_porcentaje"
	var filasMargen []map[string]json.RawMessage
	leerRentabilidad(t, mux, productos+periodo, &filasMargen)
	if len(filasMargen) != 2 || filasMargen[0][porcentaje] != nil {
		t.Fatalf("margen sin porcentaje inesperado: %v", filasMargen)
	}
	filasMargen = nil
	leerRentabilidad(t, mux, productos+periodo+"&incluir_porcentaje=true", &filasMargen)
	if len(filasMargen) != 2 || string(filasMargen[0][porcentaje]) != "40" || string(filasMargen[1][porcentaje]) != "null" {
		t.Fatalf("margen con porcentaje inesperado: %v", filasMargen)
	}
	for _, campo := range []string{"costos_clp", "margen_clp"} {
		if string(filasMargen[1][campo]) != "null" {
			t.Fatalf("falta representar costo desconocido: %v", filasMargen)
		}
	}
	filasMargen = nil
	leerRentabilidad(t, mux, productos+vacio, &filasMargen)
	if filasMargen == nil || len(filasMargen) != 0 {
		t.Fatalf("el período sin márgenes debe devolver []: %v", filasMargen)
	}

	var resumen map[string]json.RawMessage
	leerRentabilidad(t, mux, total+periodo, &resumen)
	if string(resumen["ingresos_totales_clp"]) != "340000" || string(resumen["resultado_total_clp"]) != "null" {
		t.Fatalf("resumen parcial incorrecto: %s", resumen)
	}
	leerRentabilidad(t, mux, total+vacio, &resumen)
	if string(resumen["resultado_total_clp"]) != "0" {
		t.Fatalf("resumen vacío incorrecto: %s", resumen)
	}

	for _, ruta := range []string{ranking, productos, total} {
		estado, cuerpo := solicitarRentabilidad(mux, ruta+"?desde=2026-11-12&hasta=2026-11-10")
		if estado != http.StatusBadRequest {
			t.Fatalf("rango invertido: %d %s", estado, cuerpo)
		}
	}
}

func leerRentabilidad(t *testing.T, mux http.Handler, ruta string, destino any) {
	t.Helper()
	estado, cuerpo := solicitarRentabilidad(mux, ruta)
	if estado != http.StatusOK {
		t.Fatalf("%s: %d %s", ruta, estado, cuerpo)
	}
	if err := json.Unmarshal(cuerpo, destino); err != nil {
		t.Fatalf("%s: %v", ruta, err)
	}
}

func solicitarRentabilidad(mux http.Handler, ruta string) (int, []byte) {
	respuesta := httptest.NewRecorder()
	mux.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, ruta, nil))
	return respuesta.Code, respuesta.Body.Bytes()
}
