import { expect, type Page, test } from '@playwright/test'

const calculate = async (page: Page, operation: string) => {
  await page.getByRole('combobox', { name: 'Operation' }).click()
  await page.getByRole('option', { name: operation }).click()
  await page.getByRole('button', { name: 'Calculate' }).click()
}

test('calculates with a chosen file', async ({ page }) => {
  const problems: string[] = []
  page.on('pageerror', (error) => problems.push(error.message))
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Matrix calculator' })).toBeVisible()
  await page.locator('input[type=file]').setInputFiles('matrix.csv')
  await expect(page.getByText('matrix.csv')).toBeVisible()
  await calculate(page, 'Invert')
  await expect(page.getByRole('table', { name: 'Result' }).getByRole('row').first()).toHaveText(/1\s*4\s*7/)
  await page.screenshot({ path: 'dist/screenshots/result.png', fullPage: true })
  await calculate(page, 'Sum')
  await expect(page.getByRole('cell')).toHaveText('45')
  expect(problems).toEqual([])
})

test('shows a clear message for a bad file', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/')
  await page.locator('input[type=file]').setInputFiles({ name: 'bad.csv', mimeType: 'text/csv', buffer: Buffer.from('1,2\n3') })
  await page.getByRole('button', { name: 'Calculate' }).click()
  await expect(page.getByRole('alert')).toContainText('does not have the same number of values')
  await page.screenshot({ path: 'dist/screenshots/problem-mobile.png', fullPage: true })
})

test('shows the largest matrix', async ({ page }) => {
  const size = 170
  const content = Array(size).fill(Array(size).fill('9').join(',')).join('\n')
  await page.goto('/')
  await page.locator('input[type=file]').setInputFiles({ name: 'large.csv', mimeType: 'text/csv', buffer: Buffer.from(content) })
  await page.getByRole('button', { name: 'Calculate' }).click()
  await expect(page.getByRole('region', { name: 'Result as text' })).toHaveText(content)
})
