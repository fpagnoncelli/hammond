// Converts exports of other vehicle trackers into the body of
// POST /api/import/generic: { data: fillups, expenses }.

const KWH = 4

// "2024-12-31", "12/31/2024" or "31.12.2024", read in the given order of
// day, month and year ('dmy', 'mdy' or 'ymd'). Midnight local time, as ISO.
export function parseDay(text, order = 'dmy') {
  const value = String(text || '').trim()
  const iso = /^(\d{4})-(\d{2})-(\d{2})/.exec(value)
  let parts
  if (iso) {
    parts = { y: +iso[1], m: +iso[2], d: +iso[3] }
  } else {
    const n = value
      .split(/[^\d]+/)
      .filter(Boolean)
      .map(Number)
    if (n.length < 3) throw new Error(`Unknown date "${value}"`)
    parts = Object.fromEntries([...order].map((key, i) => [key, n[i]]))
  }
  const date = new Date(parts.y, parts.m - 1, parts.d)
  if (Number.isNaN(date.getTime()) || date.getMonth() !== parts.m - 1) throw new Error(`Unknown date "${value}"`)
  return date.toISOString()
}

const number = (value) => {
  const n = Number(String(value ?? '').replace(',', '.'))
  return Number.isFinite(n) ? n : 0
}
const yes = (value) => ['true', 'yes', '1'].includes(String(value).trim().toLowerCase())
const join = (...texts) => texts.filter((t) => t && String(t).trim()).join(' - ')

// LubeLogger CSV exports: fuel records have FuelConsumed; the others (service,
// repair, upgrade, tax) become expenses of the given category.
export function lubeLoggerRows(rows, { category = 'other', dateOrder = 'mdy' } = {}) {
  const out = { data: [], expenses: [] }
  for (const row of rows) {
    if (!row.Date) continue
    const date = parseDay(row.Date, dateOrder)
    if ('FuelConsumed' in row) {
      const quantity = number(row.FuelConsumed)
      const total = number(row.Cost)
      out.data.push({
        date,
        odoReading: Math.round(number(row.Odometer)),
        fuelQuantity: quantity,
        totalAmount: total,
        perUnitPrice: quantity ? Math.round((total / quantity) * 1000) / 1000 : 0,
        isTankFull: yes(row.IsFillToFull),
        hasMissedFillup: yes(row.MissedFuelUp),
        comments: row.Notes || '',
      })
    } else {
      out.expenses.push({
        date,
        odoReading: Math.round(number(row.Odometer)),
        amount: number(row.Cost),
        expenseType: row.Description || '',
        category,
        comments: row.Notes || '',
      })
    }
  }
  return out
}

// Category of a LubeLogger file, from its name.
export function lubeLoggerCategory(fileName) {
  const name = fileName.toLowerCase()
  if (name.includes('service')) return 'service'
  if (name.includes('repair')) return 'repair'
  if (name.includes('tax')) return 'tax'
  return 'other'
}

const mayCategories = {
  maintenance: 'service',
  service: 'service',
  mot: 'inspection',
  inspection: 'inspection',
  repairs: 'repair',
  parts: 'repair',
  tires: 'tyres',
  insurance: 'insurance',
  tax: 'tax',
  registration: 'tax',
  parking: 'parking',
  tolls: 'toll',
  cleaning: 'cleaning',
}

// The vehicles of a May JSON export (or of the data.json of a full backup).
export const mayVehicles = (json) => json?.vehicles || []

export function mayVehicleEntries(vehicle) {
  const day = (date) => parseDay(String(date).slice(0, 10), 'ymd')
  const data = [
    ...(vehicle.fuel_logs || []).map((log) => ({
      date: day(log.date),
      odoReading: log.odometer_confirmed === false ? 0 : Math.round(number(log.odometer)),
      fuelQuantity: number(log.volume),
      perUnitPrice: number(log.price_per_unit),
      totalAmount: number(log.total_cost),
      discount: number(log.discount_amount),
      isTankFull: log.is_full_tank !== false,
      hasMissedFillup: !!log.is_missed,
      fillingStation: log.station || '',
      fuelSubType: log.fuel_grade || '',
      comments: log.notes || '',
    })),
    ...(vehicle.charging_sessions || []).map((s) => ({
      date: day(s.date),
      odoReading: Math.round(number(s.odometer)),
      fuelQuantity: number(s.kwh_added),
      perUnitPrice: number(s.cost_per_kwh),
      totalAmount: number(s.total_cost),
      isTankFull: !s.is_partial,
      hasMissedFillup: !!s.is_missed,
      fuelUnit: KWH,
      chargeLocation: /home/i.test(`${s.charger_type} ${s.location}`) ? 'home' : 'public',
      fillingStation: join(s.network, s.location),
      comments: s.notes || '',
    })),
  ]
  const expenses = (vehicle.expenses || []).map((e) => ({
    date: day(e.date),
    odoReading: Math.round(number(e.odometer)),
    amount: number(e.cost),
    expenseType: e.description || e.category || '',
    category: mayCategories[e.category] || 'other',
    comments: join(e.vendor, e.notes),
  }))
  return { data, expenses }
}
