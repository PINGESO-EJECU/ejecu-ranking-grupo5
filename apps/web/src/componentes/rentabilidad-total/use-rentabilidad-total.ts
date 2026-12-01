import { queryOptions, useQuery } from '@tanstack/react-query'
import {
  consultarRentabilidadTotal,
  type ConsultaRentabilidadTotal,
} from './rentabilidad-total.api'

export function opcionesRentabilidadTotal(
  baseUrl: string,
  filtros: ConsultaRentabilidadTotal,
) {
  return queryOptions({
    queryKey: ['rentabilidad-total', baseUrl, filtros],
    queryFn: ({ signal }) => consultarRentabilidadTotal(baseUrl, filtros, signal),
  })
}

export function useRentabilidadTotal(
  baseUrl: string,
  filtros: ConsultaRentabilidadTotal,
) {
  return useQuery(opcionesRentabilidadTotal(baseUrl, filtros))
}
