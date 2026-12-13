import { describe, expect, it } from 'vitest'
import { formatCurrency } from './currency'
import { dateRangeStart } from './date-range'
import formatDate, { parseAndFormatDate } from './format-date'
import { csvToFillups } from './generic-import'

describe('formatCurrency', () => {
  it('formats with the ISO code', () => {
    expect(formatCurrency(1234.5, 'EUR')).toMatch(/1.?234[.,]50/)
    expect(formatCurrency(1234.5, 'EUR')).toContain('€')
    expect(formatCurrency(10, 'USD')).toMatch(/10[.,]00/)
  })

  it('falls back for unknown codes and empty amounts', () => {
    expect(formatCurrency(5, 'NOPE')).toBe('NOPE 5.00')
    expect(formatCurrency(null, '')).toBe('0.00')
  })
})

describe('format-date', () => {
  it('formats dates', () => {
    expect(formatDate(new Date(2002, 5, 1))).toBe('Jun 1st, 2002')
    expect(parseAndFormatDate('2017-12-11T10:00:00')).toBe('Dec 11, 2017')
  })
})

describe('dateRangeStart', () => {
  // Wednesday 2026-12-09, 15:30
  const now = new Date(2026, 11, 9, 15, 30)

  it('starts weeks on Monday', () => {
    const start = dateRangeStart('this_week', { now })
    expect(start.getDay()).toBe(1)
    expect(start.getDate()).toBe(7)
    expect(start.getHours()).toBe(15)
    expect(dateRangeStart('this_week', { now, startOfDay: true }).getHours()).toBe(0)
  })

  it('handles Sundays', () => {
    const sunday = new Date(2026, 11, 13, 9)
    expect(dateRangeStart('this_week', { now: sunday }).getDate()).toBe(7)
  })

  it('computes the other ranges', () => {
    expect(dateRangeStart('this_month', { now })).toEqual(new Date(2026, 11, 1))
    expect(dateRangeStart('past_30_days', { now }).getDate()).toBe(9)
    expect(dateRangeStart('past_30_days', { now }).getMonth()).toBe(10)
    expect(dateRangeStart('past_3_months', { now }).getMonth()).toBe(8)
    expect(dateRangeStart('this_year', { now })).toEqual(new Date(2026, 0, 1))
    expect(dateRangeStart('all_time', { now })).toEqual(new Date(1969, 4, 20))
  })
})

describe('csvToFillups', () => {
  const fileData = [
    ['Date', 'Litres', 'Price', 'Total', 'Odo', 'Full', 'Station', 'Note'],
    ['2024-01-02', 40, 1.5, 60, 1000, true, 'Shell', 'first'],
    ['2024-01-20', 30, 2, 60, 1500, false, 'Esso', 'second'],
  ]
  const baseMap = {
    fuelQuantity: 1,
    perUnitPrice: 2,
    totalAmount: 3,
    odoReading: 4,
    isTankFull: 5,
    hasMissedFillup: null,
    comments: [7],
    fillingStation: 6,
    date: 0,
    fuelSubType: null,
  }

  it('maps the chosen columns', () => {
    const [first, second] = csvToFillups(fileData, baseMap)
    expect(first).toEqual({
      fuelQuantity: 40,
      perUnitPrice: 1.5,
      totalAmount: 60,
      odoReading: 1000,
      isTankFull: true,
      comments: 'Note: first\n',
      fillingStation: 'Shell',
      date: new Date('2024-01-02').toISOString(),
    })
    expect(second.isTankFull).toBe(false)
  })

  it('calculates the total and inverts the tank flag', () => {
    const [first] = csvToFillups(fileData, { ...baseMap, totalAmount: -1 }, { invertFullTank: true })
    expect(first.totalAmount).toBe(60)
    expect(first.isTankFull).toBe(false)
  })

  it('reads text tank values', () => {
    const data = [fileData[0], ['2024-01-02', 40, 1.5, 60, 1000, 'Yes', 'Shell', '']]
    const opts = { isFullTankString: true, filledValueString: 'yes', notFilledValueString: 'no' }
    expect(csvToFillups(data, baseMap, opts)[0].isTankFull).toBe(true)
    data[1][5] = 'maybe'
    expect(() => csvToFillups(data, baseMap, opts)).toThrow(/maybe/)
  })
})
