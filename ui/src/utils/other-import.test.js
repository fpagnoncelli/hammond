import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import {
  lubeLoggerCategory,
  lubeLoggerFile,
  lubeLoggerRows,
  mayVehicleEntries,
  mayVehicles,
  money,
  parseDay,
  readMayExport,
} from './other-import'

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

const fixture = (name, encoding = 'utf-8') =>
  readFileSync(join(import.meta.dirname, 'fixtures', name), encoding || undefined)

describe('money', () => {
  it('reads amounts formatted with a currency in any culture', () => {
    expect(money('$1,234.56')).toBe(1234.56)
    expect(money('1.234,56\u00a0€')).toBe(1234.56)
    expect(money('1\u202f234,56\u00a0€')).toBe(1234.56)
    expect(money('CHF 1’234.50')).toBe(1234.5)
    expect(money('¥12,000')).toBe(12000)
    expect(money('(¤5.00)')).toBe(-5)
    expect(money('-$5.00')).toBe(-5)
    expect(money('42.5')).toBe(42.5)
    expect(money('')).toBe(0)
  })

  it('reads three decimals, Arabic separators and symbols with dots', () => {
    expect(money('1٬234٫560 د.ك.\u200f')).toBe(1234.56)
    expect(money('45٫000 د.ك.\u200f')).toBe(45)
    expect(money('1,234.560 KWD')).toBe(1234.56)
    expect(money('1.234,56 kr.')).toBe(1234.56)
    expect(money('$1,234,567')).toBe(1234567)
  })
})

