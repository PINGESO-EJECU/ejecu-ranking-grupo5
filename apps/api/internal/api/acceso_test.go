package api

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type reclamosAcceso struct {
	jwt.RegisteredClaims
	Permisos []string `json:"permisos,omitempty"`
}

func servidorJWKSConClave(t *testing.T) (*httptest.Server, ed25519.PrivateKey) {
	t.Helper()
	publica, privada, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cuerpo, err := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kty": "OKP", "crv": "Ed25519", "alg": "EdDSA", "use": "sig", "kid": "llave-prueba",
		"x": base64.RawURLEncoding.EncodeToString(publica),
	}}})
	if err != nil {
		t.Fatal(err)
	}
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(cuerpo)
	}))
	t.Cleanup(servidor.Close)
	return servidor, privada
}

func TestMatrizDeAccesoPorRol(t *testing.T) {
	jwks, privada := servidorJWKSConClave(t)
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	mux, _ := Nueva(baseFalsa{}, "test", servicioRentabilidadDePrueba())
	protegido, err := Proteger(ctx, jwks.URL, mux)
	if err != nil {
		t.Fatal(err)
	}

	const (
		ranking  = "/api/v1/rankings/productos?desde=2026-11-10&hasta=2026-11-10"
		margenes = "/api/v1/rentabilidad/productos?desde=2026-11-10&hasta=2026-11-10"
		total    = "/api/v1/rentabilidad/total?desde=2026-11-10&hasta=2026-11-10"
	)
	permisosPorRol := map[string][]string{
		"dueno":         {"ranking:consultar", "rentabilidad:consultar"},
		"administrador": {"ranking:consultar", "rentabilidad:consultar"},
		"analista":      {"rentabilidad:consultar"},
		"vendedor":      {"ranking:consultar"},
		"sin_permisos":  {},
	}
	endpoints := []struct {
		ruta     string
		permiso  string
		recurso  string
		esperado int
	}{
		{ranking, "ranking:consultar", "ranking", http.StatusOK},
		{margenes, "rentabilidad:consultar", "margenes", http.StatusOK},
		{total, "rentabilidad:consultar", "total", http.StatusOK},
	}
	for rol, permisos := range permisosPorRol {
		t.Run(rol, func(t *testing.T) {
			token := firmar(t, privada, reclamosAcceso{
				RegisteredClaims: jwt.RegisteredClaims{
					Subject:   "11111111-1111-4111-8111-111111111111",
					ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				},
				Permisos: permisos,
			})
			for _, endpoint := range endpoints {
				peticion := httptest.NewRequest(http.MethodGet, endpoint.ruta, nil)
				peticion.Header.Set("Authorization", "Bearer "+token)
				respuesta := httptest.NewRecorder()
				protegido.ServeHTTP(respuesta, peticion)

				autorizado := slices.Contains(permisos, endpoint.permiso)
				esperado := http.StatusForbidden
				if autorizado {
					esperado = endpoint.esperado
				}
				if respuesta.Code != esperado {
					t.Fatalf("%s: esperado %d, recibido %d: %s", endpoint.recurso, esperado, respuesta.Code, respuesta.Body)
				}
				if !autorizado {
					if respuesta.Header().Get("Content-Type") != "application/problem+json" {
						t.Fatalf("%s: content-type %q", endpoint.recurso, respuesta.Header().Get("Content-Type"))
					}
					if strings.Contains(respuesta.Body.String(), "sql") || strings.Contains(respuesta.Body.String(), jwks.URL) {
						t.Fatalf("%s: el error expone detalles internos: %s", endpoint.recurso, respuesta.Body)
					}
				}
			}
		})
	}
}

func TestAccesoRechazaSinTokenOConPermisoInsuficiente(t *testing.T) {
	jwks, privada := servidorJWKSConClave(t)
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	mux, _ := Nueva(baseFalsa{}, "test", servicioRentabilidadDePrueba())
	protegido, err := Proteger(ctx, jwks.URL, mux)
	if err != nil {
		t.Fatal(err)
	}
	ruta := "/api/v1/rankings/productos?desde=2026-11-10&hasta=2026-11-10"

	sinToken := httptest.NewRecorder()
	protegido.ServeHTTP(sinToken, httptest.NewRequest(http.MethodGet, ruta, nil))
	if sinToken.Code != http.StatusUnauthorized {
		t.Fatalf("sin token: esperado 401, recibido %d", sinToken.Code)
	}

	tokenSinPermiso := firmar(t, privada, reclamosAcceso{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "11111111-1111-4111-8111-111111111111",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	peticion := httptest.NewRequest(http.MethodGet, ruta, nil)
	peticion.Header.Set("Authorization", "Bearer "+tokenSinPermiso)
	respuesta := httptest.NewRecorder()
	protegido.ServeHTTP(respuesta, peticion)
	if respuesta.Code != http.StatusForbidden {
		t.Fatalf("sin permiso: esperado 403, recibido %d", respuesta.Code)
	}
	if respuesta.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("content-type inesperado: %q", respuesta.Header().Get("Content-Type"))
	}
}
