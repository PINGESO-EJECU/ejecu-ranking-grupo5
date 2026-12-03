# Preparación local de integración — sin validar

Esta copia no es una rama ni un worktree. Véase [estado y pasos](docs/integracion/estado.md).
Los generados y el lockfile requieren regeneración; no se han ejecutado pruebas ni Compose.

# pingeso-grupo5

Microservicio del grupo 5 de PINGESO, semestre 2-2026. Base reutilizable con Go, React,
PostgreSQL y controles de calidad y seguridad.

**Hito 0 en revisión; no cerrado.** Nombre y número del servicio pendientes. El contrato
actual incluye salud técnica, ejemplos y las consultas de ranking y rentabilidad. Vite 8.1.5
tiene un HIGH confirmado y se conserva por DAS hasta aprobación del jefe; el check seguridad
debe bloquearlo. También hay vulnerabilidades alcanzables en Go y x/text documentadas en la guía.

- [Guía del pipeline, comandos y pendientes](docs/pipeline-hito0.md)
- [Decisiones del contrato de rentabilidad](docs/decisiones.md)
- [Modos de falla técnicos](docs/modos-de-falla.md)
- [Validaciones locales](docs/evidencias/validacion-local.md)
- [Actualizaciones pendientes de aprobación](docs/actualizaciones-pendientes.md)
- [Comparación Sonar / DAS](docs/sonar-das.md)
- [DAS](docs/referencias/DAS%20—%20Desarrollo%20de%20Microservicios.md)
- [Contrato técnico generado](contracts/openapi.yaml)

## Ranking y rentabilidad

El módulo consume productos de G3 y ventas confirmadas de G9. Expone:

- `GET /api/v1/rankings/productos?desde=YYYY-MM-DD&hasta=YYYY-MM-DD&limite=10`
- `GET /api/v1/rentabilidad/productos?desde=YYYY-MM-DD&hasta=YYYY-MM-DD&incluir_porcentaje=false`
- `GET /api/v1/rentabilidad/total?desde=YYYY-MM-DD&hasta=YYYY-MM-DD`

Las fechas son inclusivas en `America/Santiago`. Si falta el costo histórico de una línea,
se conservan los ingresos y el costo, margen o porcentaje se informan como `null`. Configurar
`PRODUCTOS_URL` y `VENTAS_URL` junto con las variables ya exigidas por la base técnica.

Inicio: Go 1.26.11, Node 22.22.0 y pnpm 10.13.1. Ejecutar `pnpm install --frozen-lockfile`,
`pnpm exec lefthook install` y `pnpm verify`. Para Compose, completar `.env.example` como
`.env` y acordar los puertos 51N0/51N1. No asumir N=5.

[PR #1 en borrador](https://github.com/danieldiaz77-LAB/pingeso-grupo5/pull/1).
La [validación de las correcciones](https://github.com/danieldiaz77-LAB/pingeso-grupo5/actions/runs/42739207546) aprobó calidad:
Sonar midió 95,1% de cobertura nueva y Quality Gate OK, sin incidencias abiertas.
Seguridad falló por dependencias e imagen fue omitido. El hito sigue abierto.

El servidor SPA carga un catálogo de archivos regulares al iniciar y rechaza bundles con
enlaces simbólicos. Las nueve pruebas e2e con PostgreSQL real pasaron; la cobertura local
Go es 95% y no se confunde con la medición de Sonar. Compose completo fue validado con
puertos provisionales hasta confirmar el número del servicio. El bundle debe reiniciarse
para reflejar cambios en archivos. Las versiones pendientes de aprobación se conservan.
