import { tankOf } from './mileage'

// The filling stations used so far, the most recent first, each with the last
// fillup of the same fuel there, if any.
export function knownStations(vehicles, vehicle, fillup) {
  const stations = new Map()
  const all = vehicles.flatMap((v) => (v.fillups || []).map((f) => ({ ...f, fuelType: v.fuelType })))
  for (const entry of all.sort((a, b) => new Date(b.date) - new Date(a.date))) {
    const name = (entry.fillingStation || '').trim()
    if (!name) continue
    const key = name.toLowerCase()
    if (!stations.has(key)) stations.set(key, { name, last: null })
    const station = stations.get(key)
    const sameFuel =
      entry.fuelType === vehicle.fuelType && tankOf(entry) === tankOf(fillup) && entry.fuelUnit === fillup.fuelUnit
    if (!station.last && sameFuel) station.last = entry
  }
  return [...stations.values()]
}
