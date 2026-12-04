import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { http, HttpResponse } from 'msw'
import { setupServer } from 'msw/node'
import { renderToStaticMarkup } from 'react-dom/server'
import { afterAll, afterEach, beforeAll, expect, test } from 'vitest'
import { MargenProductos } from '../src/componentes/margen-productos/MargenProductos'
import { opcionesMargenProductos } from '../src/componentes/margen-productos/use-margen-productos'
import { RankingProductos } from '../src/componentes/ranking-productos/RankingProductos'
import { opcionesRankingProductos } from '../src/componentes/ranking-productos/use-ranking-productos'
import { RentabilidadTotal } from '../src/componentes/rentabilidad-total/RentabilidadTotal'
import { opcionesRentabilidadTotal } from '../src/componentes/rentabilidad-total/use-rentabilidad-total'
import { handlersRentabilidad } from '../src/mocks/rentabilidad'
import { fechaCL } from '../src/rentabilidad/formato'
import { PaginaRentabilidad } from '../src/rentabilidad/PaginaRentabilidad'
import { periodoInicial, validarPeriodo } from '../src/rentabilidad/periodo'

const baseUrl = 'http://localhost'
const periodo = { desde: '2026-11-10', hasta: '2026-11-10' }
const sinVentas = { desde: '2026-11-11', hasta: '2026-11-11' }
const servidor = setupServer(...handlersRentabilidad(baseUrl))
const crearCliente = () =>
  new QueryClient({ defaultOptions: { queries: { retry: false, retryOnMount: false } } })

beforeAll(() => servidor.listen({ onUnhandledRequest: 'error' }))
afterEach(() => servidor.resetHandlers())
afterAll(() => servidor.close())

test('el ranking aplica el límite y distingue un período vacío', async () => {
  const cliente = crearCliente()
  const filtros = { ...periodo, limite: 1 }
  await cliente.fetchQuery(opcionesRankingProductos(baseUrl, filtros))
  const html = renderToStaticMarkup(
    <QueryClientProvider client={cliente}>
      <RankingProductos baseUrl={baseUrl} filtros={filtros} />
    </QueryClientProvider>,
  )
  expect(html).toContain('Café americano')
  expect(html).toContain('84')
  expect(html).not.toContain('Té verde')
  await cliente.fetchQuery(opcionesRankingProductos(baseUrl, sinVentas))
  expect(
    renderToStaticMarkup(
      <QueryClientProvider client={cliente}>
        <RankingProductos baseUrl={baseUrl} filtros={sinVentas} />
      </QueryClientProvider>,
    ),
  ).toContain('No hay ventas')
})

test('el margen muestra pesos chilenos, costo faltante y porcentaje solo cuando se solicita', async () => {
  const cliente = crearCliente()
  const sinPorcentaje = await cliente.fetchQuery(
    opcionesMargenProductos(baseUrl, periodo),
  )
  expect(sinPorcentaje[0]).not.toHaveProperty('margen_porcentaje')
  const filtros = { ...periodo, incluir_porcentaje: true }
  const filas = await cliente.fetchQuery(opcionesMargenProductos(baseUrl, filtros))
  expect(filas[1].margen_porcentaje).toBeNull()
  const html = renderToStaticMarkup(
    <QueryClientProvider client={cliente}>
      <MargenProductos baseUrl={baseUrl} filtros={filtros} />
    </QueryClientProvider>,
  )
  expect(html).toContain('$210.000')
  expect(html).toContain('40')
  expect(html).toContain('% de margen')
  expect(html).toContain('Sin costo disponible')
  expect(html).toContain('No calculable')
  const vistaSinPorcentaje = renderToStaticMarkup(
    <QueryClientProvider client={cliente}>
      <MargenProductos baseUrl={baseUrl} filtros={periodo} />
    </QueryClientProvider>,
  )
  expect(vistaSinPorcentaje).not.toContain('% de margen')
})

