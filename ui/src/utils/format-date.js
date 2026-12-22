// Dates as the user chose in the settings.
import { format, parseISO } from 'date-fns'
import { useUsersStore } from '@state/users'

// The format of a language and region, as a date-fns pattern.
export function localeFormat(locale) {
  const fields = { day: 'dd', month: 'MM', year: 'yyyy' }
  return new Intl.DateTimeFormat(locale, { calendar: 'gregory', year: 'numeric', month: '2-digit', day: '2-digit' })
    .formatToParts()
    .map(({ type, value }) => fields[type] || value.replace(/\p{L}+/gu, "'$&'"))
    .join('')
}

// Without a choice, dates follow the browser.
const browserFormat = localeFormat(navigator.language)
const userFormat = () => useUsersStore().me?.dateFormat || browserFormat
const toDate = (date) => (typeof date === 'string' ? parseISO(date) : date)

export const formatDate = (date) => format(toDate(date), userFormat())
export const formatDateTime = (date) => format(toDate(date), `${userFormat()} HH:mm`)
