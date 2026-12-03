package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/service"
)

type baseFalsa struct{}

func (baseFalsa) Ping(context.Context) error { return nil }

type productosFalsos struct {
	productos []clientes.Producto
}

func (p productosFalsos) Listar(context.Context) ([]clientes.Producto, error) {
	return p.productos, nil
}

type ventasFalsas struct {
	ventas []clientes.Venta
}

func (v ventasFalsas) ListarPeriodo(context.Context, time.Time, time.Time) ([]clientes.Venta, error) {
	return v.ventas, nil
}

type almacenFalso struct{}

func (almacenFalso) Guardar(context.Context, service.ResultadoPersistible) error { return nil }

func servicioRentabilidadDePrueba() *service.AnaliticaServicio {
	productos := productosFalsos{productos: []clientes.Producto{
		{ID: "11111111-1111-4111-8111-111111111111", SKU: "A-1", Nombre: "Café", PermiteVenta: true},
		{ID: "22222222-2222-4222-8222-222222222222", SKU: "B-1", Nombre: "Té", PermiteVenta: true},
	}}
	ventas := ventasFalsas{ventas: []clientes.Venta{{
		ID:     "v1",
		Fecha:  time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC),
		Estado: "confirmada",
		Detalles: []clientes.Detalle{
			{ProductoID: productos.productos[0].ID, Cantidad: 2, CostoUnitario: 100, Subtotal: 300},
			{ProductoID: productos.productos[1].ID, Cantidad: 1, CostoUnitario: 0, Subtotal: 100},
		},
	}}}
	return service.NuevaAnalitica(almacenFalso{}, productos, ventas, func() time.Time {
		return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	})
}

func solicitarAnalitica(t *testing.T, mux http.Handler, ruta string) (int, []byte) {
	t.Helper()
	respuesta := httptest.NewRecorder()
	mux.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, ruta, nil))
	return respuesta.Code, respuesta.Body.Bytes()
}

func TestRentabilidadExponeContratoCodex(t *testing.T) {
	mux, _ := Nueva(baseFalsa{}, "test", nil, servicioRentabilidadDePrueba())

	estado, cuerpo := solicitarAnalitica(t, mux, "/api/v1/rankings/productos?desde=2026-11-10&hasta=2026-11-10&limite=1")
	if estado != http.StatusOK {
		t.Fatalf("ranking: %d %s", estado, cuerpo)
	}
	var ranking []struct {
		Posicion         int    `json:"posicion"`
		ProductoID       string `json:"producto_id"`
		UnidadesVendidas int64  `json:"unidades_vendidas"`
	}
	if err := json.Unmarshal(cuerpo, &ranking); err != nil {
		t.Fatalf("ranking: %v", err)
	}
	if len(ranking) != 1 || ranking[0].Posicion != 1 || ranking[0].UnidadesVendidas != 2 {
		t.Fatalf("ranking inesperado: %+v", ranking)
	}

	estado, cuerpo = solicitarAnalitica(t, mux, "/api/v1/rentabilidad/productos?desde=2026-11-10&hasta=2026-11-10&incluir_porcentaje=true")
	if estado != http.StatusOK {
		t.Fatalf("márgenes: %d %s", estado, cuerpo)
	}
	var margenes []map[string]json.RawMessage
	if err := json.Unmarshal(cuerpo, &margenes); err != nil {
		t.Fatalf("márgenes: %v", err)
	}
	if len(margenes) != 2 {
		t.Fatalf("se esperaban 2 productos: %s", cuerpo)
	}
	if string(margenes[0]["costos_clp"]) != "200" || string(margenes[0]["margen_porcentaje"]) != "33.333333333333336" {
		t.Fatalf("margen conocido inesperado: %s", cuerpo)
	}
	if string(margenes[1]["costos_clp"]) != "null" || string(margenes[1]["margen_clp"]) != "null" || string(margenes[1]["margen_porcentaje"]) != "null" {
		t.Fatalf("margen desconocido inesperado: %s", cuerpo)
	}

	estado, cuerpo = solicitarAnalitica(t, mux, "/api/v1/rentabilidad/total?desde=2026-11-10&hasta=2026-11-10")
	if estado != http.StatusOK {
		t.Fatalf("total: %d %s", estado, cuerpo)
	}
	var total map[string]json.RawMessage
	if err := json.Unmarshal(cuerpo, &total); err != nil {
		t.Fatalf("total: %v", err)
	}
	if string(total["ingresos_totales_clp"]) != "400" || string(total["costos_totales_clp"]) != "null" || string(total["resultado_total_clp"]) != "null" {
		t.Fatalf("total inesperado: %s", cuerpo)
	}
}

func TestRentabilidadRechazaPeriodoInvertido(t *testing.T) {
	mux, _ := Nueva(baseFalsa{}, "test", nil, servicioRentabilidadDePrueba())

	estado, cuerpo := solicitarAnalitica(t, mux, "/api/v1/rentabilidad/total?desde=2026-11-12&hasta=2026-11-10")
	if estado != http.StatusBadRequest {
		t.Fatalf("se esperaba 400, se obtuvo %d: %s", estado, cuerpo)
	}
}
