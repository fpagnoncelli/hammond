import { beforeAll, describe, expect, it } from 'vitest'
import { applyUserLanguage } from '@src/i18n'
import { errorText, importErrorText } from './error-text'

const error = (status, message) => ({
  message: `Request failed with status code ${status}`,
  response: { status, data: { errors: message && { key: message } } },
})

describe('errors', () => {
  beforeAll(() => applyUserLanguage('it'))

  it('translates the messages of the server', () => {
    expect(errorText(error(403, 'wrong email or password'))).toBe('Email o password errata.')
    expect(errorText(error(422, 'this user still owns vehicles: transfer or delete them first'))).toContain('possiede')
    expect(errorText(error(422, 'not a valid Hammond backup: there is no admin in it'))).toContain('backup valido')
  })

  it('explains the others by their status', () => {
    expect(errorText({ message: 'Network Error' })).toContain('non è raggiungibile')
    expect(errorText(error(404, 'fillup not found'))).toContain('Non trovato')
    expect(errorText(error(403))).toContain('permessi')
    expect(errorText(error(500, 'disk full'))).toBe('Qualcosa è andato storto: disk full')
  })

  it('translates the errors of the imports', () => {
    expect(importErrorText('Found an invalid total cost at refuel row 3')).toBe('Riga 3: il valore di "Totale" non è valido')
    expect(importErrorText('Found an invalid date/time at row 12')).toContain('"Data"')
    expect(importErrorText('Found an unmapped vehicle entry at row 5')).toContain('Riga 5: nessun veicolo')
    expect(importErrorText('something else')).toBe('something else')
  })
})
