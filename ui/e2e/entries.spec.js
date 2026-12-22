import { expect, save, test } from './fixtures.js'

test('adds a fillup, with the total worked out', async ({ page, vehicle }) => {
  await page.goto(`/vehicles/${vehicle.id}`)
  await page.getByRole('button', { name: 'Add Fillup' }).click()
  await page.getByRole('spinbutton', { name: 'Quantity' }).fill('40')
  await page.getByLabel('Price per L').fill('1.75')
  await expect(page.getByLabel('Total Amount Paid')).toHaveValue('70')
  await page.getByLabel('Odometer').fill('12000')
  await save(page)

  await expect(page).toHaveURL(`/vehicles/${vehicle.id}`)
  const row = page.getByRole('row').filter({ hasText: '12000 km' })
  await expect(row).toContainText('40 L')
  await expect(row).toContainText('€70.00')
})

test('keeps the first click in a new fillup', async ({ page, vehicle }) => {
  await page.goto(`/vehicles/${vehicle.id}`)
  await page.getByRole('button', { name: 'Add Fillup' }).click()
  await expect(page.getByRole('spinbutton', { name: 'Quantity' })).toBeFocused()
  await page.getByText('Fill more details').click()
  await expect(page.getByLabel('Comments')).toBeVisible()

  // The quantity is still required.
  await save(page)
  await expect(page.getByRole('spinbutton', { name: 'Quantity' })).toBeFocused()
  await expect(page).toHaveURL(/fillup/)
})

test('adds an expense that completes a reminder', async ({ page, vehicle }) => {
  await page.goto(`/vehicles/${vehicle.id}`)
  await page.getByRole('button', { name: 'Add reminder' }).click()
  await page.getByLabel('Title').fill('Service')
  await page.getByLabel('Due at').fill('15000')
  await page.getByLabel('Repeat every (km)').fill('15000')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('15000 km every 15000 km')).toBeVisible()

  // On a slow connection the reminders arrive after the category is chosen.
  await page.context().route('**/reminders', async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 1000))
    await route.continue()
  })
  await page.getByRole('button', { name: 'Add Expense' }).click()
  await page.getByLabel('Category').selectOption('Service')
  await expect(page.getByLabel('Expense Type')).toHaveValue('Service')
  await expect(page.getByLabel('Completes the reminder').locator('option:checked')).toHaveText('Service')
  await page.getByLabel('Total Amount Paid').fill('180')
  await page.getByLabel('Odometer').fill('14500')
  await save(page)

  await expect(page).toHaveURL(`/vehicles/${vehicle.id}`)
  // In the expenses and in the maintenance history.
  await expect(page.getByRole('row').filter({ hasText: '14500 km' }).filter({ hasText: '€180.00' })).toHaveCount(2)
  await expect(page.getByText('29500 km every 15000 km')).toBeVisible()
})

test('marks a reminder as done', async ({ page, vehicle }) => {
  await page.goto(`/vehicles/${vehicle.id}`)
  await page.getByRole('button', { name: 'Add reminder' }).click()
  await page.getByLabel('Title').fill('Insurance')
  await page.getByLabel('Due date').fill('2020-03-01')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Overdue')).toBeVisible()

  await page.getByRole('button', { name: 'Done' }).click()
  await page.getByLabel('Total Amount Paid').fill('470')
  await page.getByRole('button', { name: 'Go Ahead' }).click()
  await expect(page.getByText('No reminders')).toBeVisible()
  await expect(page.getByRole('row', { name: /\d{4} Insurance €470\.00/ })).toBeVisible()
})
