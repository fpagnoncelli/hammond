// Dates as the user chose in the settings.
import { format, parseISO } from 'date-fns'
import { useUsersStore } from '@state/users'

const userFormat = () => useUsersStore().me?.dateFormat || 'MM/dd/yyyy'
const toDate = (date) => (typeof date === 'string' ? parseISO(date) : date)

export const formatDate = (date) => format(toDate(date), userFormat())
export const formatDateTime = (date) => format(toDate(date), `${userFormat()} HH:mm`)
