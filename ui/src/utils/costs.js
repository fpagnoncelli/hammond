const MILES = 0
const KM_IN_MILE = 1.609344

// The costs of a vehicle by year and currency, newest first, then those of all
// years. Distances are in the given unit; perDistance is null when unknown.
// Odometer readings only count for the distance.
export function yearlyCosts(fillups, expenses, distanceUnit, readings = []) {
  const entries = [
    ...fillups.map((f) => ({ ...entry(f, distanceUnit), kind: 'fuel', name: f.fuelSubType, amount: f.totalAmount })),
    ...expenses.map((e) => ({ ...entry(e, distanceUnit), kind: 'expense', name: e.category ? `#${e.category}` : e.expenseType, amount: e.amount })),
  ]
  const distances = distanceByYear([...entries, ...readings.map((r) => entry(r, distanceUnit))])
  const years = [...distances.keys()].sort((a, b) => b - a)
  const allTime = [...distances.values()].reduce((sum, distance) => sum + distance, 0)
  return [
    ...years.flatMap((year) =>
      costs(
        year,
        entries.filter((e) => e.year === year),
        distances.get(year)
      )
    ),
    ...(years.length > 1 ? costs(null, entries, allTime) : []),
  ]
}

function entry({ date, odoReading, distanceUnit, currency }, unit) {
  const km = odoReading * (distanceUnit === MILES ? KM_IN_MILE : 1)
  return { year: new Date(date).getFullYear(), odo: unit === MILES ? km / KM_IN_MILE : km, currency }
}

// From the last reading of the years before, or the first one ever, to the
// last one of the year.
function distanceByYear(entries) {
  const distances = new Map()
  let last = null
  for (const year of [...new Set(entries.map((e) => e.year))].sort((a, b) => a - b)) {
    const readings = entries.filter((e) => e.year === year && e.odo > 0).map((e) => e.odo)
    const start = last ?? Math.min(...readings)
    const end = Math.max(...readings, last ?? 0)
    distances.set(year, readings.length ? end - start : 0)
    if (readings.length) last = end
  }
  return distances
}

function costs(year, entries, distance) {
  const currencies = [...new Set(entries.map((e) => e.currency))]
  return currencies.map((currency) => {
    const items = new Map()
    for (const { kind, name, amount } of entries.filter((e) => e.currency === currency)) {
      const label = (name || '').trim()
      const key = `${kind} ${label.toLowerCase()}`
      const item = items.get(key) || { kind, name: label, amount: 0 }
      item.amount += amount
      items.set(key, item)
    }
    const sorted = [...items.values()].sort((a, b) => b.amount - a.amount)
    const sum = (kind) => sorted.filter((item) => item.kind === kind).reduce((total, item) => total + item.amount, 0)
    const [fuel, other] = [sum('fuel'), sum('expense')]
    return {
      year,
      currency,
      fuel,
      other,
      total: fuel + other,
      distance,
      // The distance cannot be split between currencies.
      perDistance: currencies.length === 1 && distance > 0 ? (fuel + other) / distance : null,
      items: sorted,
    }
  })
}

// The total cost of ownership: depreciation (purchase minus sale price) plus
// the running costs of all years, over the distance since the purchase.
// Null without a purchase price. The purchase odometer is in the given unit.
export function ownershipCost(vehicle, fillups, expenses, distanceUnit, readings = []) {
  if (!(vehicle.purchasePrice > 0)) return null
  const rows = yearlyCosts(fillups, expenses, distanceUnit, readings)
  const allTime = rows.filter((row) => row.year === null)
  const row = (allTime.length ? allTime : rows).reduce((a, b) => (b.total > (a?.total ?? -1) ? b : a), null)
  const depreciation = vehicle.purchasePrice - (vehicle.salePrice || 0)
  const odos = [...fillups, ...expenses, ...readings].map((e) => entry(e, distanceUnit).odo).filter((odo) => odo > 0)
  const latest = odos.length ? Math.max(...odos) : 0
  const distance = vehicle.purchaseOdo > 0 ? Math.max(latest - vehicle.purchaseOdo, 0) : row?.distance || 0
  const total = depreciation + (row?.total || 0)
  return {
    currency: row?.currency ?? null,
    depreciation,
    running: row?.total || 0,
    total,
    distance,
    perDistance: distance > 0 ? total / distance : null,
  }
}
