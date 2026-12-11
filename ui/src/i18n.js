import Vue from 'vue';
import VueI18n from 'vue-i18n';

Vue.use(VueI18n);

function loadLocaleMessages () {
    const locales = require.context('./locales', true, /[A-Za-z0-9-_,\s]+\.json$/i)
    const messages = {}
    locales.keys().forEach(key => {
      const matched = key.match(/([A-Za-z0-9-_]+)\./i)
      if (matched && matched.length > 1) {
        const locale = matched[1]
        messages[locale] = locales(key)
      }
    })
    return messages
  }

const messages = loadLocaleMessages()
const browserLocale = navigator.language.split('-')[0] || 'en'

const i18n = new VueI18n({
    locale: browserLocale,
    fallbackLocale: 'en',
    messages,
});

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
    i18n.locale = language && messages[language] ? language : browserLocale
}

export default i18n;