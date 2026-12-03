package e2e

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/api"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/clientes"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/config"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/repository"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/service"
	"github.com/danieldiaz77-LAB/pingeso-grupo5/apps/api/internal/store"
)

const (
	imagenPostgres = "postgres:17.11@sha256:ff87138949ad9a46f32ff23bd6852b52ce024a13dffe9b4087be98292cdd3b4f"
	directorioSQL  = "../db"
)

func TestListarEjemplosContraLaBaseDeDatos(t *testing.T) {
	entorno := levantarEntorno(t)

	estado, cuerpo := solicitar(t, entorno.servidor.URL+"/api/v1/ejemplos", http.MethodGet, "")
	if estado != http.StatusOK {
		t.Fatalf("estado inesperado: %d, cuerpo: %s", estado, cuerpo)
	}

	golden, err := os.ReadFile("testdata/listar_ejemplos.golden.json")
	if err != nil {
		t.Fatalf("no se pudo leer el golden: %v", err)
	}

	var esperado any
	if err := json.Unmarshal(golden, &esperado); err != nil {
		t.Fatalf("golden inválido: %v", err)
	}
	var obtenido any
	if err := json.Unmarshal(cuerpo, &obtenido); err != nil {
		t.Fatalf("respuesta inválida: %v", err)
	}
	if !reflect.DeepEqual(esperado, obtenido) {
		t.Fatalf("la respuesta no coincide con el golden\nobtenido: %s\nesperado: %s", cuerpo, golden)
	}
}

func TestCrearEjemploYVerificarloEnElListado(t *testing.T) {
	entorno := levantarEntorno(t)

	estado, cuerpo := solicitar(t, entorno.servidor.URL+"/api/v1/ejemplos", http.MethodPost, `{"nombre":"Cuarto ejemplo","descripcion":"Creado por la prueba e2e."}`)
	if estado != http.StatusCreated {
		t.Fatalf("estado inesperado al crear: %d, cuerpo: %s", estado, cuerpo)
	}

	var creado struct {
		ID          string `json:"id"`
		Nombre      string `json:"nombre"`
		Descripcion string `json:"descripcion"`
	}
	if err := json.Unmarshal(cuerpo, &creado); err != nil {
		t.Fatalf("respuesta inválida al crear: %v", err)
	}
	if creado.ID == "" {
		t.Fatal("el ejemplo creado no tiene id")
	}
	if creado.Nombre != "Cuarto ejemplo" {
		t.Fatalf("nombre inesperado: %q", creado.Nombre)
	}

	estado, cuerpo = solicitar(t, entorno.servidor.URL+"/api/v1/ejemplos", http.MethodGet, "")
	if estado != http.StatusOK {
		t.Fatalf("estado inesperado al listar: %d, cuerpo: %s", estado, cuerpo)
	}

	var listado struct {
		Ejemplos []struct {
			ID     string `json:"id"`
			Nombre string `json:"nombre"`
		} `json:"ejemplos"`
	}
	if err := json.Unmarshal(cuerpo, &listado); err != nil {
		t.Fatalf("respuesta inválida al listar: %v", err)
	}
	if len(listado.Ejemplos) != 4 {
		t.Fatalf("se esperaban 4 ejemplos, se obtuvieron %d", len(listado.Ejemplos))
	}
	if listado.Ejemplos[3].ID != creado.ID {
		t.Fatalf("el último ejemplo no es el creado: %s", listado.Ejemplos[3].ID)
	}
}

