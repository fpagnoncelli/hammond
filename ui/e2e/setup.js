import { admin, expect, test } from './fixtures.js'

test.use({ storageState: undefined })

// The first run of Hammond; the other tests start from this login.
test('first setup and login with password', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Fresh Install' }).click()
  await page.getByLabel('Your Name').fill(admin.name)
  await page.getByLabel('Your Email').fill(admin.email)
  await page.getByLabel('Your Password').fill(admin.password)
  await page.getByPlaceholder('Currency').fill('euro')
  await page.getByText('(EUR)').click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('You have been registered successfully')).toBeVisible()

  await page.goto('/login')
  await page.getByLabel('Email').fill(admin.email)
  await page.getByLabel('Password').fill(admin.password)
  await page.getByRole('button', { name: 'log in', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Your Vehicles' })).toBeVisible()
  await page.context().storageState({ path: 'test-results/.auth/admin.json' })
})
