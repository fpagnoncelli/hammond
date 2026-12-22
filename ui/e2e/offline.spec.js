import { expect, test } from './fixtures.js'

test('keeps a fillup made offline and sends it later', async ({ context, page, vehicle }) => {
  await page.goto('/')
  await page.evaluate(() => navigator.serviceWorker.ready)
  // The pages seen while online are the ones available offline.
  await page.goto(`/vehicles/${vehicle.id}`)
  await expect(page.getByText(vehicle.nickname)).toBeVisible()

  await context.setOffline(true)
  await page.reload()
  await expect(page.getByText('You are offline.')).toBeVisible()
  await page.getByRole('button', { name: 'Add Fillup' }).click()
  await page.getByRole('spinbutton', { name: 'Quantity' }).fill('30')
  await page.getByLabel('Price per L').fill('1.8')
  await page.getByLabel('Odometer').fill('20000')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('1 entry is waiting to be sent.')).toBeVisible()

  await context.setOffline(false)
  await expect(page.getByText('1 offline entry sent')).toBeVisible()
  await page.reload()
  await expect(page.getByRole('row').filter({ hasText: '20000 km' })).toContainText('€54.00')
})