func TestCrearEjemploRechazaNombreEnBlanco(t *testing.T) {
	entorno := levantarEntorno(t)

	estado, cuerpo := solicitar(t, entorno.servidor.URL+"/api/v1/ejemplos", http.MethodPost, `{"nombre":"   "}`)
	if estado != http.StatusBadRequest {
		t.Fatalf("estado inesperado: %d, cuerpo: %s", estado, cuerpo)
	}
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

func TestRankingMargenYRentabilidadPersisten(t *testing.T) {
	entorno := levantarEntorno(t)
	consulta := url.Values{}
	consulta.Set("desde", "2026-12-01T00:00:00Z")
	consulta.Set("hasta", "2027-01-01T00:00:00Z")
	consulta.Set("limite", "10")

	estado, cuerpo := solicitar(t, entorno.servidor.URL+"/api/v1/rankings/productos?"+consulta.Encode(), http.MethodGet, "")
	if estado != http.StatusOK {
		t.Fatalf("ranking devolvió %d: %s", estado, cuerpo)
	}
	var ranking struct {
		VentasConsideradas   int64 `json:"ventasConsideradas"`
		UnidadesConsideradas int64 `json:"unidadesConsideradas"`
		Omitidos             int64 `json:"omitidos"`
		Productos            []struct {
			Posicion   int    `json:"posicion"`
			ProductoID string `json:"productoId"`
			Unidades   int64  `json:"unidades"`
			Ingresos   int64  `json:"ingresos"`
		} `json:"productos"`
	}
	if err := json.Unmarshal(cuerpo, &ranking); err != nil {
		t.Fatalf("ranking inválido: %v", err)
	}
	if ranking.VentasConsideradas != 2 || ranking.UnidadesConsideradas != 8 || ranking.Omitidos != 1 {
		t.Fatalf("totales de ranking inesperados: %+v", ranking)
	}
	if len(ranking.Productos) != 1 || ranking.Productos[0].ProductoID != "p1" ||
		ranking.Productos[0].Unidades != 8 || ranking.Productos[0].Ingresos != 1260 ||
		ranking.Productos[0].Posicion != 1 {
		t.Fatalf("productos de ranking inesperados: %+v", ranking.Productos)
	}

	estado, cuerpo = solicitar(t, entorno.servidor.URL+"/api/v1/margenes/productos?"+consulta.Encode(), http.MethodGet, "")
	if estado != http.StatusOK {
		t.Fatalf("márgenes devolvió %d: %s", estado, cuerpo)
	}
	var margenes struct {
		Totales struct {
			Ingresos            int64 `json:"ingresos"`
			Costo               int64 `json:"costo"`
			Margen              int64 `json:"margen"`
			MargenPorcentajeBps int64 `json:"margenPorcentajeBps"`
		} `json:"totales"`
		Productos []struct {
			ProductoID string `json:"productoId"`
			Costo      int64  `json:"costo"`
			Margen     int64  `json:"margen"`
		} `json:"productos"`
	}
	if err := json.Unmarshal(cuerpo, &margenes); err != nil {
		t.Fatalf("márgenes inválido: %v", err)
	}
	if margenes.Totales.Ingresos != 1260 || margenes.Totales.Costo != 860 ||
		margenes.Totales.Margen != 400 || margenes.Totales.MargenPorcentajeBps != 3174 {
		t.Fatalf("totales de margen inesperados: %+v", margenes.Totales)
	}
	if len(margenes.Productos) != 1 || margenes.Productos[0].Costo != 860 || margenes.Productos[0].Margen != 400 {
		t.Fatalf("margen por producto inesperado: %+v", margenes.Productos)
	}

	estado, cuerpo = solicitar(t, entorno.servidor.URL+"/api/v1/rentabilidades?"+consulta.Encode(), http.MethodGet, "")
	if estado != http.StatusOK {
		t.Fatalf("rentabilidad devolvió %d: %s", estado, cuerpo)
	}
	var rentabilidad struct {
		Ingresos            int64 `json:"ingresos"`
		Costo               int64 `json:"costo"`
		Margen              int64 `json:"margen"`
		MargenPorcentajeBps int64 `json:"margenPorcentajeBps"`
	}
	if err := json.Unmarshal(cuerpo, &rentabilidad); err != nil {
		t.Fatalf("rentabilidad inválida: %v", err)
	}
	if rentabilidad.Ingresos != 1260 || rentabilidad.Costo != 860 ||
		rentabilidad.Margen != 400 || rentabilidad.MargenPorcentajeBps != 3174 {
		t.Fatalf("rentabilidad inesperada: %+v", rentabilidad)
	}

	var total int
	if err := entorno.db.QueryRow("SELECT count(*) FROM resultados_analiticos").Scan(&total); err != nil {
		t.Fatalf("no se pudo contar los resultados: %v", err)
	}
	if total != 3 {
		t.Fatalf("se esperaban 3 resultados persistidos, se encontraron %d", total)
	}

	var costoPersistido int64
	if err := entorno.db.QueryRow("SELECT costo FROM resultados_analiticos WHERE tipo = 'rentabilidad'").Scan(&costoPersistido); err != nil {
		t.Fatalf("no se pudo leer el costo persistido: %v", err)
	}
	if costoPersistido != 860 {
		t.Fatalf("el costo histórico persistido debía ser 860, fue %d", costoPersistido)
	}
}

func TestAnaliticaDevuelve503SiUnProveedorFalla(t *testing.T) {
	consulta := url.Values{}
	consulta.Set("desde", "2026-12-01T00:00:00Z")
	consulta.Set("hasta", "2027-01-01T00:00:00Z")

	entorno := levantarEntornoCon(t, productosFalsos{productos: productosDemo()}, ventasFalsas{err: errors.New("caído")})
	estado, cuerpo := solicitar(t, entorno.servidor.URL+"/api/v1/rentabilidades?"+consulta.Encode(), http.MethodGet, "")
	if estado != http.StatusServiceUnavailable {
		t.Fatalf("se esperaba 503, se obtuvo %d: %s", estado, cuerpo)
	}
}

func TestAnaliticaDevuelve422ConPeriodoInvalido(t *testing.T) {
	entorno := levantarEntorno(t)
	consulta := url.Values{}
	consulta.Set("desde", "2027-01-01T00:00:00Z")
	consulta.Set("hasta", "2026-12-01T00:00:00Z")

	estado, cuerpo := solicitar(t, entorno.servidor.URL+"/api/v1/rentabilidades?"+consulta.Encode(), http.MethodGet, "")
	if estado != http.StatusUnprocessableEntity {
		t.Fatalf("se esperaba 422, se obtuvo %d: %s", estado, cuerpo)
	}
}

type entorno struct {
	servidor *httptest.Server
	db       *sql.DB
}

type productosFalsos struct {
	productos []clientes.Producto
	err       error
}

func (p productosFalsos) Listar(context.Context) ([]clientes.Producto, error) {
	return p.productos, p.err
}

type ventasFalsas struct {
	ventas []clientes.Venta
	err    error
}

func (v ventasFalsas) ListarPeriodo(context.Context, time.Time, time.Time) ([]clientes.Venta, error) {
	return v.ventas, v.err
}

var instanteAnalitica = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func productosDemo() []clientes.Producto {
	return []clientes.Producto{
		{ID: "p1", SKU: "BEB-000001", Nombre: "Café molido 1 kg", CostoUnitario: 9999, PermiteVenta: true, Activo: true},
		{ID: "p2", SKU: "HOG-000001", Nombre: "Taza cerámica", CostoUnitario: 50, PermiteVenta: false, Activo: true},
	}
}

func ventasDemo() []clientes.Venta {
	return []clientes.Venta{
		{
			ID:     "v1",
			Fecha:  time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC),
			Estado: "confirmada",
			Detalles: []clientes.Detalle{
				{ProductoID: "p1", Cantidad: 5, PrecioUnitario: 150, CostoUnitario: 100, Subtotal: 750},
				{ProductoID: "p2", Cantidad: 2, PrecioUnitario: 100, CostoUnitario: 50, Subtotal: 200},
			},
		},
		{
			ID:     "v2",
			Fecha:  time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC),
			Estado: "confirmada",
			Detalles: []clientes.Detalle{
				{ProductoID: "p1", Cantidad: 3, PrecioUnitario: 170, CostoUnitario: 120, Subtotal: 510},
			},
		},
		{
			ID:     "v3",
			Fecha:  time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
			Estado: "confirmada",
			Detalles: []clientes.Detalle{
				{ProductoID: "p1", Cantidad: 100, PrecioUnitario: 150, CostoUnitario: 100, Subtotal: 15000},
			},
		},
	}
}

