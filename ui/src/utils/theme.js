// Light and dark theme. The choice is kept in the browser, because it is about
// the device more than the user, and it must be known before logging in.
// index.html applies it too, before the app loads, so the page doesn't flash.
import { computed, ref } from 'vue'

const storageKey = 'theme'
export const themes = ['auto', 'light', 'dark']

const systemDark = window.matchMedia?.('(prefers-color-scheme: dark)')
const systemIsDark = ref(!!systemDark?.matches)

function savedTheme() {
  try {
    const saved = window.localStorage.getItem(storageKey)
    return themes.includes(saved) ? saved : 'auto'
  } catch (e) {
    return 'auto'
  }
}

export const theme = ref(savedTheme())
export const isDark = computed(() => theme.value === 'dark' || (theme.value === 'auto' && systemIsDark.value))

function applyTheme() {
  document.documentElement.dataset.theme = isDark.value ? 'dark' : 'light'
}

export function setTheme(value) {
  theme.value = themes.includes(value) ? value : 'auto'
  applyTheme()
  try {
    window.localStorage.setItem(storageKey, theme.value)
  } catch (e) {
    // Storage is blocked: the choice lasts until the page is reloaded.
  }
}

export function initTheme() {
  applyTheme()
  systemDark?.addEventListener('change', (event) => {
    systemIsDark.value = event.matches
    applyTheme()
  })
  // Chosen in another tab.
  window.addEventListener('storage', (event) => {
    if (event.key === storageKey || event.key === null) {
      theme.value = savedTheme()
      applyTheme()
    }
  })
}
