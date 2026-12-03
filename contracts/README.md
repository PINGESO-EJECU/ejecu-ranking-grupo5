# Contratos

Esta carpeta contiene el contrato OpenAPI propio y los contratos externos de los
servicios que consume el módulo.

## Contrato propio

El contrato se genera desde los structs Huma:

```powershell
pnpm codegen:contrato
```

Eso escribe `contracts/openapi.yaml`. Luego, los tipos TypeScript se generan con:

```powershell
pnpm codegen:tipos
```

## Contrato vigente

El contrato de rentabilidad es la fuente de verdad para este módulo:

- `GET /api/v1/rankings/productos?desde&hasta&limite`
- `GET /api/v1/rentabilidad/productos?desde&hasta&incluir_porcentaje`
- `GET /api/v1/rentabilidad/total?desde&hasta`

Los períodos usan fechas `YYYY-MM-DD` inclusivas en `America/Santiago` y los
montos se expresan en CLP. El porcentaje de margen solo se incluye cuando se
solicita con `incluir_porcentaje=true`; puede ser `null` si falta el costo o los
ingresos son cero.

## Contratos externos

Los contratos fijados son:

- `externos/grupo-3-productos.yaml`: contrato del Grupo 3. Se usa
  `GET /api/productos`.
- `externos/grupo-9-ventas.yaml`: contrato del Grupo 9. Se usa
  `GET /api/ventas`.

No se editan en este repositorio. Si un proveedor cambia su contrato, se copia la
nueva revisión acordada y se ajustan los clientes tipados en
`apps/api/internal/clientes/`.
