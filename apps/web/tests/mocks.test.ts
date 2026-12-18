import { setupServer } from 'msw/node'
import { afterAll, afterEach, beforeAll, describe, expect, it } from 'vitest'

import { handlers } from '../src/mocks/handlers'

const servidor = setupServer(...handlers)

beforeAll(() => servidor.listen({ onUnhandledRequest: 'error' }))
afterEach(() => servidor.resetHandlers())
afterAll(() => servidor.close())

describe('handlers MSW', () => {
  it('lista el ranking del período de demostración', async () => {
    const respuesta = await fetch(
      'http://localhost/api/v1/rankings/productos?desde=2026-11-10&hasta=2026-11-10',
    )
    expect(respuesta.status).toBe(200)

    const cuerpo = (await respuesta.json()) as { nombre: string }[]
    expect(cuerpo.length).toBeGreaterThanOrEqual(1)
    expect(cuerpo[0].nombre).toBe('Café americano')
  })

  it('rechaza un rango invertido con un problema HTTP', async () => {
    const respuesta = await fetch(
      'http://localhost/api/v1/rentabilidad/total?desde=2026-11-11&hasta=2026-11-10',
    )
    expect(respuesta.status).toBe(400)
    expect(respuesta.headers.get('Content-Type')).toContain('application/problem+json')
  })
})
