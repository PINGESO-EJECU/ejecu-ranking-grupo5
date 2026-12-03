# Modos de falla — ranking y rentabilidad

Este documento describe las fallas que el módulo debe detectar o resistir, cómo se
previenen y cómo se verifica que la protección funciona.

| Falla | Qué ocurre | Prevención | Verificación |
|---|---|---|---|
| Falta una variable obligatoria | El proceso no arranca | `config.Cargar` valida `API_PORT`, `API_ENV`, `DATABASE_URL`, `FRONTEND_URL`, `TZ`, `PRODUCTOS_URL` y `VENTAS_URL` | Ejecutar la API sin una variable y confirmar que termina con error |
| URL de proveedor inválida | El proceso no arranca | `urlDeServicio` exige http/https, host y quita la barra final | Arrancar con `PRODUCTOS_URL=ftp://x` y confirmar el error |
| PostgreSQL no responde al arrancar | La API falla con un error claro | Ping inicial con timeout de 5 s | Detener PostgreSQL y arrancar la API |
| PostgreSQL se cae en ejecución | `/readyz` responde 503 | `readyz` hace ping a la base en cada solicitud | Detener PostgreSQL y consultar `/readyz` |
| Proveedor de productos o ventas caído | La API responde 503 sin resultado parcial | Los clientes envuelven cualquier fallo en `ErrExterno`; el handler lo traduce a 503 | Prueba unitaria con proveedor falso que falla y e2e de 503 |
| Proveedor responde no-2xx | La API responde 503 | El cliente valida el estado antes de decodificar | Servir 502 desde un proveedor falso |
| Período vacío, inválido o invertido | La API responde 422 | Huma exige `desde` y `hasta`; el service valida `desde < hasta` | `GET /api/v1/rentabilidades?desde=2027-01-01...&hasta=2026-12-01...` |
| Venta fuera de `[desde, hasta)` | No se cuenta | El cliente de ventas filtra el extremo superior y corta la paginación al superar el período | Pruebas de paginación y borde superior |
| Venta no confirmada | No se cuenta | El service solo agrega ventas con estado `confirmada` | Prueba unitaria con venta pendiente |
| Producto inexistente o no vendible | La línea se excluye y suma a `omitidos` | Elegibilidad contra el catálogo de Grupo 3 y `permite_venta` | Prueba unitaria con producto ausente y con `permite_venta=false` |
| Costo actual distinto del histórico | El margen se calcula mal | Se usa `detalle.costo_unitario` de la venta, nunca el costo actual del producto | Prueba con costo actual distinto y verificación del costo persistido |
| Desbordamiento de enteros | El cálculo se corrompe | Sumas y multiplicaciones con guardas; `ErrDesbordamiento` | Prueba con `math.MaxInt64` |
| Fallo al persistir la instantánea | La API responde 500 | El service solo devuelve el resultado después de guardar | Store falso que falla |
| Credencial no propagada | El proveedor responde 401/403 y la API 503 | Middleware inyecta cookie `sesion` o Bearer y `X-Request-Id`; los clientes los reenvían | Pruebas de cabeceras y cookie |
| Resultado parcial | El usuario ve totales incompletos | Ante cualquier fallo de proveedor se descarta el cálculo completo | Revisar que el 503 no incluya cuerpo de resultados |
| Contrato externo desactualizado | El cliente tipado deja de compilar o falla | Contratos fijados en `contracts/externos/` y pruebas de clientes | Cambiar un campo y ejecutar `go build ./...` |
| Frontend sin API | La página muestra estado de error con reintento | Hooks de React Query y componentes de error | Detener la API y recargar la página |
| Autenticación no configurada | En `dev` los endpoints son públicos | `AUTH_JWKS_URL` vacío solo en desarrollo | Arrancar con `API_ENV=prod` y sin JWKS debe fallar la configuración |
| Zona horaria inválida | La API no arranca | `time.LoadLocation` valida `TZ` al iniciar | Arrancar con `TZ=No/Existe` y confirmar el error |

## Prueba de protección intencional

Para aceptar una protección, se rompe a propósito y se confirma que la prueba falla:

1. Quitar la guarda de desbordamiento en `sumar` y confirmar que la prueba de
   `ErrDesbordamiento` falla.
2. Permitir productos con `permite_venta=false` y confirmar que cambia el total de
   `omitidos`.
3. Usar el costo actual del producto en vez del costo de la línea y confirmar que
   la prueba de costo histórico falla.
4. Mapear `ErrExterno` a 500 en vez de 503 y confirmar que el e2e de proveedor
   caído falla.
5. Quitar el filtro de ventas no confirmadas y confirmar que cambian los totales.

## Casos no cubiertos todavía

- Impuesto al valor agregado (IVA) y redondeos tributarios.
- Permisos finos por rol y autenticación real con el JWKS del Grupo 6.
- Pruebas de navegador con Playwright.
- Reintentos con backoff hacia los proveedores: por ahora un fallo se informa como 503.
