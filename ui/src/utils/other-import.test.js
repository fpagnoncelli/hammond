import { describe, expect, it } from 'vitest'
import { lubeLoggerCategory, lubeLoggerRows, mayVehicleEntries, parseDay } from './other-import'

const day = (y, m, d) => new Date(y, m - 1, d).toISOString()

describe('parseDay', () => {
  it('reads the given order, and ISO dates as they are', () => {
    expect(parseDay('31/12/2024', 'dmy')).toBe(day(2024, 12, 31))
    expect(parseDay('12/31/2024', 'mdy')).toBe(day(2024, 12, 31))
    expect(parseDay('2024-12-31T10:00:00', 'dmy')).toBe(day(2024, 12, 31))
    expect(() => parseDay('31/12/2024', 'mdy')).toThrow()
  })
})

describe('lubeLoggerRows', () => {
  it('turns fuel records into fillups and the others into expenses', () => {
    const fuel = lubeLoggerRows(
      [
        {
          Date: '1/5/2025',
          Odometer: '1000',
          FuelConsumed: '40',
          Cost: '60',
          IsFillToFull: 'True',
          MissedFuelUp: 'False',
          Notes: '',
        },
      ],
      { dateOrder: 'mdy' }
    )
    expect(fuel.data[0]).toMatchObject({
      odoReading: 1000,
      fuelQuantity: 40,
      totalAmount: 60,
      perUnitPrice: 1.5,
      isTankFull: true,
    })
    expect(fuel.data[0].date).toBe(day(2025, 1, 5))
    const service = lubeLoggerRows([{ Date: '1/6/2025', Odometer: '1100', Description: 'Oil', Cost: '90' }], {
      category: lubeLoggerCategory('ServiceRecords.csv'),
    })
    expect(service.expenses[0]).toMatchObject({ amount: 90, expenseType: 'Oil', category: 'service' })
  })
})

describe('mayVehicleEntries', () => {
  it('maps fuel logs, charges and expenses', () => {
    const { data, expenses } = mayVehicleEntries({
      fuel_logs: [
        { date: '2025-02-01', odometer: 500, volume: 30, price_per_unit: 1.8, total_cost: 54, is_full_tank: true },
      ],
      charging_sessions: [{ date: '2025-02-02', odometer: 520, kwh_added: 20, total_cost: 5, charger_type: 'home' }],
      expenses: [{ date: '2025-02-03', category: 'tires', description: 'Winter tyres', cost: 400, vendor: 'Shop' }],
    })
    expect(data[0]).toMatchObject({ odoReading: 500, fuelQuantity: 30, totalAmount: 54, isTankFull: true })
    expect(data[1]).toMatchObject({ fuelUnit: 4, chargeLocation: 'home', fuelQuantity: 20 })
    expect(expenses[0]).toMatchObject({ category: 'tyres', expenseType: 'Winter tyres', comments: 'Shop', amount: 400 })
  })
})
