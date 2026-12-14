import { createI18n } from 'vue-i18n'

function loadLocaleMessages() {
  const locales = import.meta.glob('./locales/*.json', { eager: true, import: 'default' })
  const messages = {}
  for (const [path, content] of Object.entries(locales)) {
    const matched = path.match(/([A-Za-z0-9-_]+)\.json$/i)
    if (matched) {
      messages[matched[1]] = content
    }
  }
  return messages
}

export const messages = loadLocaleMessages()
const browserLocale = navigator.language.split('-')[0] || 'en'

const i18n = createI18n({
  legacy: false,
  globalInjection: true,
  locale: browserLocale,
  fallbackLocale: 'en',
  messages,
  // Missing keys fall back to English, as with vue-i18n 8; don't flood the console.
  missingWarn: false,
  fallbackWarn: false,
})

function nativeName(code) {
  try {
    const name = new Intl.DisplayNames([code], { type: 'language' }).of(code)
    return name.charAt(0).toLocaleUpperCase(code) + name.slice(1)
  } catch (e) {
    return code
  }
}

// Languages that have a translation file, for the settings page.
export const availableLanguages = Object.keys(messages)
  .sort()
  .map((code) => ({ code, name: nativeName(code) }))

// Switch to the user's language, or back to the browser's when it is empty.
export function applyUserLanguage(language) {
  const locale = language && messages[language] ? language : browserLocale
  i18n.global.locale.value = locale
  document.documentElement.lang = locale
}

export default i18n
