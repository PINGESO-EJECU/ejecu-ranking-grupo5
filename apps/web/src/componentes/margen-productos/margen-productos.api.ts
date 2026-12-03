import type { operations } from '../../api/schema'
import { clienteRentabilidad, leerRespuesta } from '../../api/cliente.api'

export type ConsultaMargenProductos =
  operations['obtenerMargenesPorProducto']['parameters']['query']

export async function consultarMargenProductos(
  baseUrl: string,
  filtros: ConsultaMargenProductos,
  signal?: AbortSignal,
) {
  const { data, error, response } = await clienteRentabilidad(baseUrl).GET(
    '/api/v1/rentabilidad/productos',
    {
      params: { query: filtros },
      signal,
    },
  )
  return leerRespuesta(data, error, response)
}
