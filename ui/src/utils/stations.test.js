import { describe, expect, it } from 'vitest'
import { knownStations } from './stations'

const fillup = (date, fillingStation, perUnitPrice, fuelSubType = 'LPG', fuelUnit = 0) => ({
  date,
  fillingStation,
  perUnitPrice,
  fuelSubType,
  fuelUnit,
})

describe('knownStations', () => {
  it('has the last price of the same fuel at each station', () => {
    const car = {
      fuelType: 0,
      fillups: [
        fillup('2026-03-01', 'Eni', 1.8, 'Petrol'),
        fillup('2026-02-01', 'eni ', 0.72, 'lpg'),
        fillup('2026-01-01', 'Eni', 0.7),
        fillup('2026-01-02', '', 0.5),
      ],
    }
    const diesel = { fuelType: 1, fillups: [fillup('2026-04-01', 'Q8', 1.6)] }
    const stations = knownStations([car, diesel, {}], car, { fuelSubType: 'LPG', fuelUnit: 0 })
    expect(stations.map(({ name, last }) => [name, last?.perUnitPrice])).toEqual([
      ['Q8', undefined],
      ['Eni', 0.72],
    ])
  })
})
