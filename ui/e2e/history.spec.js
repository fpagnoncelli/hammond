import { api, expect, test } from './fixtures.js'

test('loads the whole history only where it is needed', async ({ page, request, token, vehicle }) => {
  const { id } = await api(request, 'get', '/api/me', undefined, token)
  // One a month: the first 5 are not among the newest ones that come with the list.
  for (let month = 0; month < 25; month++) {
    const entry = { vehicleId: vehicle.id, userId: id, date: new Date(Date.UTC(2020, month, 15)) }
    const fillup = { fuelUnit: 0, fuelQuantity: 40, totalAmount: 60, odoReading: 1000 + month * 500, isTankFull: true }
    const fillingStation = month ? 'City Gas' : 'First Station'
    await api(request, 'post', `/api/vehicles/${vehicle.id}/fillups`, { ...entry, ...fillup, fillingStation }, token)
  }

  await page.goto('/')
  await expect(page.locator('.card').filter({ hasText: vehicle.nickname })).toContainText('13000 km')

  await page.goto(`/vehicles/${vehicle.id}`)
  await expect(page.getByText('€1,500.00 (25)')).toBeVisible()
  await expect(page.getByRole('row', { name: /^2020 .*€720\.00/ })).toBeVisible()

  await page.getByRole('button', { name: 'Add Fillup' }).click()
  await page.getByRole('spinbutton', { name: 'Quantity' }).fill('40')
  await page.getByRole('switch', { name: 'Fill more details' }).click()
  await page.getByLabel('Filling Station').click()
  await expect(page.getByText('First Station')).toBeVisible()
})
