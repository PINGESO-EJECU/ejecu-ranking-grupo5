import createClient from 'openapi-fetch'
import type { paths } from './schema'

export function clienteRentabilidad(baseUrl: string) {
  return createClient<paths>({ baseUrl, credentials: 'include' })
}

export function leerRespuesta<T>(
  datos: T | undefined,
  error: unknown,
  respuesta: Response,
): T {
  if (respuesta.ok && datos !== undefined) return datos
  if (error && typeof error === 'object') {
    if ('detail' in error && typeof error.detail === 'string')
      throw new Error(error.detail)
    if ('title' in error && typeof error.title === 'string') throw new Error(error.title)
  }
  if (respuesta.status === 503) throw new Error('Los datos todavía no están disponibles.')
  throw new Error(`No se pudo consultar la API (HTTP ${respuesta.status}).`)
}