describe('LubeLogger exports', () => {
  const read = (name, options) => lubeLoggerFile(fixture(`lubelogger/${name}`), options)

  it('reads en-US fuel records, with quoted notes and missed fill-ups', () => {
    const { kind, data, expenses } = read('gas-en-US.csv', { dateOrder: 'mdy' })
    expect(kind).toBe('fuel')
    expect(expenses).toEqual([])
    expect(data).toHaveLength(5)
    expect(data[0]).toMatchObject({
      date: day(2025, 1, 5),
      odoReading: 10250,
      fuelQuantity: 11.204,
      totalAmount: 42.15,
    })
    expect(data[0]).not.toHaveProperty('fuelUnit')
    expect(data[2]).toMatchObject({ isTankFull: false, hasMissedFillup: false, comments: 'Half tank, cash' })
    expect(data[3]).toMatchObject({ isTankFull: true, hasMissedFillup: true })
    expect(data[3].comments).toBe('He said "fill it"\r\nsecond line')
    expect(data[4]).toMatchObject({ odoReading: 0, fuelQuantity: 8.25 })
  })

  it('reads de-DE fuel records with decimal commas', () => {
    const { data } = read('gas-de-DE.csv', { dateOrder: 'dmy' })
    expect(data[1]).toMatchObject({
      date: day(2025, 1, 19),
      odoReading: 15810,
      fuelQuantity: 40.1,
      totalAmount: 68.13,
      perUnitPrice: 1.699,
      comments: 'Autobahn',
    })
  })

  it('works back the energy added from the charge levels of electric records', () => {
    const { data } = read('gas-electric-en-GB.csv', { dateOrder: 'dmy' })
    expect(data.map((d) => d.fuelQuantity)).toEqual([36, 36, 12, 0, 36])
    expect(data.every((d) => d.fuelUnit === 4)).toBe(true)
    expect(data[1]).toMatchObject({ date: day(2025, 3, 9), totalAmount: 21.6, perUnitPrice: 0.6 })
    expect(data[2].isTankFull).toBe(false)
  })

  it('reads currency costs of service, repair and upgrade records in the chosen category', () => {
    const service = read('service-en-US.csv', { category: 'service' })
    expect(service.kind).toBe('records')
    expect(service.expenses.map((e) => e.amount)).toEqual([89.99, 1234.56, 0])
    expect(service.expenses[1]).toMatchObject({
      date: day(2025, 3, 15),
      odoReading: 10900,
      expenseType: 'Brakes, front',
      category: 'service',
    })
    const repair = read('repair-de-DE.csv', { category: 'repair', dateOrder: 'dmy' })
    expect(repair.expenses.map((e) => [e.amount, e.category])).toEqual([
      [1234.56, 'repair'],
      [19.9, 'repair'],
    ])
    expect(repair.expenses[0]).toMatchObject({ date: day(2025, 2, 12), comments: 'Steinschlag' })
    const upgrade = read('upgrade-invariant.csv', { dateOrder: 'mdy' })
    expect(upgrade.expenses.map((e) => [e.date, e.amount, e.category])).toEqual([
      [day(2025, 1, 5), 1234.56, 'other'],
      [day(2025, 2, 11), -5, 'other'],
    ])
    const japanese = read('service-ja-JP.csv', { category: 'service', dateOrder: 'ymd' })
    expect(japanese.expenses[0]).toMatchObject({ date: day(2025, 1, 5), amount: 12000, odoReading: 30100 })
  })

  it('recognises tax records by their columns', () => {
    const { kind, expenses } = read('tax-fr-FR.csv', { category: 'other', dateOrder: 'dmy' })
    expect(kind).toBe('tax')
    expect(expenses).toEqual([
      { date: day(2025, 1, 5), odoReading: 0, amount: 1234.56, expenseType: 'Vignette', category: 'tax', comments: '' },
      {
        date: day(2025, 6, 15),
        odoReading: 0,
        amount: 420,
        expenseType: 'Assurance',
        category: 'tax',
        comments: 'annuelle',
      },
    ])
  })

  it('skips odometer, supply and plan records', () => {
    for (const name of ['odometer-en-US.csv', 'supply-en-US.csv', 'plan-en-US.csv']) {
      const { kind, data, expenses } = read(name)
      expect(kind).toBe('other')
      expect(data.length + expenses.length).toBe(0)
    }
  })

  it('reads ar-KW exports, with Arabic separators and three-decimal dinars', () => {
    const fuel = read('gas-ar-KW.csv', { dateOrder: 'dmy' })
    expect(fuel.data.map((d) => [d.date, d.fuelQuantity, d.totalAmount])).toEqual([
      [day(2025, 1, 5), 41.2, 72.1],
      [day(2025, 1, 20), 38.5, 67.38],
      [day(2025, 2, 3), 15, 26.25],
      [day(2025, 2, 15), 30.4, 53.2],
      [day(2025, 3, 10), 44, 77],
      [day(2025, 3, 28), 37.25, 65.19],
    ])
    const repair = read('repair-ar-KW.csv', { category: 'repair', dateOrder: 'dmy' })
    expect(repair.expenses[0]).toMatchObject({ date: day(2025, 2, 20), amount: 1234.56, odoReading: 41600 })
  })

  it('gives back the energy added in real electric exports, with and without charge levels', () => {
    const levels = read('gas-electric-invariant.csv', { dateOrder: 'mdy' })
    expect(levels.data.map((d) => d.fuelQuantity)).toEqual([30, 35, 28.5, 40])
    const none = read('gas-electric-nosoc-invariant.csv', { dateOrder: 'mdy' })
    expect(none.data.map((d) => d.fuelQuantity)).toEqual([20, 24, 22])
  })

  it('makes dates the server accepts', () => {
    const { data } = read('gas-en-US.csv')
    expect(data.every((d) => !Number.isNaN(Date.parse(d.date)) && d.date.endsWith('Z'))).toBe(true)
    expect(parseDay('5.1.25', 'dmy')).toBe(day(2025, 1, 5))
  })
})

