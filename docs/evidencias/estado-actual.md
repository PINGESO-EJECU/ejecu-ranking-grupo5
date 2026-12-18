# Estado actual y evidencia

Fecha de revisión local: 18 de diciembre de 2026.

## Commit remoto de referencia

`dbcfe31` en `main` (merge del PR #30):

- Checks de GitHub Actions: `calidad`, `seguridad` e `imagen` en **success**.
- SonarCloud: Quality Gate **OK**; cobertura nueva **85,5%**, duplicación **0%**,
  hotspots revisados **100%**, ratings A.
- Verificación consultada en GitHub Actions y SonarCloud.

Estos resultados corresponden al código ya integrado en `main` antes de los cambios
locales de este árbol de trabajo. No acreditan todavía el commit final que incluya la
eliminación de ejemplos, la ampliación de auditoría y los ajustes de permisos.

## Verificación local de este árbol

- `go test -count=1 ./internal/... ./cmd/...`: aprobado.
- `go vet ./...`: sin errores.
- `go test -tags e2e ./e2e -run '^$'`: compilación de e2e aprobada.
- `tsc --noEmit` en `apps/web`: aprobado tras regenerar tipos.
- Vitest en `apps/web`: 5 archivos, 16 pruebas aprobadas; cobertura local de líneas 93,96%.
- Vite actualizado de 8.1.6 a 8.1.7 por el aviso crítico `GHSA-p4f5-76q4-ffq7`; lockfile
  regenerado con pnpm.
- `pnpm audit --audit-level high`: **sin vulnerabilidades conocidas**.
- `vite build`: aprobado con Vite 8.1.7.
- `oxlint --deny-warnings` + `scripts/arquitectura.mjs`: aprobado.
- `prettier --check .`: aprobado.
- CI de seguridad: Gitleaks `v8.30.1` se ejecuta con la CLI oficial fijada por versión
  en lugar de `gitleaks-action`, porque la action v3 exige una licencia para
  organizaciones (`GITLEAKS_LICENSE`).
- Go actualizado a `1.26.12` en `go.mod`, CI y Dockerfiles por las vulnerabilidades de
  stdlib corregidas en esa versión. Imagen de build fijada como
  `golang:1.26.12-alpine3.24@sha256:331a6c8bb44067c328e5bf9b1dece056b1583432ece8f14fd160166c12fc98ef`
  (digest del índice OCI verificado en el registro oficial).
- `GOTOOLCHAIN=go1.26.12 go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...`:
  **No vulnerabilities found**.
- Contrato OpenAPI regenerado coincide con `contracts/openapi.yaml`; sqlc regenerado sin
  archivos de ejemplo.
- `pnpm check:contract`: `oasdiff` ignora solo la ruta técnica retirada
  `/api/v1/ejemplos` y mantiene el bloqueo de cualquier otro cambio incompatible.
- El script de contrato ahora imprime `stdout` y `stderr` cuando un comando falla, para no
  ocultar el detalle de `oasdiff`.
- SonarCloud recibe explícitamente `sonar.pullrequest.key`, `sonar.pullrequest.branch` y
  `sonar.pullrequest.base` en eventos `pull_request`, evitando la autoconfiguración del PR
  que fallaba al consultar la integración GitHub. En push a `main` el scan mantiene el
  comportamiento normal.
- `gofmt`: sin diferencias.

Los e2e que requieren PostgreSQL real, el `pnpm verify` completo y los escaneos del commit
final deben ejecutarse en CI/Linux tras el push. Los reportes históricos de noviembre se
conservan en `docs/evidencias/` únicamente como registro del Hito 0.
