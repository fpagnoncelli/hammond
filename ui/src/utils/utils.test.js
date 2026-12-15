import { describe, expect, it } from 'vitest'
import { formatCurrency } from './currency'
import { dateRangeStart } from './date-range'
import { createPinia, setActivePinia } from 'pinia'
import { useUsersStore } from '@state/users'
import Papa from 'papaparse'
import { entriesToCsv } from './csv-export'
import { formatDate, formatDateTime } from './format-date'
import { averageMileage, byTank, looksMissed, mileageUnit, tankRange } from './mileage'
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
  it('uses the format chosen by the user', () => {
    setActivePinia(createPinia())
    expect(formatDate(new Date(2002, 5, 1))).toBe('06/01/2002')
    useUsersStore().me = { dateFormat: 'dd/MM/yyyy' }
    expect(formatDate('2017-12-11T10:00:00')).toBe('11/12/2017')
    expect(formatDateTime('2017-12-11T10:00:00')).toBe('11/12/2017 10:00')
  })
})

describe('mileage', () => {
  it('splits the entries by tank only for vehicles that have more', () => {
    const entries = [{ fuelSubType: 'Benzina' }, { fuelSubType: 'GPL' }, { fuelSubType: 'gpl ' }]
    expect(byTank({ separateTanks: true }, entries).map((t) => [t.name, t.entries.length])).toEqual([
      ['GPL', 2],
      ['Benzina', 1],
    ])
    expect(byTank({}, entries)).toHaveLength(1)
  })

  it('keeps the unit of fuels not sold by volume', () => {
    expect(mileageUnit('litre_100km', 'litre')).toBe('L/100km')
    expect(mileageUnit('litre_100km', 'kilowatthour')).toBe('kWh/100km')
    expect(mileageUnit('mpg', 'kilowatthour')).toBe('mi/kWh')
  })

  it('notices a missing fillup', () => {
    const readings = [185200, 185672, 186290, 186860, 187440]
    expect(looksMissed(readings, 188000)).toBe(false)
    expect(looksMissed(readings, 188850)).toBe(true)
    expect(looksMissed(readings.slice(0, 2), 188850)).toBe(false)
  })
})

describe('entriesToCsv', () => {
  const entry = { odoReading: 1000, currency: 'EUR', comments: '=1+1', user: { name: 'Ann' } }
  const fillup = { ...entry, date: '2026-02-01T10:00:00Z', fuelQuantity: 40.5, fuelUnitDetail: { key: 'litre' }, perUnitPrice: 0.69, totalAmount: 27.95, isTankFull: true }
  const expense = { ...entry, date: '2026-01-01T00:00:00Z', amount: 100, expenseType: 'Tax; "2026"' }

  it('writes one row for each entry, oldest first', () => {
    const rows = Papa.parse(entriesToCsv([fillup], [expense], 'en'), { header: true }).data
    expect(rows.map((row) => [row.type, row.date, row.total])).toEqual([
      ['expense', '2026-01-01', '100'],
      ['fillup', '2026-02-01', '27.95'],
    ])
    expect(rows[0].expenseType).toBe('Tax; "2026"')
    expect(rows[0].comments).toBe("'=1+1")
  })

  it('suits spreadsheets where decimals use a comma', () => {
    const csv = entriesToCsv([fillup], [], 'it')
    expect(csv).toContain('type;date;')
    expect(csv).toContain(';40,5;litre;0,69;27,95;')
  })
})

describe('averageMileage', () => {
  it('weighs every stretch by its distance', () => {
    const entries = [
      { distance: 900, fuel: 45 }, // 5 L/100km
      { distance: 100, fuel: 10 }, // 10 L/100km
      { distance: 0, fuel: 0 }, // not a full tank
    ]
    expect(averageMileage(entries, 'litre_100km')).toBeCloseTo(5.5)
    expect(averageMileage(entries, 'km_litre')).toBeCloseTo(1000 / 55)
    expect(averageMileage([], 'mpg')).toBeNull()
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
      date: new Date(2024, 0, 2).toISOString(),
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

describe('tankRange', () => {
  const entries = [
    { distance: 500, fuel: 25 },
    { distance: 300, fuel: 15 },
  ]
  it('uses the capacity of the right tank', () => {
    expect(tankRange({ tankCapacities: { '': 40 } }, '', entries)).toBe(800)
    expect(tankRange({ separateTanks: true, tankCapacities: { gpl: 30 } }, ' GPL', entries)).toBe(600)
    expect(tankRange({ separateTanks: true, tankCapacities: { gpl: 30 } }, 'Petrol', entries)).toBeNull()
    expect(tankRange({}, '', entries)).toBeNull()
  })
})
