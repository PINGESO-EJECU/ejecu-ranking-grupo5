// @vitest-environment happy-dom

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { PaginaRentabilidad } from '../src/rentabilidad/PaginaRentabilidad'
import { opcionesRankingProductos } from '../src/componentes/ranking-productos/use-ranking-productos'
import { opcionesMargenProductos } from '../src/componentes/margen-productos/use-margen-productos'
import { opcionesRentabilidadTotal } from '../src/componentes/rentabilidad-total/use-rentabilidad-total'

const baseUrl = 'http://localhost'
const inicial = { desde: '2026-11-01', hasta: '2026-11-30' }
const seleccionado = { desde: '2026-11-10', hasta: '2026-11-10' }
let root: Root
let contenedor: HTMLDivElement
let cliente: QueryClient

beforeEach(async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true)
  cliente = new QueryClient({
    defaultOptions: { queries: { staleTime: Infinity, retry: false } },
  })
  cliente.setQueryData(
    opcionesRankingProductos(baseUrl, { ...inicial, limite: 10 }).queryKey,
    [],
  )
  cliente.setQueryData(
    opcionesMargenProductos(baseUrl, { ...inicial, incluir_porcentaje: false }).queryKey,
    [],
  )
  cliente.setQueryData(opcionesRentabilidadTotal(baseUrl, inicial).queryKey, {
    ingresos_totales_clp: 0,
    costos_totales_clp: 0,
    resultado_total_clp: 0,
  })
  contenedor = document.createElement('div')
  document.body.append(contenedor)
  root = createRoot(contenedor)
  await act(async () => {
    root.render(
      <QueryClientProvider client={cliente}>
        <PaginaRentabilidad baseUrl={baseUrl} modoDemo />
      </QueryClientProvider>,
    )
  })
})

afterEach(async () => {
  await act(async () => root.unmount())
  cliente.clear()
  contenedor.remove()
  vi.unstubAllGlobals()
})

function campo(nombre: string) {
  const input = contenedor.querySelector<HTMLInputElement>(`input[name="${nombre}"]`)
  if (!input) throw new Error(`No se encontró el campo ${nombre}.`)
  return input
}

async function enviar() {
  const formulario = contenedor.querySelector('form')
  if (!formulario) throw new Error('No se encontró el formulario.')
  await act(async () => {
    formulario.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }))
  })
}

test('el formulario rechaza fechas invertidas y límites inválidos sin cambiar el período', async () => {
  campo('desde').value = '2026-11-20'
  campo('hasta').value = '2026-11-10'
  await enviar()
  expect(contenedor.querySelector('[role="alert"]')?.textContent).toMatch(
    /igual o posterior/,
  )
  expect(contenedor.querySelector('time')?.dateTime).toBe(inicial.desde)

  campo('desde').value = seleccionado.desde
  campo('limite').value = '101'
  expect(campo('limite').validity.rangeOverflow).toBe(true)
  await enviar()
  expect(contenedor.querySelector('[role="alert"]')?.textContent).toMatch(
    /entero entre 1 y 100/,
  )
  expect(contenedor.querySelector('time')?.dateTime).toBe(inicial.desde)
})

test('el formulario aplica el rango, el límite y la opción de porcentaje a las tres consultas', async () => {
  const id = '11111111-1111-4111-8111-111111111111'
  cliente.setQueryData(
    opcionesRankingProductos(baseUrl, { ...seleccionado, limite: 1 }).queryKey,
    [{ posicion: 1, producto_id: id, nombre: 'Café americano', unidades_vendidas: 84 }],
  )
  cliente.setQueryData(
    opcionesMargenProductos(baseUrl, { ...seleccionado, incluir_porcentaje: true })
      .queryKey,
    [
      {
        producto_id: id,
        nombre: 'Café americano',
        ingresos_clp: 210000,
        costos_clp: 126000,
        margen_clp: 84000,
        margen_porcentaje: 40,
      },
    ],
  )
  cliente.setQueryData(opcionesRentabilidadTotal(baseUrl, seleccionado).queryKey, {
    ingresos_totales_clp: 210000,
    costos_totales_clp: 126000,
    resultado_total_clp: 84000,
  })

  campo('desde').value = seleccionado.desde
  campo('hasta').value = seleccionado.hasta
  campo('limite').value = '1'
  campo('incluir_porcentaje').checked = true
  await enviar()

  expect(contenedor.querySelector('[role="alert"]')).toBeNull()
  expect(
    [...contenedor.querySelectorAll('time')].map((fecha) => fecha.textContent),
  ).toEqual(['10-11-2026', '10-11-2026'])
  expect(contenedor.textContent).toContain('84')
  expect(contenedor.textContent).toContain('% de margen')
  expect(contenedor.textContent).toContain('$126.000')
})
