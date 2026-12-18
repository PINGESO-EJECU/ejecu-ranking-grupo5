# Versiones, actualizaciones y evidencia

Las propuestas de actualización del Hito 0 fueron aplicadas en el repositorio. El estado
vigente es:

| Componente            | Versión actual                 | Dónde se fija                         |
| --------------------- | ------------------------------ | ------------------------------------- |
| Go / toolchain        | 1.26.0 + `toolchain go1.26.12` | `apps/api/go.mod`, CI y Dockerfiles   |
| `golang.org/x/text`   | 0.41.0                         | `apps/api/go.mod`                     |
| Vite                  | 8.1.7                          | `pnpm-workspace.yaml`                 |
| Vitest / coverage-v8  | 4.1.12                         | `pnpm-workspace.yaml`                 |
| Goose                 | v3.30.1                        | `Makefile`, `Dockerfile.migrate` y CI |
| Alpine de migraciones | 3.24.4                         | `apps/api/Dockerfile.migrate`         |

## Evidencia remota conocida

En `main` (`dbcfe31`, merge del PR #30):

- `calidad`, `seguridad` e `imagen`: **success**.
- SonarCloud: Quality Gate **OK**, cobertura nueva **85,5%**, duplicación **0%**,
  hotspots revisados **100%**, ratings de fiabilidad/seguridad/mantenibilidad **A**.

Estos datos corresponden al commit remoto anterior a los cambios locales de auditoría,
roles, deduplicación y eliminación del módulo de ejemplo. Deben repetirse y adjuntarse
tras el commit/push final.

## Pendientes

- Confirmar con el jefe la diferencia del gate Sonar: `Sonar way` permite duplicación
  `<= 3%` y el DAS exige `< 3%`; el valor medido es 0%, pero conviene ajustar la condición
  administrativa.
- Mantener el seguimiento de dependencias Dependabot sin mezclar actualizaciones en PR de
  funcionalidad.
- El detalle histórico del Hito 0 se conserva en `docs/evidencias/validacion-local.md` y
  `docs/pipeline-hito0.md`; el estado actual está en `docs/evidencias/estado-actual.md`.
