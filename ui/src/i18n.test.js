import { describe, expect, it, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import i18n, { applyUserLanguage, availableLanguages, messages } from './i18n'

function keys(obj, prefix = '') {
  return Object.entries(obj).flatMap(([k, v]) =>
    v !== null && typeof v === 'object' ? keys(v, `${prefix}${k}.`) : [`${prefix}${k}`]
  )
}

describe('locales', () => {
  it('loads every locale file', () => {
    expect(Object.keys(messages).sort()).toEqual(['da', 'de', 'en', 'es', 'fr', 'hu', 'it', 'pl', 'sl', 'zh'])
    expect(availableLanguages.map((l) => l.code)).toContain('it')
  })

  it.each(Object.keys(messages))('%s has every text', (locale) => {
    expect(keys(messages[locale]).sort()).toEqual(keys(messages.en).sort())
  })

  it('has every text the code uses', () => {
    const sources = import.meta.glob(['./**/*.vue', './**/*.js', '!./**/*.test.js'], {
      eager: true,
      query: '?raw',
      import: 'default',
    })
    const used = Object.values(sources).flatMap((source) =>
      [...source.matchAll(/\bt\(\s*['"`]([\w.]+\w)['"`]/g)].map((match) => match[1])
    )
    expect(used.length).toBeGreaterThan(100)
    expect(used.filter((key) => !keys(messages.en).includes(key))).toEqual([])
  })

  // vue-i18n 9+ treats { } @ $ | as message syntax; a stray one breaks the message.
  it.each(Object.keys(messages))('every %s message compiles', (locale) => {
    const errors = []
    const local = createI18n({
      legacy: false,
      locale,
      messages: { [locale]: messages[locale] },
      missingWarn: false,
      fallbackWarn: false,
      warnHtmlMessage: false,
    })
    const spy = vi.spyOn(console, 'error').mockImplementation((...args) => errors.push(args.join(' ')))
    const warn = vi.spyOn(console, 'warn').mockImplementation((...args) => errors.push(args.join(' ')))
    for (const key of keys(messages[locale])) {
      const raw = key.split('.').reduce((o, k) => o[k], messages[locale])
      const out = local.global.t(key, ['A', 'B'], 2)
      expect(typeof out, key).toBe('string')
      // A message that fails to compile comes back as its key.
      if (raw !== key) {
        expect(out, `${locale}: ${key} did not compile`).not.toBe(key)
      }
    }
    spy.mockRestore()
    warn.mockRestore()
    expect(errors).toEqual([])
  })
})

describe('translations', () => {
  it('formats plurals and list interpolation as the views use them', () => {
    applyUserLanguage('en')
    const { t } = i18n.global
    expect(t('quickentry', 0)).toBe('No Quick Entries')
    expect(t('quickentry', 1)).toBe('Quick Entry')
    expect(t('quickentry', 2)).toBe('Quick Entries')
    expect(t('pastxdays', 30)).toBe('Past 30 days')
    expect(t('unprocessedquickentries', [3], 3)).toBe('You have 3 quick entries pending to be processed.')
    expect(t('per', ['$1.50', 'L'])).toContain('$1.50')
  })

  it('switches to the user language and back to the browser language', () => {
    applyUserLanguage('it')
    expect(i18n.global.locale.value).toBe('it')
    expect(i18n.global.t('menu.settings')).toBe(messages.it.menu.settings)

    applyUserLanguage('')
    expect(i18n.global.locale.value).toBe(navigator.language.split('-')[0])

    applyUserLanguage('xx')
    expect(i18n.global.locale.value).toBe(navigator.language.split('-')[0])
  })
})
