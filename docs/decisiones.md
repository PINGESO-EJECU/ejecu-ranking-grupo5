# Acuerdos y pendientes del módulo Ranking y Rentabilidad

## Consultas del Grupo 5

- El ranking ordena por unidades vendidas y desempata por SKU y UUID ascendente.
- Las tres consultas reciben fechas inclusivas en `America/Santiago`. Un intervalo de un día es válido.
- El margen por producto devuelve ingresos, costos y margen en pesos chilenos enteros. Con
  `incluir_porcentaje=true` devuelve también el porcentaje, o `null` si no puede calcularse.
  Si falta el costo histórico, el costo y el margen son `null`.
- La definición de rentabilidad total como suma de márgenes sigue siendo provisional hasta
  confirmación docente.
- Los cálculos se persisten en `resultados_analiticos` y cada operación deja un registro en
  `auditoria` con usuario, acción, recurso, parámetros, resultado, `request_id` y fecha.
- El backend usa lógica real en todos los endpoints; los mocks MSW quedan solo para la app
  local de desarrollo del frontend.

## Autorización

- El JWT se valida contra `AUTH_JWKS_URL` con algoritmos `EdDSA` o `RS256`, expiración
  obligatoria y `sub` en formato UUID.
- Los permisos se leen del claim `permisos` (`[]string`), alineado con el contrato observado
  en G9.
- Matriz acordada para pruebas:
  - Dueño/administrador: `ranking:consultar` y `rentabilidad:consultar`.
  - Vendedor: solo `ranking:consultar`.
  - Analista/contador: solo `rentabilidad:consultar`.
  - Sin permiso: `403` con `application/problem+json`.
- La matriz está cubierta en `apps/api/internal/api/acceso_test.go`; los nombres definitivos
  deben confirmarse con G6/Manuel antes de publicar el paquete UI.

## Contrato y retiro del módulo de ejemplo

- `/api/v1/ejemplos` era un endpoint técnico de la plantilla, sin consumidores de negocio.
  Fue retirado junto con su tabla mediante la migración `202612170002_eliminar_ejemplos.sql`.
- `pnpm check:contract` excluye explícitamente solo la ruta retirada `/api/v1/ejemplos` de
  la comparación con la base; cualquier otro cambio incompatible sigue bloqueando el PR
  mediante `oasdiff breaking --fail-on ERR`.

## Dependencias

- **Ventas (G9):** `GET /api/ventas` acepta `limite` y `desplazamiento`. Devuelve ventas con
  `id`, `fecha`, `estado` y `detalles`. Cada detalle declara `producto_id` como UUID, además
  de `nombre`, `cantidad`, `precio_unitario`, `subtotal` y `costo_unitario`.
- **Productos (G3):** `Producto.id` es UUID y `GET /api/productos` lista productos activos.
  El contrato actual agrega `precio_venta` y categorías; la copia en `contracts/externos/`
  debe actualizarse a la revisión acordada. El costo actual es vigente, mutable y con IVA
  incluido; por eso el cálculo usa el costo histórico de la línea de venta.
- **Ventas repetidas:** la paginación por desplazamiento puede repetir una venta si cambian
  los datos entre páginas; el cliente y el servicio deduplican por `venta.ID`.
- **Pendientes con G9:** confirmar que `producto_id` referencia `Producto.id` de G3, qué
  estados computan, cómo se reflejan anulaciones y devoluciones, y si `subtotal` y
  `costo_unitario` incluyen IVA o descuentos. También falta acordar filtro por fecha, orden
  estable o cursor para una sincronización incremental sin omisiones.
- Las especificaciones recibidas están en `contracts/externos/` para construir clientes o
  simular proveedores.
