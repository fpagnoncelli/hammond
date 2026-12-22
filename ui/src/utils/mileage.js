export const mileageUnits = {
  litre_100km: 'L/100km',
  km_litre: 'km/L',
  mpg: 'mpg US',
  mpg_uk: 'mpg UK',
}

// Fuels not sold by volume keep their unit, e.g. kWh/100km instead of L/100km.
const otherUnits = { kilowatthour: 'kWh', kilogram: 'kg', minutes: 'min' }

export function mileageUnit(option, fuelUnit) {
  const unit = otherUnits[fuelUnit]
  if (!unit) return mileageUnits[option]
  return { litre_100km: `${unit}/100km`, km_litre: `km/${unit}` }[option] || `mi/${unit}`
}

export const tankOf = (entry) => (entry.fuelSubType || '').trim().toLowerCase()

// The fillups or mileages of each tank, the most used first.
export function byTank(vehicle, entries) {
  if (!vehicle.separateTanks) return [{ name: '', entries }]
  const tanks = new Map()
  for (const entry of entries) {
    const key = tankOf(entry)
    if (!tanks.has(key)) tanks.set(key, { name: (entry.fuelSubType || '').trim(), entries: [] })
    tanks.get(key).entries.push(entry)
  }
  return [...tanks.values()].sort((a, b) => b.entries.length - a.entries.length)
}

const kmInMile = 1.609344
const litresIn = { litre: 1, gallon: 4.54609, usgallon: 3.785412 }

// The unit of the fuel in the mileages: volumes are converted for the option.
export function mileageFuelUnit(option, fuelUnit) {
  return litresIn[fuelUnit] ? { mpg: 'usgallon', mpg_uk: 'gallon' }[option] || 'litre' : fuelUnit
}

// How far a full tank goes, from its capacity and the average consumption,
// in `distanceUnit` ('kilometers' or 'miles') or in hours.
export function tankRange(vehicle, tankName, entries, option, distanceUnit) {
  const capacity = (vehicle.tankCapacities || {})[vehicle.separateTanks ? tankOf({ fuelSubType: tankName }) : '']
  const total = (key) => entries.reduce((sum, entry) => sum + entry[key], 0)
  const [distance, fuel] = [total('distance'), total('fuel')]
  if (!capacity || !distance || !fuel) return null
  // The capacity is in the unit of the fillups.
  const fuelUnit = entries[0].fuelUnitDetail.key
  const tank = (capacity * (litresIn[fuelUnit] || 1)) / (litresIn[mileageFuelUnit(option, fuelUnit)] || 1)
  const range = (tank * distance) / fuel
  const inMiles = option === 'mpg' || option === 'mpg_uk'
  if (vehicle.usesHours || inMiles === (distanceUnit === 'miles')) return range
  return inMiles ? range * kmInMile : range / kmInMile
}

// Average over all the distance driven, not the average of the single fillups.
export function averageMileage(entries, option) {
  const total = (key) => entries.reduce((sum, entry) => sum + entry[key], 0)
  const [distance, fuel] = [total('distance'), total('fuel')]
  if (!distance || !fuel) return null
  return option === 'litre_100km' ? (fuel / distance) * 100 : distance / fuel
}

// Whether the distance since the last fillup is more than twice the usual one,
// so that a fillup was probably not recorded. `readings` are the odometer
// readings so far, in any order.
export function looksMissed(readings, odoReading) {
  const sorted = [...readings].sort((a, b) => a - b)
  if (sorted.length < 4) return false
  const distances = sorted.slice(1).map((odo, i) => odo - sorted[i])
  const usual = distances.sort((a, b) => a - b)[Math.floor(distances.length / 2)]
  return usual > 0 && odoReading - Math.max(...readings) > usual * 2
}
