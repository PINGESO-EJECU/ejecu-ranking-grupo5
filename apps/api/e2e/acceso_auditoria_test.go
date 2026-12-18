//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func solicitarConCabeceras(t *testing.T, metodo, ruta, token, requestID, cuerpo string, codigo int) string {
	t.Helper()
	var lector io.Reader
	if cuerpo != "" {
		lector = strings.NewReader(cuerpo)
	}
	peticion, err := http.NewRequest(metodo, "http://127.0.0.1:8080"+ruta, lector)
	if err != nil {
		t.Fatal(err)
	}
	if cuerpo != "" {
		peticion.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		peticion.Header.Set("Authorization", "Bearer "+token)
	}
	if requestID != "" {
		peticion.Header.Set("X-Request-Id", requestID)
	}
	cliente := http.Client{Timeout: 7 * time.Second}
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		t.Fatal(err)
	}
	defer respuesta.Body.Close()
	datos, err := io.ReadAll(respuesta.Body)
	if err != nil {
		t.Fatal(err)
	}
	if respuesta.StatusCode != codigo {
		t.Fatalf("%s %s: esperado %d, recibido %d: %s", metodo, ruta, codigo, respuesta.StatusCode, datos)
	}
	return string(datos)
}

func TestAccesoYAuditoriaBinarioReal(t *testing.T) {
	productos := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"productos": []map[string]any{{
				"id": "11111111-1111-4111-8111-111111111111", "sku": "A-1",
				"departamento_id": "d1", "nombre": "Café",
				"costo_unitario": 100, "tipo_impuesto": "IVA",
				"permite_venta": true, "activo": true,
			}},
			"total": 1,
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
			"id": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "vendedor_id": "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
			"fecha": "2026-11-10T12:00:00Z", "medio_pago": "efectivo",
			"estado": "confirmada", "total": 300,
			"detalles": []map[string]any{{
				"producto_id": "11111111-1111-4111-8111-111111111111", "nombre": "Café histórico",
				"cantidad": 2, "precio_unitario": 150, "costo_unitario": 100, "subtotal": 300,
			}},
		}})
	}))
	defer ventas.Close()

	base := baseDePrueba(t)
	jwks, privada := servidorJWKSPrivado(t)
	cerrar := iniciar(t, "test", base, "AUTH_JWKS_URL="+jwks, "PRODUCTOS_URL="+productos.URL, "VENTAS_URL="+ventas.URL)
	defer cerrar()

	consulta := "?desde=2026-11-10&hasta=2026-11-10"
	tokenRanking := firmarReclamos(t, privada, []string{"ranking:consultar"}, time.Hour)
	tokenRentabilidad := firmarReclamos(t, privada, []string{"rentabilidad:consultar"}, time.Hour)
	tokenAmbos := firmarReclamos(t, privada, []string{"ranking:consultar", "rentabilidad:consultar"}, time.Hour)

	solicitarConCabeceras(t, http.MethodGet, "/api/v1/rankings/productos"+consulta, tokenRanking, "audit-e2e-ranking", "", http.StatusOK)
	rechazado := solicitarConCabeceras(t, http.MethodGet, "/api/v1/rentabilidad/productos"+consulta, tokenRanking, "audit-e2e-rechazo", "", http.StatusForbidden)
	if !strings.Contains(rechazado, `"status":403`) || !strings.Contains(rechazado, "permiso") {
		t.Fatalf("rechazo por rol inesperado: %s", rechazado)
	}
	solicitarConCabeceras(t, http.MethodGet, "/api/v1/rentabilidad/productos"+consulta, tokenRentabilidad, "audit-e2e-margen", "", http.StatusOK)
	solicitarConCabeceras(t, http.MethodGet, "/api/v1/rentabilidad/total"+consulta, tokenRentabilidad, "audit-e2e-total", "", http.StatusOK)
	solicitarConCabeceras(t, http.MethodGet, "/api/v1/rankings/productos"+consulta, tokenRentabilidad, "audit-e2e-rechazo-ranking", "", http.StatusForbidden)
	solicitarConCabeceras(t, http.MethodGet, "/api/v1/rankings/productos"+consulta, tokenAmbos, "audit-e2e-ambos", "", http.StatusOK)

	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	pool, err := pgxpool.New(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	for _, caso := range []struct {
		requestID, accion, recurso string
	}{
		{"audit-e2e-ranking", "ranking:calcular", "/api/v1/rankings/productos"},
		{"audit-e2e-margen", "rentabilidad:calcular", "/api/v1/rentabilidad/productos"},
		{"audit-e2e-total", "rentabilidad:calcular", "/api/v1/rentabilidad/total"},
	} {
		var usuario, accion, recurso string
		var resultado []byte
		err := pool.QueryRow(ctx,
			"SELECT usuario_id, accion, recurso, resultado FROM auditoria WHERE request_id = $1",
			caso.requestID,
		).Scan(&usuario, &accion, &recurso, &resultado)
		if err != nil {
			t.Fatalf("auditoría %s: %v", caso.requestID, err)
		}
		if usuario != "11111111-1111-4111-8111-111111111111" || accion != caso.accion || recurso != caso.recurso {
			t.Fatalf("auditoría %s inesperada: %s %s %s", caso.requestID, usuario, accion, recurso)
		}
		if len(resultado) == 0 || !json.Valid(resultado) {
			t.Fatalf("auditoría %s sin resultado JSON válido: %s", caso.requestID, resultado)
		}
	}
	var rechazos int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM auditoria WHERE request_id LIKE 'audit-e2e-rechazo%'").Scan(&rechazos); err != nil {
		t.Fatal(err)
	}
	if rechazos != 0 {
		t.Fatalf("no se debía auditar un rechazo por rol: %d", rechazos)
	}
}
