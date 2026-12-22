import { admin, expect, test } from './fixtures.js'

test.use({ storageState: { cookies: [], origins: [] } })

test('refuses a wrong password', async ({ page }) => {
  await page.goto('/login')
  await page.getByLabel('Email').fill(admin.email)
  await page.getByLabel('Password').fill('wrong password')
  await page.getByRole('button', { name: 'log in', exact: true }).click()
  await expect(page.getByText('Wrong email or password.')).toBeVisible()
})

test('logs in with single sign-on, then out', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Log in with Test SSO' }).click()
  await expect(page.getByRole('heading', { name: 'Your Vehicles' })).toBeVisible()
  await page.getByRole('link', { name: 'Log out' }).click()
  await expect(page.getByRole('button', { name: 'Log in with Test SSO' })).toBeVisible()
})
