import { queryOptions, useQuery } from '@tanstack/react-query'
import {
  consultarRankingProductos,
  type ConsultaRankingProductos,
} from './ranking-productos.api'

export function opcionesRankingProductos(
  baseUrl: string,
  filtros: ConsultaRankingProductos,
) {
  return queryOptions({
    queryKey: ['ranking-productos', baseUrl, filtros],
    queryFn: ({ signal }) => consultarRankingProductos(baseUrl, filtros, signal),
  })
}

export function useRankingProductos(baseUrl: string, filtros: ConsultaRankingProductos) {
  return useQuery(opcionesRankingProductos(baseUrl, filtros))
}
