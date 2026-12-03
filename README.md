# pingeso-grupo5

Microservicio del grupo 5 de PINGESO, semestre 2-2026. Base reutilizable con Go, React, PostgreSQL y controles de calidad y seguridad.

Este repositorio contiene el **módulo de ranking y rentabilidad** del DAS sobre la plantilla técnica: un backend Go con Huma, un frontend React entregado como microcomponente y una base PostgreSQL propia. El servicio consume los productos del Grupo 3 y las ventas del Grupo 9 mediante contratos HTTP externos fijados.

## Alcance de esta etapa

Incluido:

- Backend Go con capas `Handler -> Service -> Store`.
- API Huma con OpenAPI generado desde structs.
- PostgreSQL, migraciones Goose, consultas sqlc y seed de demostración.
- Frontend React + TypeScript + Vite + Tailwind.
- Módulo de ranking por unidades, margen por producto y rentabilidad total.
- Clientes HTTP tipados para Productos (Grupo 3) y Ventas (Grupo 9), con
  propagación de credenciales y `X-Request-Id`.
- Persistencia append-only de cada cálculo en `resultados_analiticos`.
- Microcomponente autocontenido `Ejemplos` (demostración de la plantilla).
- MSW opcional para desarrollo sin backend.
- Pruebas unitarias y e2e con PostgreSQL real.
- Documentación de modos de falla.

Fuera de esta etapa, a cargo de otros integrantes:

- `Dockerfile`, `Dockerfile.migrate` y `docker-compose.yaml`.
- Pipeline de CI, SonarQube, Trivy, Gitleaks, Dockle y hooks.
- `contracts/openapi.yaml` final (el generado por Huma no se commitea aún).

## Versiones fijadas

### Backend

| Componente | Versión |
|---|---|
| Go | 1.26.5 |
| Huma | v2.34.1 |
| pgx | v5.10.0 |
| sqlc | v1.29.0 |
| Goose | v3.24.1 |
| golang-jwt/jwt | v5.3.1 |
| keyfunc | v3.9.1 |
| Testcontainers PostgreSQL | v0.43.0 |

### Frontend

| Componente | Versión |
|---|---|
| Node.js | 22.22.0 |
| pnpm | 10.13.1 |
| React / React DOM | 19.2.8 |
| TypeScript | 6.0.3 |
| Vite | 8.1.5 |
| `@vitejs/plugin-react` | 6.0.4 |
| Tailwind CSS / plugin Vite | 4.3.3 |
| `@base-ui/react` | 1.6.0 |
| React Router | 8.3.0 |
| TanStack React Query | 5.101.4 |
| React Hook Form | 7.83.0 |
| openapi-fetch | 0.15.2 |
| openapi-typescript | 7.13.0 |
| MSW | 2.15.0 |
| Vitest | 4.1.10 |

## Estructura

```text
apps/api/                  Backend Go
  cmd/api/                 Arranque de la API
  cmd/contrato/            Generación del OpenAPI desde Huma
  internal/api/            Handlers, structs, middleware y auth placeholder
  internal/clientes/       Clientes HTTP de Productos y Ventas
  internal/service/        Reglas de negocio (ejemplos y analítica)
  internal/store/          Acceso a PostgreSQL
  internal/repository/     Código generado por sqlc
  db/migrations/           Migraciones Goose
  db/queries/              Consultas SQL para sqlc
  db/seed/                 Datos de demostración
  e2e/                     Prueba de integración con PostgreSQL real

apps/web/                  Frontend React
  public/                  Service worker de MSW
  src/componentes/         Microcomponentes (analítica, ranking, márgenes, rentabilidad)
  src/features/            Aplicación local que monta los microcomponentes
  src/api/                 Tipos del contrato y clientes de analítica
  src/mocks/               Handlers MSW

contracts/                 Contrato OpenAPI (generado por script)
  externos/                Contratos fijados de Productos y Ventas
docs/                      Modos de falla
```

## Requisitos locales

- Go 1.26.5
- Node.js 22.22.0
- pnpm 10.13.1
- PostgreSQL 17.11 local o Docker para las pruebas e2e
- Docker, solo si se usan Testcontainers en vez de `TEST_DATABASE_URL`

El repositorio fija las versiones en `.nvmrc`, `package.json`, `go.mod` y `pnpm-workspace.yaml`. `pnpm` rechaza Node distinto de 22.22.0 y la prueba e2e rechaza PostgreSQL distinto de 17.11.

## Ejecución local

### 1. Instalar dependencias

```powershell
corepack enable
corepack prepare pnpm@10.13.1 --activate
pnpm install
```

### 2. Generar el repositorio sqlc

```powershell
pnpm generate
```

### 3. Levantar PostgreSQL temporal

El puerto 5432 puede estar ocupado. En esta guía se usa 5433.

```powershell
docker run --rm -d --name pingeso-grupo5-dev-db `
  -e POSTGRES_USER=pingeso `
  -e POSTGRES_PASSWORD=pingeso `
  -e POSTGRES_DB=pingeso `
  -p 5433:5432 `
  postgres:17.11@sha256:ff87138949ad9a46f32ff23bd6852b52ce024a13dffe9b4087be98292cdd3b4f
```

### 4. Aplicar migraciones y seed

```powershell
$env:DATABASE_URL = "postgres://pingeso:pingeso@localhost:5433/pingeso?sslmode=disable"

