// Errors in the language of the user. The server answers in English: known
// messages have a translation under `errors`, whose key is the message itself.
import i18n from '@src/i18n'

const { t, te } = i18n.global
const hasText = (key) => te(key) || te(key, 'en')
const keyOf = (message) =>
  `errors.${message
    .split(':')[0]
    .toLowerCase()
    .replace(/[^a-z]+/g, '_')}`

export function errorText(error) {
  const { response, message } = error
  if (!response || response.status >= 502) return t('errors.unreachable')
  const detail = Object.values(response.data?.errors || {})[0]
  if (typeof detail === 'string' && hasText(keyOf(detail))) return t(keyOf(detail))
  if (response.status === 403) return t('errors.forbidden')
  if (response.status === 404) return t('errors.missing')
  return t('errors.other', { detail: detail || message })
}

const importFields = {
  date: 'date',
  total: 'total',
  odo: 'odometer',
  cost: 'price',
  quantity: 'quantity',
  vehicle: 'vehicle',
}

// "Found an invalid total cost at refuel row 3"
export function importErrorText(message) {
  const [, what, row] = /^Found an (?:invalid|unmapped) (\w+).* row (\d+)$/.exec(message) || []
  if (!what) return message
  return t(what === 'vehicle' ? 'errors.importvehicle' : 'errors.importvalue', { row, field: t(importFields[what]) })
}
