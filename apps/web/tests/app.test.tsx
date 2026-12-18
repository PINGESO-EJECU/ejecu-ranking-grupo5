import { expect, test } from 'vitest'
import { renderToStaticMarkup } from 'react-dom/server'
import { App } from '../src/app'
test('presenta el módulo de ranking y rentabilidad', () => {
  const html = renderToStaticMarkup(<App />)
  expect(html).toContain('Ranking y rentabilidad')
  expect(html).toContain('Aplicar filtros')
})
