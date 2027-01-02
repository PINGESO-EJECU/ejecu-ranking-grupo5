package clientes

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes/authapi"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes/productosapi"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes/transporte"
)

func TestClientesGeneradosConservanPeticionesDelContrato(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/sesiones":
			if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
				t.Errorf("solicitud de sesión inesperada: %s %q", r.Method, r.Header.Get("Content-Type"))
			}
			var dato authapi.IniciarSesionJSONRequestBody
			if err := json.NewDecoder(r.Body).Decode(&dato); err != nil || dato.Correo != "prueba@local.test" || dato.Clave != "fixture" {
				t.Error("el cuerpo de inicio de sesión no coincide con el contrato")
			}
		case "/.well-known/jwks.json":
			if r.Method != http.MethodGet {
				t.Errorf("método JWKS inesperado: %s", r.Method)
			}
		case "/api/productos":
			if r.Method != http.MethodGet || r.URL.Query().Get("permite_venta") != "false" || len(r.URL.Query()) != 1 {
				t.Errorf("consulta de productos inesperada: %s %s", r.Method, r.URL.RawQuery)
			}
		default:
			t.Errorf("ruta inesperada: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, "{}")
	}))
	defer servidor.Close()

	ctx := context.Background()
	base := transporte.Nuevo(servidor.URL)
	sesion := authapi.Client{Client: base}
	producto := productosapi.Client{Client: base}
	no := false
	for _, caso := range []struct {
		nombre   string
		ejecutar func() (*http.Response, error)
	}{
		{"login", func() (*http.Response, error) {
			return sesion.IniciarSesion(ctx, authapi.IniciarSesionJSONRequestBody{Correo: "prueba@local.test", Clave: "fixture"}, nil)
		}},
		{"JWKS", func() (*http.Response, error) { return sesion.ObtenerJwks(ctx, nil) }},
		{"filtro de productos", func() (*http.Response, error) {
			return producto.ListarProductos(ctx, productosapi.ListarProductosParams{PermiteVenta: &no}, nil)
		}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			resp, err := caso.ejecutar()
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("respuesta inesperada: %d", resp.StatusCode)
			}
		})
	}
}