test('la rentabilidad total distingue un resultado incompleto de un período sin ventas', async () => {
  const cliente = crearCliente()
  await cliente.fetchQuery(opcionesRentabilidadTotal(baseUrl, periodo))
  const html = renderToStaticMarkup(
    <QueryClientProvider client={cliente}>
      <RentabilidadTotal baseUrl={baseUrl} filtros={periodo} />
    </QueryClientProvider>,
  )
  expect(html).toContain('$340.000')
  expect(html).toContain('El resultado del período está incompleto')
  const vacio = await cliente.fetchQuery(opcionesRentabilidadTotal(baseUrl, sinVentas))
  expect(vacio.resultado_total_clp).toBe(0)
})

test('un 503 de rentabilidad muestra un error y permite reintentar', async () => {
  servidor.use(
    http.get(`${baseUrl}/api/v1/rentabilidad/total`, () =>
      HttpResponse.json({ detail: 'Ventas no está disponible.' }, { status: 503 }),
    ),
  )
  const cliente = crearCliente()
  await expect(
    cliente.fetchQuery(opcionesRentabilidadTotal(baseUrl, periodo)),
  ).rejects.toThrow('Ventas no está disponible.')
  const html = renderToStaticMarkup(
    <QueryClientProvider client={cliente}>
      <RentabilidadTotal baseUrl={baseUrl} filtros={periodo} />
    </QueryClientProvider>,
  )
  expect(html).toContain('role="alert"')
  expect(html).toContain('Reintentar')
  expect(html).not.toContain('$0')
})

test.each([
  [503, {}, 'Los datos todavía no están disponibles.'],
  [500, {}, 'No se pudo consultar la API (HTTP 500).'],
  [403, { title: 'Acceso denegado' }, 'Acceso denegado'],
])(
  'la consulta informa el error HTTP %i aunque falte el detalle',
  async (status, cuerpo, mensaje) => {
    servidor.use(
      http.get(`${baseUrl}/api/v1/rentabilidad/total`, () =>
        HttpResponse.json(cuerpo, { status }),
      ),
    )
    await expect(
      crearCliente().fetchQuery(opcionesRentabilidadTotal(baseUrl, periodo)),
    ).rejects.toThrow(mensaje)
  },
)

test('las fechas se presentan en formato chileno y el contrato rechaza un rango invertido', async () => {
  expect(fechaCL(periodo.desde)).toBe('10-11-2026')
  expect(periodoInicial(false, new Date('2026-12-01T01:00:00Z'))).toEqual({
    desde: '2026-11-01',
    hasta: '2026-11-30',
  })
  expect(validarPeriodo(periodo)).toBeUndefined()
  const invertido = { desde: '2026-11-11', hasta: '2026-11-10' }
  expect(validarPeriodo(invertido)).toMatch(/posterior/)
  await expect(
    crearCliente().fetchQuery(opcionesRankingProductos(baseUrl, invertido)),
  ).rejects.toThrow(/posterior/)
  await expect(
    crearCliente().fetchQuery(
      opcionesRankingProductos(baseUrl, { ...periodo, limite: 0 }),
    ),
  ).rejects.toThrow(/límite/)
  await expect(
    crearCliente().fetchQuery(
      opcionesRentabilidadTotal(baseUrl, { ...periodo, desde: '2026-02-30' }),
    ),
  ).rejects.toThrow(/formato/)
})

test('la página reúne las tres consultas con el período de muestra', () => {
  const html = renderToStaticMarkup(
    <QueryClientProvider client={crearCliente()}>
      <PaginaRentabilidad baseUrl={baseUrl} modoDemo />
    </QueryClientProvider>,
  )
  expect(html).toContain('Ranking por unidades vendidas')
  expect(html).toContain('Margen por producto')
  expect(html).toContain('Rentabilidad total')
  expect(html).toContain('01-11-2026')
  expect(html).toContain('30-11-2026')
  expect(html).toContain('Consultando datos')
})
