import Papa from 'papaparse'

const columns = [
  ['type'],
  ['date'],
  ['odoReading', 'odometer'],
  ['fuelSubType', 'fuelSubType'],
  ['fuelQuantity', 'quantity'],
  ['fuelUnit', 'unit'],
  ['perUnitPrice', 'pricePerUnit'],
  ['totalAmount', 'total'],
  ['currency'],
  ['isTankFull', 'fullTank'],
  ['hasMissedFillup', 'missedFillup'],
  ['fillingStation'],
  ['expenseType'],
  ['comments'],
  ['user'],
  ['discount'],
]

// One row for each fillup and expense, oldest first. Where decimals use a comma
// spreadsheets expect semicolons between the columns.
export function entriesToCsv(fillups, expenses, locale) {
  const comma = (1.5).toLocaleString(locale).includes(',')
  const number = (value) => (comma && typeof value === 'number' ? String(value).replace('.', ',') : value)
  const common = (entry) => ({ ...entry, date: entry.date.slice(0, 10), user: entry.user.name, odoReading: entry.odoReading || '' })
  const rows = [
    ...fillups.map((entry) => ({ ...common(entry), type: 'fillup', fuelUnit: entry.fuelUnitDetail.key })),
    ...expenses.map((entry) => ({ ...common(entry), type: 'expense', totalAmount: entry.amount })),
  ].sort((a, b) => a.date.localeCompare(b.date) || a.odoReading - b.odoReading)

  return Papa.unparse(
    {
      fields: columns.map(([key, name = key]) => name),
      data: rows.map((row) => columns.map(([key]) => number(row[key]))),
    },
    // escapeFormulae: text starting with = must not run as a formula.
    { delimiter: comma ? ';' : ',', escapeFormulae: true }
  )
}

export function downloadCsv(name, csv) {
  const link = document.createElement('a')
  // The BOM makes Excel read it as UTF-8.
  link.href = URL.createObjectURL(new Blob(['﻿', csv], { type: 'text/csv;charset=utf-8' }))
  link.download = `${name}.csv`
  link.click()
  URL.revokeObjectURL(link.href)
}
