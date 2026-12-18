import { expect, test } from '@playwright/test'
test('la aplicación monta el contenido en un navegador real', async ({ page }) => {
  await page.goto('/')
  await expect(
    page.getByRole('heading', { name: 'Ranking y rentabilidad' }),
  ).toBeVisible()
  await expect(page.getByRole('button', { name: 'Aplicar filtros' })).toBeVisible()
})
