# Modos de falla

## Base técnica

Las pruebas deben fallar cuando no exista PostgreSQL real; no usan una base simulada.

| Falla                                              | Protección                                             | Verificación prevista                                        |
| -------------------------------------------------- | ------------------------------------------------------ | ------------------------------------------------------------ |
| Configuración incompleta o puerto distinto de 8080 | Validación al arrancar                                 | Proceso real termina con error                               |
| PostgreSQL inaccesible                             | `/readyz` hace ping con timeout; `/healthz` sigue vivo | E2E con conexión inválida y concurrente                      |
| Filtración del error SQL o credenciales            | Error público genérico RFC 9457                        | E2E compara cuerpo sin detalles internos                     |
| Contrato publicado en producción                   | Registro de docs condicionado por API_ENV              | E2E exige 404 en prod                                        |
| Contrato o tipos desactualizados                   | Regeneración y estado Git, incluidos archivos nuevos   | Script CI falla ante diferencia                              |
| Primer PR sin contrato anterior                    | Inspección del árbol de la base existente              | Se informa primera línea base; errores Git siguen bloqueando |
| Regresión incompatible                             | oasdiff contra SHA base del PR o SHA anterior del push | Prueba con eliminación de operación                          |
| Sonar sin configurar o sin cobertura               | Preflight explícito y Quality Gate bloqueante          | Job falla; no se omite el análisis                           |
| API expuesta sin migrar                            | Compose espera salida exitosa de migrate               | Compose completo y migración PostgreSQL real aprobados       |
| Proxy web sin backend                              | Timeout y respuesta 502 genérica                       | Prueba del servidor SPA                                      |

Pendiente del equipo: concurrencia sobre datos, matriz por rol,
idempotencia, validaciones y pruebas de mutación de esas protecciones. El e2e técnico no
acredita esos requisitos funcionales.

## Consultas de ranking y rentabilidad

| Escenario                 | Comportamiento esperado                                                                                                                                                                     | Cómo comprobarlo                                                                                                                                                   |
| ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Venta anulada contada     | Excluirla de unidades e importes una vez acordado con G9 qué estados y cambios representan una anulación.                                                                                   | Incluir una venta vigente y otra anulada. Comparar ranking, margen y total con el cálculo de la venta vigente. Repetir después de recibir una anulación posterior. |
| Venta importada dos veces | Guardar la venta y sus líneas de forma idempotente. La clave de cada línea debe basarse en lo que garantice el contrato de G9.                                                              | Repetir una página de ventas y lanzar dos sincronizaciones concurrentes. Verificar que no aumenten las unidades ni los importes.                                   |
| Costo desconocido         | Conservar los ingresos. Mostrar costo, margen y porcentaje como no disponibles donde correspondan. Si falta un costo necesario para el total, el resultado es incompleto.                   | Combinar una línea con costo conocido y otra sin costo. Comprobar que el cero se distinga de un valor nulo.                                                        |
| G9 caído o lento          | Aplicar un tiempo de espera. Si no hay datos utilizables, responder 503. Sigue pendiente acordar si se permite servir la última copia disponible y cómo informar su antigüedad.             | Simular un timeout con y sin datos persistidos. La interfaz debe distinguir el error de un período sin ventas y permitir reintentar.                               |
| Rango de fechas invertido | La interfaz avisa antes de consultar. Una llamada directa con fechas válidas invertidas devuelve 400 con detalle RFC 9457. Las fechas ausentes o mal formadas se rechazan en la validación. | Consultar con `hasta < desde` y con `hasta = desde`. El mismo día es un rango inclusivo válido.                                                                    |

Los escenarios de sincronización quedan como criterios de verificación para cuando exista
persistencia real. Los mocks permiten revisar el rango, los costos nulos y la respuesta
del frontend ante un error, sin depender de los servicios externos.

## Límites de archivos y arranque

- Una ruta HTTP no debe consultar archivos fuera del bundle ni seguir enlaces simbólicos.
  El servidor carga un catálogo inmutable al iniciar, rechaza enlaces y sirve solo ese catálogo.
  Se prueba un enlace a un archivo externo, traversal codificado y acceso legítimo a assets.
- Configuración inválida, puerto ocupado y healthcheck no saludable deben fallar con salida
  no cero. Los e2e ejecutan los binarios reales y comprueban errores y cierres.
- El generador OpenAPI debe producir el contrato esperado; se ejecuta instrumentado y su
  salida se compara con el contrato versionado, sin excluirlo del alcance de cobertura.
