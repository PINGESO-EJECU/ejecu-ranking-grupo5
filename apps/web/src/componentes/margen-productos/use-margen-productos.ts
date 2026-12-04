import { queryOptions, useQuery } from '@tanstack/react-query'
import {
  consultarMargenProductos,
  type ConsultaMargenProductos,
} from './margen-productos.api'

export function opcionesMargenProductos(
  baseUrl: string,
  filtros: ConsultaMargenProductos,
) {
  return queryOptions({
    queryKey: ['margen-productos', baseUrl, filtros],
    queryFn: ({ signal }) => consultarMargenProductos(baseUrl, filtros, signal),
  })
}

export function useMargenProductos(baseUrl: string, filtros: ConsultaMargenProductos) {
  return useQuery(opcionesMargenProductos(baseUrl, filtros))
}