Push-Location apps/api
go run github.com/pressly/goose/v3/cmd/goose@v3.24.1 -dir db/migrations postgres $env:DATABASE_URL up
$env:PGCLIENTENCODING = "UTF8"
Get-Content db/seed/seed.sql -Raw -Encoding UTF8 | docker exec -i -e PGCLIENTENCODING=UTF8 pingeso-grupo5-dev-db psql -U pingeso -d pingeso
Pop-Location
```

Si usas un PostgreSQL local en lugar de Docker, aplica el seed con `psql`:

```powershell
$env:PGCLIENTENCODING = "UTF8"
psql "$env:DATABASE_URL" -f apps/api/db/seed/seed.sql
```

### 5. Levantar la API

```powershell
$env:API_PORT = "5171"
$env:API_ENV = "dev"
$env:DATABASE_URL = "postgres://pingeso:pingeso@localhost:5433/pingeso?sslmode=disable"
$env:AUTH_JWKS_URL = ""
$env:FRONTEND_URL = "http://localhost:5170"
$env:TZ = "America/Santiago"
$env:PRODUCTOS_URL = "http://localhost:5131"
$env:VENTAS_URL = "http://localhost:5141"

pnpm dev:api
```

La API queda en `http://localhost:5171`. Los endpoints de analítica requieren que
Productos (Grupo 3, puerto 5131) y Ventas (Grupo 9, puerto 5141) estén disponibles;
si alguno falla, la API responde `503` sin entregar resultados parciales.

### 6. Levantar el frontend

En otra terminal:

```powershell
pnpm dev:web
```

La página queda en `http://localhost:5170`. Vite reenvía `/api`, `/healthz` y `/readyz` a la API en `5171`.

Para trabajar sin backend:

```powershell
pnpm dev:web:mock
```

## Endpoints

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/healthz` | Proceso vivo |
| GET | `/readyz` | PostgreSQL responde |
| GET | `/api/v1/ejemplos` | Lista los ejemplos |
| POST | `/api/v1/ejemplos` | Crea un ejemplo |
| GET | `/api/v1/rankings/productos` | Ranking por unidades (`desde`, `hasta`, `limite`) |
| GET | `/api/v1/margenes/productos` | Margen por producto (`desde`, `hasta`, `limite`) |
| GET | `/api/v1/rentabilidades` | Rentabilidad total (`desde`, `hasta`) |
| GET | `/api/docs` | Documentación interactiva en `dev` |

## Ranking y rentabilidad

Los endpoints de analítica reciben un período `[desde, hasta)` en RFC 3339 y
solo consideran ventas con estado `confirmada`. El costo utilizado es el
`costo_unitario` histórico registrado en cada línea de venta, no el costo actual
del producto. Se excluyen las líneas cuyo producto no exista en Grupo 3, no
permita venta o no tenga costo positivo; esas líneas se informan como `omitidos`.

- `rankings/productos`: ordena por unidades descendente y usa `limite` (1 a 100).
- `margenes/productos`: calcula ingresos, costo, margen y margen en basis points
  (`margen * 10000 / ingresos`, truncado). `limite` va de 1 a 100.
- `rentabilidades`: consolida los mismos totales para todo el período.

Cada cálculo se persiste como una instantánea append-only en
`resultados_analiticos` junto al tipo, período, parámetros, versión de regla y
payload. Si la persistencia falla, la API responde `500`; si un proveedor falla,
responde `503`. Los montos viajan como enteros CLP y el frontend los formatea.

Ejemplo:

```powershell
Invoke-RestMethod `
  -Uri "http://localhost:5171/api/v1/rankings/productos?desde=2026-12-01T00:00:00Z&hasta=2027-01-01T00:00:00Z&limite=10"
```

Ejemplo de alta:

```powershell
Invoke-RestMethod -Method Post `
  -Uri http://localhost:5171/api/v1/ejemplos `
  -ContentType "application/json" `
  -Body '{"nombre":"Ejemplo desde PowerShell","descripcion":"Prueba de la API"}'
```

## Pruebas

```powershell
pnpm verify
pnpm test:api
```

`pnpm verify` ejecuta typecheck, pruebas web y build del frontend. La prueba e2e usa Testcontainers; si Docker no está disponible se omite. Define `TEST_DATABASE_URL` para usar una base existente en lugar de crear un contenedor. Para ejecutar toda la verificación del backend contra una base existente:

```powershell
$env:GOTOOLCHAIN = "go1.26.5"
$env:TEST_DATABASE_URL = "postgres://pingeso:pingeso@localhost:5433/pingeso_e2e?sslmode=disable"

Push-Location apps/api
go vet ./...
go test ./...
Pop-Location
```

## Contrato

El script `pnpm codegen` genera `contracts/openapi.yaml` desde Huma y luego los tipos TypeScript. El YAML final lo valida el integrante encargado del contrato. Mientras no se commitea, el frontend usa los tipos de `apps/web/src/api/esquema.ts`.

Los contratos externos fijados están en `contracts/externos/productos.yaml` y
`contracts/externos/ventas.yaml`, copiados desde los repositorios de Grupo 3 y
Grupo 9. No se editan en este repositorio: si cambian, se vuelve a copiar la
revisión acordada y se ajustan los clientes tipados.

## Autenticación

La API deja preparado `AUTH_JWKS_URL` y un middleware de autenticación. En desarrollo, si la variable está vacía, los endpoints son públicos. La validación real con el JWKS del servicio de identidad se conecta cuando el Grupo 6 entregue sus llaves.

## Notas

- La API no migra al arrancar. Siempre se ejecuta Goose antes.
- MSW requiere `apps/web/public/mockServiceWorker.js`. Se regenera con `pnpm --filter @pingeso-grupo5/web exec msw init public --save`.
- Los cálculos usan enteros CLP y evitan floats; las fechas se persisten como `timestamptz`.
- El IVA y los permisos finos por rol quedan fuera de esta entrega.
- No se commitean secretos. `.env.example` solo contiene valores de ejemplo.
