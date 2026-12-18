package clientes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClienteProductosListaYPropagaBearer(t *testing.T) {
	var recibida *http.Request

	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recibida = r
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"productos":[{"id":"p1","sku":"BEB-000001","nombre":"Café","costo_unitario":100,"precio_venta":150,"tipo_impuesto":"IVA","permite_venta":true,"activo":true}],"total":1}`)
	}))
	defer servidor.Close()

	cliente := NuevoClienteProductos(servidor.URL)
	ctx := ConCredencial(context.Background(), Credencial{Token: "jwt-123", RequestID: "req-1"})

	productos, err := cliente.Listar(ctx)
	if err != nil {
		t.Fatalf("Listar devolvió error: %v", err)
	}
	if len(productos) != 1 || productos[0].SKU != "BEB-000001" {
		t.Fatalf("productos inesperados: %+v", productos)
	}
	if recibida.URL.Path != "/api/productos" {
		t.Fatalf("ruta inesperada: %s", recibida.URL.Path)
	}
	if recibida.Header.Get("Authorization") != "Bearer jwt-123" {
		t.Fatalf("Authorization inesperado: %q", recibida.Header.Get("Authorization"))
	}
	if recibida.Header.Get("X-Request-Id") != "req-1" {
		t.Fatalf("X-Request-Id inesperado: %q", recibida.Header.Get("X-Request-Id"))
	}
}

func TestClienteProductosPropagaCookie(t *testing.T) {
	var cookie *http.Cookie

	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, _ = r.Cookie("sesion")
		_, _ = fmt.Fprint(w, `{"productos":[],"total":0}`)
	}))
	defer servidor.Close()

	cliente := NuevoClienteProductos(servidor.URL)
	ctx := ConCredencial(context.Background(), Credencial{Token: "sesion-abc", EsCookie: true})

	if _, err := cliente.Listar(ctx); err != nil {
		t.Fatalf("Listar devolvió error: %v", err)
	}
	if cookie == nil || cookie.Value != "sesion-abc" {
		t.Fatalf("cookie sesion inesperada: %+v", cookie)
	}
}

func TestClienteProductosDevuelveErrExterno(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer servidor.Close()

	cliente := NuevoClienteProductos(servidor.URL)
	_, err := cliente.Listar(context.Background())
	if !errors.Is(err, ErrExterno) {
		t.Fatalf("se esperaba ErrExterno, se obtuvo: %v", err)
	}
}

func TestClienteVentasPaginaHastaLaUltimaPagina(t *testing.T) {
	desde := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	hasta := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	pagina := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	llamadas := 0
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		llamadas++
		desplazamiento := r.URL.Query().Get("desplazamiento")
		cantidad := 1
		if desplazamiento == "0" {
			cantidad = 100
		}
		lote := make([]Venta, 0, cantidad)
		for i := 0; i < cantidad; i++ {
			lote = append(lote, Venta{ID: fmt.Sprintf("v-%d-%d", llamadas, i), Fecha: pagina, Estado: "confirmada"})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(lote)
	}))
	defer servidor.Close()

	cliente := NuevoClienteVentas(servidor.URL)
	ventas, err := cliente.ListarPeriodo(context.Background(), desde, hasta)
	if err != nil {
		t.Fatalf("ListarPeriodo devolvió error: %v", err)
	}
	if llamadas != 2 {
		t.Fatalf("se esperaban 2 llamadas, se hicieron %d", llamadas)
	}
	if len(ventas) != 101 {
		t.Fatalf("se esperaban 101 ventas, se obtuvieron %d", len(ventas))
	}
}

func TestClienteVentasDeduplicaVentasEntrePaginas(t *testing.T) {
	desde := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	hasta := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	enPeriodo := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	llamadas := 0
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		llamadas++
		lote := make([]Venta, 0, 1)
		if r.URL.Query().Get("desplazamiento") == "0" {
			for i := 0; i < 99; i++ {
				lote = append(lote, Venta{ID: fmt.Sprintf("v-%d", i), Fecha: enPeriodo, Estado: "confirmada"})
			}
			lote = append(lote, Venta{ID: "repetida", Fecha: enPeriodo, Estado: "confirmada"})
		} else {
			lote = append(lote, Venta{ID: "repetida", Fecha: enPeriodo, Estado: "confirmada"})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(lote)
	}))
	defer servidor.Close()

	cliente := NuevoClienteVentas(servidor.URL)
	ventas, err := cliente.ListarPeriodo(context.Background(), desde, hasta)
	if err != nil {
		t.Fatalf("ListarPeriodo devolvió error: %v", err)
	}
	if llamadas != 2 {
		t.Fatalf("se esperaban 2 llamadas, se hicieron %d", llamadas)
	}
	repetidas := 0
	for _, venta := range ventas {
		if venta.ID == "repetida" {
			repetidas++
		}
	}
	if len(ventas) != 100 || repetidas != 1 {
		t.Fatalf("se esperaban 100 ventas sin duplicados, se obtuvieron %d con %d repetidas", len(ventas), repetidas)
	}
}

func TestClienteVentasCortaAlSuperarElPeriodo(t *testing.T) {
	desde := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	hasta := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	enPeriodo := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	anterior := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)

	llamadas := 0
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		llamadas++
		lote := make([]Venta, 0, 100)
		for i := 0; i < 99; i++ {
			lote = append(lote, Venta{ID: fmt.Sprintf("v-%d", i), Fecha: enPeriodo, Estado: "confirmada"})
		}
		lote = append(lote, Venta{ID: "vieja", Fecha: anterior, Estado: "confirmada"})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(lote)
	}))
	defer servidor.Close()

	cliente := NuevoClienteVentas(servidor.URL)
	ventas, err := cliente.ListarPeriodo(context.Background(), desde, hasta)
	if err != nil {
		t.Fatalf("ListarPeriodo devolvió error: %v", err)
	}
	if llamadas != 1 {
		t.Fatalf("se esperaba 1 llamada, se hicieron %d", llamadas)
	}
	if len(ventas) != 99 {
		t.Fatalf("se esperaban 99 ventas, se obtuvieron %d", len(ventas))
	}
}

func TestClienteVentasExcluyeElExtremoSuperior(t *testing.T) {
	desde := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	hasta := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	enPeriodo := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		lote := []Venta{
			{ID: "borde", Fecha: hasta, Estado: "confirmada"},
			{ID: "dentro", Fecha: enPeriodo, Estado: "confirmada"},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(lote)
	}))
	defer servidor.Close()

	cliente := NuevoClienteVentas(servidor.URL)
	ventas, err := cliente.ListarPeriodo(context.Background(), desde, hasta)
	if err != nil {
		t.Fatalf("ListarPeriodo devolvió error: %v", err)
	}
	if len(ventas) != 1 || ventas[0].ID != "dentro" {
		t.Fatalf("ventas inesperadas: %+v", ventas)
	}
}

func TestClienteVentasDevuelveErrExterno(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer servidor.Close()

	cliente := NuevoClienteVentas(servidor.URL)
	_, err := cliente.ListarPeriodo(context.Background(), time.Now(), time.Now().Add(time.Hour))
	if !errors.Is(err, ErrExterno) {
		t.Fatalf("se esperaba ErrExterno, se obtuvo: %v", err)
	}
}
