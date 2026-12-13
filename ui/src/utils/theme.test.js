import { beforeEach, describe, expect, it, vi } from 'vitest'

// Loads the module as a new page would, with the given system preference.
async function load({ systemDark = false, saved } = {}) {
  vi.resetModules()
  window.localStorage.clear()
  if (saved) window.localStorage.setItem('theme', saved)
  let onChange
  window.matchMedia = vi.fn(() => ({ matches: systemDark, addEventListener: (_, fn) => (onChange = fn) }))
  const module = await import('./theme')
  module.initTheme()
  return { ...module, changeSystem: (matches) => onChange({ matches }) }
}

const shown = () => document.documentElement.dataset.theme

describe('theme', () => {
  beforeEach(() => delete document.documentElement.dataset.theme)

  it('follows the system until something is chosen', async () => {
    const { theme, isDark, setTheme, changeSystem } = await load({ systemDark: true })
    expect(theme.value).toBe('auto')
    expect(shown()).toBe('dark')
    changeSystem(false)
    expect(shown()).toBe('light')
    expect(isDark.value).toBe(false)

    setTheme('dark')
    changeSystem(true)
    changeSystem(false)
    expect(shown()).toBe('dark')
    expect(window.localStorage.getItem('theme')).toBe('dark')
  })

  it('remembers the choice and ignores invalid ones', async () => {
    await load({ systemDark: true, saved: 'light' })
    expect(shown()).toBe('light')
    const { theme } = await load({ saved: 'purple' })
    expect(theme.value).toBe('auto')
  })

  it('follows the choice made in another tab', async () => {
    await load()
    window.localStorage.setItem('theme', 'dark')
    window.dispatchEvent(new StorageEvent('storage', { key: 'theme' }))
    expect(shown()).toBe('dark')
  })
})
