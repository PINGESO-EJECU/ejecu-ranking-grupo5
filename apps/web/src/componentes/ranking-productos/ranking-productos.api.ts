import type { operations } from '../../api/schema'
import { clienteRentabilidad, leerRespuesta } from '../../api/cliente.api'

export type ConsultaRankingProductos =
  operations['obtenerRankingProductos']['parameters']['query']

export async function consultarRankingProductos(
  baseUrl: string,
  filtros: ConsultaRankingProductos,
  signal?: AbortSignal,
) {
  const { data, error, response } = await clienteRentabilidad(baseUrl).GET(
    '/api/v1/rankings/productos',
    {
      params: { query: filtros },
      signal,
    },
  )
  return leerRespuesta(data, error, response)
}
