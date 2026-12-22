import { defineConfig, devices } from '@playwright/test'

const baseURL = 'http://localhost:3100'

export default defineConfig({
  testDir: 'e2e',
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : 'list',
  use: { baseURL, locale: 'en-US', actionTimeout: 10000, trace: 'retain-on-failure' },
  // Hammond with an empty database, and an identity provider for the SSO login.
  webServer: { command: 'node e2e/server.js', url: `${baseURL}/api/health/live`, timeout: 300000 },
  projects: [
    { name: 'setup', testMatch: 'setup.js' },
    { name: 'chromium', use: { ...devices['Desktop Chrome'] }, dependencies: ['setup'] },
  ],
})
