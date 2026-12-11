import { addDays, addMonths } from 'date-fns'

// Start date of a statistics range ('this_week', 'past_30_days', ...).
// `startOfDay` puts 'this_week' at midnight, as the home page stats did.
export function dateRangeStart(option, { startOfDay = false, now = new Date() } = {}) {
  const toDate = new Date(now)
  switch (option) {
    case 'this_week': {
      // Weeks start on Monday.
      const currentDayOfWeek = toDate.getDay()
      let toSubtract = 0
      if (currentDayOfWeek === 0) {
        toSubtract = -6
      }
      if (currentDayOfWeek > 1) {
        toSubtract = -1 * (currentDayOfWeek - 1)
      }
      if (startOfDay) {
        toDate.setHours(0, 0, 0, 0)
      }
      return addDays(toDate, toSubtract)
    }
    case 'this_month':
      return new Date(toDate.getFullYear(), toDate.getMonth(), 1)
    case 'past_30_days':
      return addDays(toDate, -30)
    case 'past_3_months':
      return addMonths(toDate, -3)
    case 'this_year':
      return new Date(toDate.getFullYear(), 0, 1)
    case 'all_time':
    default:
      return new Date(1969, 4, 20)
  }
}
