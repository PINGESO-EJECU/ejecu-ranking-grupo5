package clientes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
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

func TestClienteVentasPaginaYLeeCostoHistorico(t *testing.T) {
	desde := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	hasta := desde.AddDate(0, 1, 0)
	const id = "11111111-1111-4111-8111-111111111111"
	const anulada = "22222222-2222-4222-8222-222222222222"
	const fuera = "33333333-3333-4333-8333-333333333333"
	var paginas, detalles []string
	resumen := func(id, estado string, fecha time.Time) map[string]any {
		return map[string]any{"id": id, "estado": estado, "fecha": fecha}
	}
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer prueba" || r.Header.Get("X-Request-Id") != "req-9" {
			t.Error("no se propagó la credencial de G9")
		}
		if r.URL.Path == "/api/ventas" {
			q := r.URL.Query()
			paginas = append(paginas, q.Get("pagina"))
			if q.Get("desde") != desde.Format(time.RFC3339) || q.Get("hasta") != hasta.Format(time.RFC3339) || q.Get("tamano") != "100" {
				t.Errorf("parámetros inesperados: %s", q.Encode())
			}
			items := []map[string]any{resumen(id, "emitida", desde)}
			if q.Get("pagina") == "1" {
				_ = json.NewEncoder(w).Encode(map[string]any{"pagina": 1, "tamano": 100, "total": 101, "items": items})
				return
			}
			items = append(items, resumen(anulada, "anulada", desde), resumen(fuera, "confirmada", hasta))
			_ = json.NewEncoder(w).Encode(map[string]any{"pagina": 2, "tamano": 100, "total": 101, "items": items})
			return
		}
		detalles = append(detalles, strings.TrimPrefix(r.URL.Path, "/api/ventas/"))
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": id, "estado": "confirmada", "fecha": desde, "total": 500,
			"detalles": []map[string]any{{"producto_id": id, "cantidad": 2, "precio_unitario": 250, "costo_unitario": 125, "subtotal": 500}},
		})
	}))
	defer servidor.Close()

	ctx := ConCredencial(context.Background(), Credencial{Token: "prueba", RequestID: "req-9"})
	ventas, err := NuevoClienteVentas(servidor.URL).ListarPeriodo(ctx, desde, hasta)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(paginas, []string{"1", "2"}) || !slices.Equal(detalles, []string{id}) {
		t.Fatalf("páginas %v, detalles %v", paginas, detalles)
	}
	if len(ventas) != 1 || len(ventas[0].Detalles) != 1 || ventas[0].Detalles[0].CostoUnitario != 125 {
		t.Fatalf("ventas inesperadas: %+v", ventas)
	}
}

func TestClienteVentasDescartaResultadoParcialSiFallaElDetalle(t *testing.T) {
	desde := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	const id = "11111111-1111-4111-8111-111111111111"
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/ventas" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"pagina": 1, "tamano": 100, "total": 1,
			"items": []map[string]any{{"id": id, "estado": "confirmada", "fecha": desde}},
		})
	}))
	defer servidor.Close()
	ventas, err := NuevoClienteVentas(servidor.URL).ListarPeriodo(context.Background(), desde, desde.Add(time.Hour))
	if !errors.Is(err, ErrExterno) || ventas != nil {
		t.Fatalf("se esperaba error sin datos parciales, ventas=%+v error=%v", ventas, err)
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
