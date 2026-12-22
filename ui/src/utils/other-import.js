// Converts exports of other vehicle trackers into the body of
// POST /api/import/generic: { data: fillups, expenses }.

import Papa from 'papaparse'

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
    if (parts.y < 100) parts.y += 2000
  }
  const date = new Date(parts.y, parts.m - 1, parts.d)
  if (Number.isNaN(date.getTime()) || date.getMonth() !== parts.m - 1) throw new Error(`Unknown date "${value}"`)
  return date.toISOString()
}

// Arabic cultures write "٫" as the decimal separator and "٬" between thousands.
const ARABIC_DECIMAL = '\u066b'
const ARABIC_GROUP = /\u066c/g

const number = (value) => {
  const text = String(value ?? '')
    .replace(ARABIC_GROUP, '')
    .replace(ARABIC_DECIMAL, '.')
  const n = Number(text.replace(',', '.'))
  return Number.isFinite(n) ? n : 0
}
// An amount formatted with a currency, as "$1,234.56", "1.234,56 €",
// "(¤5.00)", "¥1,235" or "1.234,56 kr.". The last separator is the decimal one
// when another kind comes before it or 1 or 2 digits follow it; the others
// group thousands.
export function money(value) {
  const text = String(value ?? '')
  const negative = /^\s*\(|-/.test(text)
  let n
  if (text.includes(ARABIC_DECIMAL)) {
    n = Number(text.replace(/[^\d\u066b]/g, '').replace(ARABIC_DECIMAL, '.'))
  } else {
    const digits = text.replace(/[^\d.,]/g, '').replace(/^[.,]+|[.,]+$/g, '')
    const last = digits.match(/[.,](\d+)$/)
    const decimal = last && (new Set(digits.replace(/\d/g, '')).size > 1 || last[1].length <= 2)
    const whole = (decimal ? digits.slice(0, last.index) : digits).replace(/[.,]/g, '')
    n = Number(`${whole || 0}.${decimal ? last[1] : 0}`)
  }
  return Number.isFinite(n) ? (negative ? -n : n) : 0
}
const yes = (value) => ['true', 'yes', '1'].includes(String(value).trim().toLowerCase())
const join = (...texts) => texts.filter((t) => t && String(t).trim()).join(' - ')

// LubeLogger CSV exports. Fuel records have FuelConsumed and plain numbers;
// service, repair, upgrade and tax records have currency-formatted costs and
// become expenses of the given category. Odometer and supply records are
// skipped: they are no expenses (supplies are counted where they are used).
export function lubeLoggerRows(rows, { category = 'other', dateOrder = 'mdy' } = {}) {
  const out = { data: [], expenses: [] }
  let previousSoc = 0
  for (const [i, row] of rows.entries()) {
    if (!row.Date || 'InitialOdometer' in row || 'PartNumber' in row) continue
    const date = parseDay(row.Date, dateOrder)
    if ('FuelConsumed' in row) {
      let quantity = number(row.FuelConsumed)
      const total = number(row.Cost)
      const electric = 'EndingSoc' in row
      if (electric) {
        // Electric exports give the energy used since the previous charge,
        // not the energy added: work that back out from the charge levels.
        const start = number(row.StartingSoc)
        const end = number(row.EndingSoc)
        if (i > 0) {
          quantity =
            previousSoc > start && end > start
              ? Math.round(((quantity * (end - start)) / (previousSoc - start)) * 1000) / 1000
              : 0
        }
        if (end) previousSoc = end
      }
      out.data.push({
        date,
        odoReading: Math.round(number(row.Odometer)),
        fuelQuantity: quantity,
        totalAmount: total,
        perUnitPrice: quantity ? Math.round((total / quantity) * 1000) / 1000 : 0,
        isTankFull: yes(row.IsFillToFull),
        hasMissedFillup: yes(row.MissedFuelUp),
        comments: row.Notes || '',
        ...(electric && { fuelUnit: KWH }),
      })
    } else {
      out.expenses.push({
        date,
        odoReading: Math.round(number(row.Odometer)),
        amount: money(row.Cost),
        expenseType: row.Description || '',
        category,
        comments: row.Notes || '',
      })
    }
  }
  return out
}

// What a LubeLogger CSV holds, from its columns: 'fuel', 'tax', 'records'
// (service, repair or upgrade: same columns) or 'other'.
export function lubeLoggerKind(fields = []) {
  if (fields.includes('FuelConsumed')) return 'fuel'
  if (!fields.includes('Date') || !fields.includes('Cost') || fields.includes('PartNumber')) return 'other'
  return fields.includes('Odometer') ? 'records' : 'tax'
}

// Category of a LubeLogger file of records, from its name; exports are
// named with a random id, so 'other' when the name tells nothing.
export function lubeLoggerCategory(fileName) {
  const name = fileName.toLowerCase()
  if (name.includes('service')) return 'service'
  if (name.includes('repair')) return 'repair'
  if (name.includes('tax')) return 'tax'
  return 'other'
}

// Reads one LubeLogger CSV. `category` applies to files of records.
export function lubeLoggerFile(text, { category = 'other', dateOrder = 'mdy' } = {}) {
  const { data, meta } = Papa.parse(text, { header: true, skipEmptyLines: true })
  const kind = lubeLoggerKind(meta.fields)
  const rows = kind === 'other' ? [] : data
  return { kind, ...lubeLoggerRows(rows, { category: kind === 'tax' ? 'tax' : category, dateOrder }) }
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

// A May export: the JSON file, or the data.json of a full backup ZIP.
export async function readMayExport(bytes) {
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength)
  if (bytes.length < 4 || view.getUint32(0, true) !== 0x04034b50) return JSON.parse(new TextDecoder().decode(bytes))
  return JSON.parse(new TextDecoder().decode(await zipEntry(bytes, view, 'data.json')))
}

// One file of a ZIP archive, found through its central directory.
async function zipEntry(bytes, view, name) {
  let end = bytes.length - 22
  while (end >= 0 && view.getUint32(end, true) !== 0x06054b50) end--
  if (end < 0) throw new Error('Not a ZIP archive')
  let at = view.getUint32(end + 16, true)
  for (let i = view.getUint16(end + 10, true); i > 0; i--) {
    const nameLength = view.getUint16(at + 28, true)
    const entry = new TextDecoder().decode(bytes.subarray(at + 46, at + 46 + nameLength))
    if (entry === name) {
      const method = view.getUint16(at + 10, true)
      const local = view.getUint32(at + 42, true)
      const start = local + 30 + view.getUint16(local + 26, true) + view.getUint16(local + 28, true)
      const data = bytes.subarray(start, start + view.getUint32(at + 20, true))
      if (method === 0) return data
      if (method !== 8) throw new Error(`Unsupported compression in ${name}`)
      const stream = new Response(data).body.pipeThrough(new DecompressionStream('deflate-raw'))
      return new Uint8Array(await new Response(stream).arrayBuffer())
    }
    at += 46 + nameLength + view.getUint16(at + 30, true) + view.getUint16(at + 32, true)
  }
  throw new Error(`${name} not found in the archive`)
}

// May keeps volumes as typed, in the unit of the user's preferences.
const mayVolumeUnits = { L: 0, gal: 1, us_gal: 2 }

export function mayVehicleEntries(vehicle, preferences) {
  const day = (date) => parseDay(String(date).slice(0, 10), 'ymd')
  const fuelUnit = mayVolumeUnits[preferences?.volume_unit]
  const data = [
    ...(vehicle.fuel_logs || []).map((log) => ({
      ...(fuelUnit !== undefined && { fuelUnit }),
      date: day(log.date),
      odoReading: log.odometer_confirmed === false ? 0 : Math.round(number(log.odometer)),
      fuelQuantity: number(log.volume),
      perUnitPrice: number(log.price_per_unit),
      totalAmount: number(log.total_cost),
      discount:
        Math.round((number(log.volume) * number(log.discount_per_unit) + number(log.discount_amount)) * 100) / 100,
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
