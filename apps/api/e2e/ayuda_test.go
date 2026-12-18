//go:build e2e

package e2e

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/api"
)

func baseDePrueba(t *testing.T) string {
	t.Helper()
	valor := os.Getenv("TEST_DATABASE_URL")
	nombre := os.Getenv("TEST_DATABASE_NAME")
	u, err := url.Parse(valor)
	if err != nil || valor == "" || !strings.HasPrefix(nombre, "pingeso_integracion_") || u.Path != "/"+nombre {
		t.Fatal("requiere TEST_DATABASE_URL y TEST_DATABASE_NAME de una base efímera pingeso_integracion_*")
	}
	return valor
}

type entornoPrueba struct {
	servidor *httptest.Server
	pool     *pgxpool.Pool
}

func levantarEntorno(t *testing.T) *entornoPrueba {
	t.Helper()
	anterior := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = anterior })
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	admin, err := pgxpool.New(ctx, baseDePrueba(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	if err := admin.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	var version string
	if err := admin.QueryRow(ctx, "SHOW server_version").Scan(&version); err != nil || !strings.HasPrefix(version, "17.11") {
		t.Fatalf("PostgreSQL debe ser 17.11: %q, %v", version, err)
	}
	var aleatorio [8]byte
	if _, err := rand.Read(aleatorio[:]); err != nil {
		t.Fatal(err)
	}
	esquema := "analitica_" + hex.EncodeToString(aleatorio[:])
	identificador := pgx.Identifier{esquema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+identificador); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cierre, fin := context.WithTimeout(context.Background(), 10*time.Second)
		defer fin()
		if _, err := admin.Exec(cierre, "DROP SCHEMA "+identificador+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	urlEsquema, err := url.Parse(baseDePrueba(t))
	if err != nil {
		t.Fatal(err)
	}
	parametros := urlEsquema.Query()
	parametros.Set("search_path", esquema)
	parametros.Set("timezone", "UTC")
	urlEsquema.RawQuery = parametros.Encode()
	cfg, err := pgxpool.ParseConfig(urlEsquema.String())
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = esquema
	cfg.ConnConfig.RuntimeParams["timezone"] = "UTC"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	// Goose y todas las conexiones de la API usan la misma URL con search_path.
	migrador := os.Getenv("GOOSE_E2E_BINARY")
	if migrador == "" {
		t.Fatal("falta GOOSE_E2E_BINARY; ejecutar pnpm test:e2e:api")
	}
	migracion := exec.CommandContext(ctx, migrador, "-dir", "../db/migrations", "up")
	for _, variable := range os.Environ() {
		clave, _, _ := strings.Cut(variable, "=")
		if clave != "GOOSE_DBSTRING" && clave != "GOOSE_DRIVER" && clave != "GOOSE_TABLE" {
			migracion.Env = append(migracion.Env, variable)
		}
	}
	migracion.Env = append(migracion.Env, "GOOSE_DRIVER=postgres", "GOOSE_DBSTRING="+urlEsquema.String(), "GOOSE_TABLE=goose_db_version")
	if err := migracion.Run(); err != nil {
		t.Fatalf("migración de esquema falló: %v", err)
	}
	var actual string
	if err := pool.QueryRow(ctx, "SELECT current_schema()").Scan(&actual); err != nil || actual != esquema {
		t.Fatalf("conexión fuera del esquema de prueba: %q, %v", actual, err)
	}
	var tablas int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables
		WHERE table_schema = $1 AND table_name IN ('resultados_analiticos', 'auditoria', 'goose_db_version')`, esquema).Scan(&tablas); err != nil || tablas != 3 {
		t.Fatalf("migración fuera del esquema: %d tablas, %v", tablas, err)
	}
	var ejemplos int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables
		WHERE table_schema = $1 AND table_name = 'ejemplos'`, esquema).Scan(&ejemplos); err != nil || ejemplos != 0 {
		t.Fatalf("la tabla de ejemplo debía estar eliminada: %d, %v", ejemplos, err)
	}
	handler, _ := api.Nueva(pool, "test", nil)
	servidor := httptest.NewServer(handler)
	t.Cleanup(servidor.Close)
	return &entornoPrueba{servidor: servidor, pool: pool}
}

func solicitar(t *testing.T, url string, metodo string, cuerpo string) (int, []byte) {
	t.Helper()

	var lector io.Reader
	if cuerpo != "" {
		lector = strings.NewReader(cuerpo)
	}

	solicitud, err := http.NewRequest(metodo, url, lector)
	if err != nil {
		t.Fatalf("no se pudo crear la solicitud: %v", err)
	}
	if cuerpo != "" {
		solicitud.Header.Set("Content-Type", "application/json")
	}

	cliente := &http.Client{Timeout: 10 * time.Second}
	respuesta, err := cliente.Do(solicitud)
	if err != nil {
		t.Fatalf("la solicitud falló: %v", err)
	}
	defer respuesta.Body.Close()

	contenido, err := io.ReadAll(respuesta.Body)
	if err != nil {
		t.Fatalf("no se pudo leer la respuesta: %v", err)
	}
	return respuesta.StatusCode, contenido
}

func TestSaludYDisponibilidad(t *testing.T) {
	entorno := levantarEntorno(t)

	for _, ruta := range []string{"/healthz", "/readyz"} {
		estado, cuerpo := solicitar(t, entorno.servidor.URL+ruta, http.MethodGet, "")
		if estado != http.StatusOK {
			t.Fatalf("%s devolvió %d: %s", ruta, estado, cuerpo)
		}
	}
}

// Dos fixtures simultáneos deben compartir solo la instancia de PostgreSQL.
func TestAislamientoDeEsquemas(t *testing.T) {
	primero := levantarEntorno(t)
	segundo := levantarEntorno(t)
	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	if _, err := primero.pool.Exec(ctx,
		`INSERT INTO auditoria (usuario_id, accion, recurso, resultado) VALUES ('usuario-prueba', 'prueba:crear', 'prueba', '{}'::jsonb)`,
	); err != nil {
		t.Fatal(err)
	}
	var enPrimero, enSegundo int
	if err := primero.pool.QueryRow(ctx, "SELECT count(*) FROM auditoria").Scan(&enPrimero); err != nil {
		t.Fatal(err)
	}
	if err := segundo.pool.QueryRow(ctx, "SELECT count(*) FROM auditoria").Scan(&enSegundo); err != nil {
		t.Fatal(err)
	}
	if enPrimero != 1 || enSegundo != 0 {
		t.Fatalf("datos compartidos entre esquemas: primero=%d segundo=%d", enPrimero, enSegundo)
	}
}
