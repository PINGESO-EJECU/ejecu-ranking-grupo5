# Acuerdos y pendientes del contrato de rentabilidad

## Consultas del Grupo 5

- El ranking ordena por unidades vendidas y desempata por UUID ascendente.
- Las tres consultas reciben fechas inclusivas en America/Santiago. Un intervalo de un día es válido.
- El margen por producto devuelve ingresos, costos y margen en pesos chilenos enteros. Con `incluir_porcentaje=true` devuelve también el porcentaje, o `null` si no puede calcularse. Si falta el costo, el costo y el margen son `null`.
- La definición de rentabilidad total como suma de márgenes es provisional. El mock distingue un período sin ventas de un período con ventas cuyo costo no está completo.
- En desarrollo y pruebas, los mocks usan un conjunto ficticio del 10 de noviembre de 2026. En producción las consultas responden 503 hasta integrar la lógica real. Se aplica el mecanismo de autenticación existente y aún queda definir los permisos para consultar costos.

## Dependencias

- **Ventas (G9):** `GET /api/ventas` acepta `limite` y `desplazamiento`. Devuelve ventas con `id`, `fecha`, `estado` y `detalles`. Cada detalle declara `producto_id` como UUID, además de `nombre`, `cantidad`, `precio_unitario`, `subtotal` y `costo_unitario`.
- **Productos (G3):** `Producto.id` es UUID y `GET /api/productos/{id}` devuelve productos activos. Su costo unitario es vigente, mutable y con IVA incluido.
- **Propuesta:** conservar el nombre que viene en la línea de venta para poder mostrar productos luego de su baja. Usar el costo de la línea como histórico solo después de confirmar con G9 que se captura al registrar la venta y no se recalcula al consultar.
- **Pendientes con G9:** confirmar que `producto_id` referencia `Producto.id` de G3, qué valores de `estado` computan, cómo se reflejan anulaciones y devoluciones, y si `subtotal` y `costo_unitario` incluyen IVA o descuentos. El listado no documenta filtro por fecha, orden estable ni cursor. Acordar cómo detectar ventas nuevas y cambios de estado sin omitir registros.
- Las especificaciones recibidas están en `contracts/externos/` para construir clientes o simular proveedores.
