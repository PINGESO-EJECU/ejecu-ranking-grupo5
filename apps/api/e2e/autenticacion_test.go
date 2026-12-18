//go:build e2e

package e2e

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type reclamosE2E struct {
	jwt.RegisteredClaims
	Permisos []string `json:"permisos,omitempty"`
}

func servidorJWKSPrivado(t *testing.T) (string, ed25519.PrivateKey) {
	t.Helper()
	publica, privada, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cuerpo, err := json.Marshal(map[string]any{"keys": []map[string]string{{
		"kty": "OKP", "crv": "Ed25519", "alg": "EdDSA", "use": "sig", "kid": "llave-e2e",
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
	return servidor.URL + "/jwks.json", privada
}

func firmarReclamos(t *testing.T, privada ed25519.PrivateKey, permisos []string, vigencia time.Duration) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, reclamosE2E{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "11111111-1111-4111-8111-111111111111",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(vigencia)),
		},
		Permisos: permisos,
	})
	token.Header["kid"] = "llave-e2e"
	firmado, err := token.SignedString(privada)
	if err != nil {
		t.Fatal(err)
	}
	return firmado
}

// servidorJWKS publica una llave Ed25519 generada en la prueba y devuelve su URL
// y una función que firma tokens con la vigencia indicada (negativa = vencido).
func servidorJWKS(t *testing.T) (string, func(time.Duration) string) {
	t.Helper()
	url, privada := servidorJWKSPrivado(t)
	firmar := func(vigencia time.Duration) string {
		return firmarReclamos(t, privada, []string{"ranking:consultar", "rentabilidad:consultar"}, vigencia)
	}
	return url, firmar
}

func consultarConToken(t *testing.T, ruta, token string, codigo int) string {
	t.Helper()
	peticion, err := http.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+ruta, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		peticion.Header.Set("Authorization", "Bearer "+token)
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
		t.Fatalf("%s: esperado %d, recibido %d: %s", ruta, codigo, respuesta.StatusCode, datos)
	}
	return string(datos)
}

func TestAutenticacionBinarioReal(t *testing.T) {
	productos := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"productos":[],"total":0}`))
	}))
	defer productos.Close()
	ventas := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer ventas.Close()

	base := baseDePrueba(t)
	jwks, privada := servidorJWKSPrivado(t)
	cerrar := iniciar(t, "test", base, "AUTH_JWKS_URL="+jwks, "PRODUCTOS_URL="+productos.URL, "VENTAS_URL="+ventas.URL)
	defer cerrar()
	const ruta = "/api/v1/rankings/productos?desde=2026-11-10&hasta=2026-11-10"
	consultarConToken(t, "/healthz", "", 200)
	consultarConToken(t, "/readyz", "", 200)
	sinToken := consultarConToken(t, ruta, "", 401)
	consultarConToken(t, ruta, firmarReclamos(t, privada, []string{"ranking:consultar"}, -time.Minute), 401)
	consultarConToken(t, ruta, "no-es-jwt", 401)
	sinPermiso := consultarConToken(t, ruta, firmarReclamos(t, privada, nil, time.Hour), 403)
	consultarConToken(t, ruta, firmarReclamos(t, privada, []string{"ranking:consultar"}, time.Hour), 200)
	if strings.Contains(sinToken, jwks) || !strings.Contains(sinToken, `"status":401`) {
		t.Fatalf("problema 401 inesperado: %s", sinToken)
	}
	if !strings.Contains(sinPermiso, `"status":403`) {
		t.Fatalf("problema 403 inesperado: %s", sinPermiso)
	}
	informe := "# Autenticación JWT\n\n- Salud sin token: healthz 200, readyz 200\n- Ranking sin token: 401 problem+json\n- Token vencido o mal formado: 401\n- Token sin permiso: 403 problem+json\n- Token EdDSA con ranking:consultar: 200\n"
	golden, err := os.ReadFile("testdata/autenticacion.golden.md")
	if err != nil {
		t.Fatal(err)
	}
	if informe != string(golden) {
		t.Fatalf("golden distinto:\n%s", informe)
	}
}
