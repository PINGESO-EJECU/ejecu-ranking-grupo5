import { http, HttpResponse } from 'msw'
import type { components } from '../api/schema'
import { validarPeriodo } from '../rentabilidad/periodo'

const fechaSimulada = '2026-11-10'

const ranking: components['schemas']['RankingProducto'][] = [
  {
    posicion: 1,
    producto_id: '11111111-1111-4111-8111-111111111111',
    nombre: 'Café americano',
    unidades_vendidas: 84,
  },
  {
    posicion: 2,
    producto_id: '22222222-2222-4222-8222-222222222222',
    nombre: 'Té verde',
    unidades_vendidas: 52,
  },
]
const margenes: components['schemas']['MargenProducto'][] = [
  {
    producto_id: ranking[0].producto_id,
    nombre: ranking[0].nombre,
    ingresos_clp: 210000,
    costos_clp: 126000,
    margen_clp: 84000,
  },
  {
    producto_id: ranking[1].producto_id,
    nombre: ranking[1].nombre,
    ingresos_clp: 130000,
    costos_clp: null,
    margen_clp: null,
  },
]
const totalConDatos: components['schemas']['RentabilidadTotal'] = {
  ingresos_totales_clp: 340000,
  costos_totales_clp: null,
  resultado_total_clp: null,
}
const totalVacio: components['schemas']['RentabilidadTotal'] = {
  ingresos_totales_clp: 0,
  costos_totales_clp: 0,
  resultado_total_clp: 0,
}

function problema(status: number, detail: string) {
  return HttpResponse.json(
    {
      type: 'about:blank',
      status,
      title: status === 400 ? 'Solicitud inválida' : 'Parámetros inválidos',
      detail,
    },
    { status, headers: { 'Content-Type': 'application/problem+json' } },
  )
}

function fechaValida(fecha: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(fecha)) return false
  const date = new Date(`${fecha}T00:00:00Z`)
  return !Number.isNaN(date.getTime()) && date.toISOString().slice(0, 10) === fecha
}

function leerFiltros(request: Request) {
  const query = new URL(request.url).searchParams
  const desde = query.get('desde') ?? ''
  const hasta = query.get('hasta') ?? ''
  if (!fechaValida(desde) || !fechaValida(hasta)) {
    return {
      error: problema(
        422,
        'Desde y hasta son fechas obligatorias en formato AAAA-MM-DD.',
      ),
    }
  }
  const error = validarPeriodo({ desde, hasta })
  if (error) return { error: problema(400, error) }
  return { query, incluye: desde <= fechaSimulada && fechaSimulada <= hasta }
}

export function handlersRentabilidad(baseUrl: string) {
  return [
    http.get(`${baseUrl}/api/v1/rankings/productos`, ({ request }) => {
      const filtros = leerFiltros(request)
      if (filtros.error) return filtros.error
      const limite = filtros.query.get('limite') ?? '10'
      if (!/^\d+$/.test(limite) || Number(limite) < 1 || Number(limite) > 100) {
        return problema(422, 'El límite debe ser un entero entre 1 y 100.')
      }
      return HttpResponse.json(filtros.incluye ? ranking.slice(0, Number(limite)) : [])
    }),
    http.get(`${baseUrl}/api/v1/rentabilidad/productos`, ({ request }) => {
      const filtros = leerFiltros(request)
      if (filtros.error) return filtros.error
      const incluir = filtros.query.get('incluir_porcentaje') ?? 'false'
      if (incluir !== 'true' && incluir !== 'false') {
        return problema(422, 'El indicador de porcentaje debe ser verdadero o falso.')
      }
      const filas =
        incluir === 'true'
          ? margenes.map((fila) => ({
              ...fila,
              margen_porcentaje:
                fila.margen_clp === null || fila.ingresos_clp === 0
                  ? null
                  : Math.round((fila.margen_clp / fila.ingresos_clp) * 10000) / 100,
            }))
          : margenes
      return HttpResponse.json(filtros.incluye ? filas : [])
    }),
    http.get(`${baseUrl}/api/v1/rentabilidad/total`, ({ request }) => {
      const filtros = leerFiltros(request)
      if (filtros.error) return filtros.error
      return HttpResponse.json(filtros.incluye ? totalConDatos : totalVacio)
    }),
  ]
}
