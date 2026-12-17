import { describe, expect, it } from 'vitest'
import { ownershipCost, yearlyCosts } from './costs'

const KM = 1
const fillup = (date, odoReading, totalAmount, fuelSubType = 'LPG', rest = {}) => ({
  date: `${date}T12:00:00`,
  odoReading,
  totalAmount,
  fuelSubType,
  currency: 'EUR',
  distanceUnit: KM,
  ...rest,
})
const expense = (date, amount, expenseType, rest = {}) => ({
  date: `${date}T12:00:00`,
  odoReading: 0,
  amount,
  expenseType,
  currency: 'EUR',
  distanceUnit: KM,
  ...rest,
})
const summary = (rows) => rows.map(({ year, total, distance, perDistance }) => [year, total, distance, perDistance])

describe('yearlyCosts', () => {
  it('adds up each year and all of them', () => {
    const rows = yearlyCosts(
      [fillup('2025-02-01', 1000, 50), fillup('2025-12-20', 3000, 50), fillup('2026-01-10', 3500, 50)],
      [expense('2025-05-01', 100, 'Tax'), expense('2026-06-01', 200, 'Service', { odoReading: 5000 })],
      KM
    )
    expect(summary(rows)).toEqual([
      [2026, 250, 2000, 0.125],
      [2025, 200, 2000, 0.1],
      [null, 450, 4000, 0.1125],
    ])
    expect(rows[0]).toMatchObject({ fuel: 50, other: 200 })
  })

  it('groups fuels and expense types, whatever the case', () => {
    const [{ items }] = yearlyCosts(
      [fillup('2026-01-01', 10, 5), fillup('2026-01-02', 20, 7, 'lpg '), fillup('2026-01-03', 30, 20, 'Petrol')],
      [expense('2026-01-04', 1, 'LPG')],
      KM
    )
    expect(items).toEqual([
      { kind: 'fuel', name: 'Petrol', amount: 20 },
      { kind: 'fuel', name: 'LPG', amount: 12 },
      { kind: 'expense', name: 'LPG', amount: 1 },
    ])
  })

  it('converts distances', () => {
    const miles = [fillup('2026-01-01', 1000, 1, '', { distanceUnit: 0 }), fillup('2026-02-01', 1100, 1, '', { distanceUnit: 0 })]
    expect(yearlyCosts(miles, [], KM)[0].distance).toBeCloseTo(160.93, 2)
    expect(yearlyCosts(miles, [], 0)[0].distance).toBeCloseTo(100, 5)
  })

  it('has no cost by distance without readings or with two currencies', () => {
    expect(summary(yearlyCosts([], [expense('2026-01-01', 10, 'Tax')], KM))).toEqual([[2026, 10, 0, null]])
    const rows = yearlyCosts(
      [fillup('2026-01-01', 100, 10), fillup('2026-02-01', 200, 20, '', { currency: 'CHF' })],
      [],
      KM
    )
    expect(rows.map((row) => [row.currency, row.total, row.perDistance])).toEqual([
      ['EUR', 10, null],
      ['CHF', 20, null],
    ])
    expect(yearlyCosts([], [], KM)).toEqual([])
  })
})

describe('yearlyCosts with odometer readings', () => {
  it('counts readings for the distance only', () => {
    const fillups = [fillup('2026-01-10', 10000, 50), fillup('2026-06-10', 12000, 50)]
    const readings = [{ date: '2026-12-20', odoReading: 13000, distanceUnit: KM }]
    expect(summary(yearlyCosts(fillups, [], KM, readings))).toEqual([[2026, 100, 3000, 100 / 3000]])
  })
})

describe('yearlyCosts categories', () => {
  it('groups expenses with a category under it', () => {
    const e = (category, expenseType, amount) => ({
      date: '2026-03-01',
      odoReading: 0,
      distanceUnit: 1,
      currency: 'EUR',
      category,
      expenseType,
      amount,
    })
    const [row] = yearlyCosts([], [e('service', 'Tagliando', 100), e('service', 'Oil', 50), e('', 'Wash', 10)], 1)
    expect(row.items.map((i) => [i.name, i.amount])).toEqual([
      ['#service', 150],
      ['Wash', 10],
    ])
  })
})

describe('ownershipCost', () => {
  it('adds depreciation to the running costs over the distance since purchase', () => {
    const f = (date, odo, amount) => ({ date, odoReading: odo, distanceUnit: 1, currency: 'EUR', totalAmount: amount, fuelSubType: 'LPG' })
    const vehicle = { purchasePrice: 10000, salePrice: 4000, purchaseOdo: 50000 }
    const cost = ownershipCost(vehicle, [f('2025-01-01', 51000, 50), f('2026-01-01', 60000, 50)], [], 1)
    expect(cost.depreciation).toBe(6000)
    expect(cost.running).toBe(100)
    expect(cost.distance).toBe(10000)
    expect(cost.perDistance).toBeCloseTo(0.61)
    expect(ownershipCost({}, [], [], 1)).toBeNull()
  })
})
