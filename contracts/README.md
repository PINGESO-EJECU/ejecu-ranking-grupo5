# Contratos

Esta carpeta contiene el contrato OpenAPI propio y los contratos externos de los
servicios que consume el módulo.

## Contrato propio

El contrato se genera desde los structs Huma:

```powershell
pnpm codegen:contrato
```

Eso escribe `contracts/openapi.yaml`. El archivo generado debe revisarlo y
validarlo el integrante encargado del contrato antes de commitearlo.

Luego, los tipos TypeScript se generan con:

```powershell
pnpm codegen:tipos
```

## Estado actual del prototipo

El prototipo no commitea `openapi.yaml` porque esa parte está asignada a otro
integrante. El frontend usa tipos en `apps/web/src/api/esquema.ts`.

El contrato propio cubre:

- `GET /api/v1/rankings/productos?desde&hasta&limite`
- `GET /api/v1/margenes/productos?desde&hasta&limite`
- `GET /api/v1/rentabilidades?desde&hasta`

Los períodos usan RFC 3339 con extremo superior exclusivo `[desde, hasta)`.

## Contratos externos

Los contratos fijados son:

- `externos/productos.yaml`: copia de `contracts/openapi.yaml` del Grupo 3
  (`ejecu-productos`). Se usa `GET /api/productos`.
- `externos/ventas.yaml`: copia de `contracts/openapi.yaml` del Grupo 9
  (`ejecu-registro-ventas`). Se usa `GET /api/ventas`.

No se editan en este repositorio. Si un proveedor cambia su contrato, se copia la
nueva revisión acordada y se ajustan los clientes tipados en
`apps/api/internal/clientes/`.