describe('May exports', () => {
  it('reads the JSON export of several vehicles', async () => {
    const json = await readMayExport(new Uint8Array(fixture('may/may_backup_20250412_101500.json', null)))
    const [car, ev] = mayVehicles(json)
    expect([car.name, ev.name]).toEqual(['Family car', 'EV'])

    const { data, expenses } = mayVehicleEntries(car)
    expect(data).toHaveLength(5)
    expect(data[0]).toMatchObject({
      date: day(2025, 4, 2),
      odoReading: 13620,
      fuelQuantity: 42.3,
      perUnitPrice: 1.459,
      totalAmount: 59.6,
      fillingStation: 'Tesco Extra',
      fuelSubType: 'e10',
    })
    expect(data[0].discount).toBeCloseTo(2.11, 2)
    // total = volume x price - discount, as Hammond reads it
    expect(data[0].fuelQuantity * data[0].perUnitPrice - data[0].discount).toBeCloseTo(data[0].totalAmount, 1)
    expect(data[1]).toMatchObject({ isTankFull: false, hasMissedFillup: false, comments: 'Partial, in a hurry' })
    expect(data[2]).toMatchObject({ hasMissedFillup: true, discount: 5, fillingStation: '' })
    expect(data[3]).toMatchObject({ odoReading: 0, fuelQuantity: 38.5 })
    expect(expenses.map((e) => e.category)).toEqual(['inspection', 'service', 'insurance', 'other', 'tyres', 'toll'])
    expect(expenses[1]).toMatchObject({ odoReading: 12850, amount: 129.99, comments: 'Main dealer - Synthetic 5W-30' })
    expect(expenses[2]).toMatchObject({ odoReading: 0, comments: 'Admiral' })

    const charges = mayVehicleEntries(ev)
    expect(charges.data.map((c) => [c.fuelQuantity, c.isTankFull, c.chargeLocation, c.fuelUnit])).toEqual([
      [11.2, false, 'public', 4],
      [52.4, true, 'public', 4],
      [38, true, 'home', 4],
      [20, true, 'public', 4],
    ])
    expect(charges.data[1]).toMatchObject({ fillingStation: 'Ionity - Services M1', totalAmount: 41.4 })
    expect(charges.data[3]).toMatchObject({ odoReading: 0, hasMissedFillup: true })
    expect(charges.expenses.map((e) => e.category)).toEqual(['tax', 'other'])
  })

  it('reads data.json from a full backup ZIP', async () => {
    const zip = await readMayExport(new Uint8Array(fixture('may/may_full_backup_20250412_101500.zip', null)))
    const json = await readMayExport(new Uint8Array(fixture('may/may_backup_20250412_101500.json', null)))
    expect(zip.export_info.backup_type).toBe('full')
    expect(mayVehicles(zip).map(mayVehicleEntries)).toEqual(mayVehicles(json).map(mayVehicleEntries))
  })

  it('takes the fuel unit from the preferences, and keeps amounts in the user currency', async () => {
    const json = await readMayExport(new Uint8Array(fixture('may/may_export_gallons.json', null)))
    expect(json.user_preferences.volume_unit).toBe('gal')
    const van = mayVehicles(json).find((v) => v.name === 'Van')
    const { data } = mayVehicleEntries(van, json.user_preferences)
    expect(data.map((d) => [d.fuelQuantity, d.perUnitPrice, d.totalAmount, d.fuelUnit])).toEqual([
      [9.25, 6.9, 63.83, 1],
      [10.5, 6.8, 71.4, 1],
    ])
    const car = mayVehicles(json).find((v) => v.name === 'Family car')
    const abroad = mayVehicleEntries(car, { volume_unit: 'L' }).data.find((d) => d.comments === 'Paid abroad')
    expect(abroad).toMatchObject({ totalAmount: 77, fuelUnit: 0 })
    expect(mayVehicleEntries(van).data[0]).not.toHaveProperty('fuelUnit')
    const zoe = mayVehicles(json).find((v) => v.name === 'Zoe')
    expect(mayVehicleEntries(zoe, json.user_preferences).data.every((d) => d.fuelUnit === 4)).toBe(true)
  })
})
