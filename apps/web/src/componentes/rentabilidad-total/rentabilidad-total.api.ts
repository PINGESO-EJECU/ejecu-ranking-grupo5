import type { operations } from '../../api/schema'
import { clienteRentabilidad, leerRespuesta } from '../../api/cliente.api'

export type ConsultaRentabilidadTotal =
  operations['obtenerRentabilidadTotal']['parameters']['query']

export async function consultarRentabilidadTotal(
  baseUrl: string,
  filtros: ConsultaRentabilidadTotal,
  signal?: AbortSignal,
) {
  const { data, error, response } = await clienteRentabilidad(baseUrl).GET(
    '/api/v1/rentabilidad/total',
    {
      params: { query: filtros },
      signal,
    },
  )
  return leerRespuesta(data, error, response)
}
