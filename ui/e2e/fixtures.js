import { test as base } from '@playwright/test'

export { expect } from '@playwright/test'

export const admin = { name: 'Ada', email: 'ada@example.test', password: 'correct horse' }

async function api(request, method, path, data, token) {
  const response = await request[method](path, { data, headers: token ? { Authorization: token } : {} })
  if (!response.ok()) throw new Error(`${method} ${path}: ${response.status()} ${await response.text()}`)
  return response.json()
}

export const test = base.extend({
  // A page where the admin is logged in, and a new vehicle of theirs.
  storageState: 'test-results/.auth/admin.json',
  vehicle: async ({ request }, use) => {
    const { token } = await api(request, 'post', '/api/login', admin)
    const vehicle = {
      nickname: `Car ${Date.now()}`,
      registration: 'AB 123 CD',
      make: 'Fiat',
      model: 'Panda',
      fuelUnit: 0,
      fuelType: 0,
    }
    await use(await api(request, 'post', '/api/vehicles', vehicle, token))
  },
})
