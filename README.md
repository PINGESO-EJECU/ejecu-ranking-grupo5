# Ranking y Rentabilidad — Grupo 5

Microservicio del grupo 5 de PINGESO, semestre 2-2026, construido sobre la base técnica
del DAS: Go, Huma, PostgreSQL 17, migraciones Goose, sqlc, React y controles de calidad y
seguridad en CI.

## Estado actual

Hito 2 implementado en el árbol de trabajo, pendiente de commit/PR y de ejecución de los
e2e reales del commit final:

- Lógica real de ranking, margen por producto y rentabilidad total, sin respuestas
  simuladas en el backend.
- Persistencia propia en PostgreSQL con migraciones Goose y consultas sqlc.
- Registro de auditoría transaccional para cada cálculo: usuario, acción, recurso,
  parámetros, resultado, `request_id` y fecha.
- Autorización por permisos del JWT (`sub` UUID + `permisos []string`) con rechazo `403`
  en formato RFC 9457.
- Deduplicación de ventas por ID durante la paginación de G9 y en la agregación del
  servicio.
- Módulo de ejemplo `/api/v1/ejemplos` retirado; una migración nueva elimina su tabla sin
  editar la migración histórica.

## Endpoints

- `GET /api/v1/rankings/productos?desde=YYYY-MM-DD&hasta=YYYY-MM-DD&limite=10`
  - Permiso requerido: `ranking:consultar`.
- `GET /api/v1/rentabilidad/productos?desde=YYYY-MM-DD&hasta=YYYY-MM-DD&incluir_porcentaje=false`
  - Permiso requerido: `rentabilidad:consultar`.
- `GET /api/v1/rentabilidad/total?desde=YYYY-MM-DD&hasta=YYYY-MM-DD`
  - Permiso requerido: `rentabilidad:consultar`.

Las fechas son inclusivas en `America/Santiago`. Si falta el costo histórico de una línea,
se conservan los ingresos y el costo, margen o porcentaje se informan como `null`. Los
montos se expresan en pesos chilenos enteros.

### Matriz de permisos

| Rol de referencia     | Permisos en JWT                               | Acceso             |
| --------------------- | --------------------------------------------- | ------------------ |
| Dueño / administrador | `ranking:consultar`, `rentabilidad:consultar` | Los tres endpoints |
| Vendedor              | `ranking:consultar`                           | Solo ranking       |
| Analista / contador   | `rentabilidad:consultar`                      | Márgenes y total   |
| Sin permisos          | —                                             | `403`              |

El servicio de identidad (G6) debe emitir los permisos acordados en el claim `permisos`.
La matriz está cubierta en `apps/api/internal/api/acceso_test.go`.

## Integración con proveedores

- **Productos (G3):** `GET /api/productos`; se usa el catálogo para enriquecer SKU y
  nombre cuando está disponible. Si el producto histórico ya no existe o está inactivo,
  la venta no se descarta: se conserva el nombre de la línea de venta.
- **Ventas (G9):** `GET /api/ventas` con `limite` y `desplazamiento`; se pagina el período
  y se deduplican ventas repetidas por ID. El costo histórico se toma de
  `detalle.costo_unitario`; el listado actual de G9 no ofrece filtro por fecha ni cursor.
- Los clientes HTTP están en `apps/api/internal/clientes/` y reenvían cookie/Bearer y
  `X-Request-Id`.

### Pendientes de integración

- Confirmar con G9 el tratamiento de anulaciones, devoluciones, IVA/descuentos y la
  semántica exacta de `costo_unitario`; el listado por desplazamiento no permite una
  sincronización incremental confiable sin acuerdo de cursor/orden.
- Actualizar la copia del contrato de G3 en `contracts/externos/` cuando se acuerde la
  revisión vigente; el cliente actual tolera los campos adicionales del contrato nuevo.
- Confirmar con G6/Manuel los nombres definitivos de permisos y la validación de
  `iss`/`aud` si el contrato de identidad lo exige.
- El e2e real del commit final y las capturas/reportes de integración deben regenerarse
  tras el push.

## Ejecución local

Requisitos: Go 1.26.12, Node 22.22.0, pnpm 10.13.1, Docker/Compose y PostgreSQL 17.

```sh
corepack pnpm install --frozen-lockfile
corepack pnpm exec lefthook install
corepack pnpm verify
```

Generación de código:

```sh
corepack pnpm codegen
corepack pnpm check:generated
```

Para Compose, copiar `.env.example` a `.env`, completar los `replace-with-*`, definir los
puertos `51N0`/`51N1` que correspondan al servicio y ejecutar:

```sh
docker compose up -d --build
```

La API se sirve en `:8080` dentro del contenedor; PostgreSQL corre primero, luego `migrate`
y después `backend`. Los puertos públicos no se asumen por el número del grupo.

## Pruebas y calidad

- Unitarias y de contrato: `go test ./internal/... ./cmd/...` en `apps/api`.
- E2E backend con PostgreSQL real: `pnpm test:e2e:api` en Linux/WSL/CI.
- Frontend: `corepack pnpm --dir apps/web typecheck` y `corepack pnpm test`.
- Controles remotos: jobs `calidad`, `seguridad` e `imagen` en `.github/workflows/ci.yml`,
  con SonarCloud/Quality Gate, Gitleaks, govulncheck, audit, Hadolint, Trivy y Dockle.
- Evidencia y estado vigente: [docs/evidencias/estado-actual.md](docs/evidencias/estado-actual.md).

## Próximos pasos hacia Hito 3 / Ensamblaje LPS

1. Commitear y pushear la lógica actual; ejecutar CI y e2e real, y actualizar evidencias.
2. Validar con G3/G9 reales los contratos y datos de integración; ajustar clientes y
   contrato externo si corresponde.
3. Publicar imágenes `api`/`migrate` con SBOM y firma, y el paquete UI versionado con el
   contrato que consume.
4. Ejecutar el recorrido integrado con imágenes publicadas, sesión/permisos y Compose.
5. Completar la guía de consumidores y la presentación de aceptación.

## Documentación

- [Decisiones y pendientes](docs/decisiones.md)
- [Actualizaciones y versiones](docs/actualizaciones-pendientes.md)
- [Estado y evidencia actual](docs/evidencias/estado-actual.md)
- [DAS de referencia](docs/referencias/DAS%20—%20Desarrollo%20de%20Microservicios.md)
- [Contrato OpenAPI](contracts/openapi.yaml)

Los documentos `docs/pipeline-hito0.md` y `docs/evidencias/validacion-local.md` se
conservan como registro histórico del Hito 0; no describen por sí solos el estado del
commit actual.