func levantarEntorno(t *testing.T) *entorno {
	t.Helper()
	return levantarEntornoCon(t, productosFalsos{productos: productosDemo()}, ventasFalsas{ventas: ventasDemo()})
}

func levantarEntornoCon(t *testing.T, productos service.ProveedorProductos, ventas service.ProveedorVentas) *entorno {
	t.Helper()

	// La serialización de timestamptz depende de time.Local. La prueba fija UTC
	// para que el golden sea determinista en cualquier equipo.
	time.Local = time.UTC

	urlBaseDatos := urlDeBaseDeDatos(t)

	dbSQL, err := sql.Open("pgx", urlBaseDatos)
	if err != nil {
		t.Fatalf("no se pudo abrir la conexión SQL: %v", err)
	}
	t.Cleanup(func() { _ = dbSQL.Close() })

	var versionPostgres string
	if err := dbSQL.QueryRow("SHOW server_version").Scan(&versionPostgres); err != nil {
		t.Fatalf("no se pudo leer la versión de PostgreSQL: %v", err)
	}
	if !strings.HasPrefix(versionPostgres, "17.11") {
		t.Fatalf("PostgreSQL %s no coincide con la versión exacta 17.11 del DAS", versionPostgres)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("no se pudo configurar goose: %v", err)
	}
	if err := goose.Up(dbSQL, directorioSQL+"/migrations"); err != nil {
		t.Fatalf("no se pudieron aplicar las migraciones: %v", err)
	}

	if _, err := dbSQL.Exec("TRUNCATE TABLE ejemplos, resultados_analiticos"); err != nil {
		t.Fatalf("no se pudo limpiar las tablas: %v", err)
	}

	seed, err := os.ReadFile(directorioSQL + "/seed/seed.sql")
	if err != nil {
		t.Fatalf("no se pudo leer el seed: %v", err)
	}
	if _, err := dbSQL.Exec(string(seed)); err != nil {
		t.Fatalf("no se pudo aplicar el seed: %v", err)
	}

	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()

	pool, err := pgxpool.New(ctx, urlBaseDatos)
	if err != nil {
		t.Fatalf("no se pudo crear el pool: %v", err)
	}
	t.Cleanup(pool.Close)

	cfg := config.Config{
		Entorno:      "test",
		Puerto:       0,
		DatabaseURL:  urlBaseDatos,
		FrontendURL:  "http://localhost:5170",
		ZonaHoraria:  "UTC",
		ProductosURL: "http://productos.test",
		VentasURL:    "http://ventas.test",
	}
	consultas := repository.New(pool)
	servicio := service.Nuevo(store.Nuevo(consultas))
	analitica := service.NuevaAnalitica(
		store.NuevoResultados(consultas),
		productos,
		ventas,
		func() time.Time { return instanteAnalitica },
	)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler, _ := api.Construir(cfg, servicio, analitica, pool, logger, "test")

	servidor := httptest.NewServer(handler)
	t.Cleanup(servidor.Close)
	return &entorno{servidor: servidor, db: dbSQL}
}

func urlDeBaseDeDatos(t *testing.T) string {
	t.Helper()

	if url := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL")); url != "" {
		return url
	}

	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancelar()

	contenedor, err := postgres.Run(ctx, imagenPostgres,
		postgres.WithDatabase("pingeso"),
		postgres.WithUsername("pingeso"),
		postgres.WithPassword("pingeso"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Skipf("Docker no está disponible para la prueba e2e: %v", err)
	}
	t.Cleanup(func() {
		_ = testcontainers.TerminateContainer(contenedor)
	})

	url, err := contenedor.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("no se pudo obtener la cadena de conexión: %v", err)
	}
	return url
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
