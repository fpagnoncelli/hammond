import { randomUUID } from 'node:crypto'
import { expect, test as base } from '@playwright/test'

export { expect }

export const admin = { name: 'Ada', email: 'ada@example.test', password: 'correct horse' }

export async function api(request, method, path, data, token) {
  const response = await request[method](path, { data, headers: token ? { Authorization: token } : {} })
  if (!response.ok()) throw new Error(`${method} ${path}: ${response.status()} ${await response.text()}`)
  return response.json()
}

export const test = base.extend({
  // A page where the admin is logged in, their token and a new vehicle of theirs.
  storageState: 'test-results/.auth/admin.json',
  token: async ({ request }, use) => {
    const { token } = await api(request, 'post', '/api/login', admin)
    await use(token)
  },
  vehicle: async ({ request, token }, use) => {
    const vehicle = {
      nickname: `Car ${randomUUID()}`,
      registration: 'AB 123 CD',
      make: 'Fiat',
      model: 'Panda',
      fuelUnit: 0,
      fuelType: 0,
    }
    await use(await api(request, 'post', '/api/vehicles', vehicle, token))
  },
})

// Forms can be saved once the users of the vehicle are loaded.
export async function save(page) {
  await expect(page.getByLabel('Expense by').locator('option:checked')).toHaveText(admin.name)
  await page.getByRole('button', { name: 'Save' }).click()
}
