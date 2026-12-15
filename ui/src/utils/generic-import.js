// Turns parsed CSV rows (first row = headings) into fillups for
// POST /api/import/generic, following the column mapping the user chose.
//
// headingMap: { field: columnIndex | null }, `comments` is a list of column
// indexes and `totalAmount` -1 means "calculate quantity x price".
export function csvToFillups(
  fileData,
  headingMap,
  { invertFullTank = false, isFullTankString = false, filledValueString = '', notFilledValueString = '' } = {}
) {
  const fileHeadings = fileData[0]
  const usedFields = Object.keys(headingMap).filter((k) => headingMap[k] != null)

  const comments = (row) =>
    headingMap.comments.reduce((a, fi) => `${a}${fileHeadings[fi]}: ${row[fi]}\n`, '')

  const calculateTotal = (row) =>
    headingMap.totalAmount === -1
      ? row[headingMap.fuelQuantity] * row[headingMap.perUnitPrice]
      : row[headingMap.totalAmount]

  const fullTankFromString = (row) => {
    const value = String(row[headingMap.isTankFull]).toLowerCase()
    if (value === filledValueString.toLowerCase()) return true
    if (value === notFilledValueString.toLowerCase()) return false
    throw new Error(`Unknown tank value "${row[headingMap.isTankFull]}"`)
  }

  const data = []
  for (let r = 1; r < fileData.length; r++) {
    const row = fileData[r]
    const item = {}
    for (const k of usedFields) {
      const column = headingMap[k]
      if (k === 'comments') {
        item[k] = comments(row)
      } else if (k === 'totalAmount') {
        item[k] = calculateTotal(row)
      } else if (k === 'isTankFull') {
        if (isFullTankString) {
          item[k] = fullTankFromString(row)
        } else {
          item[k] = invertFullTank ? !row[column] : Boolean(row[column])
        }
      } else if (k === 'hasMissedFillup') {
        item[k] = Boolean(row[column])
      } else if (k === 'odoReading') {
        // A blank cell is a reading that was not noted.
        item[k] = row[column] === '' || row[column] == null ? 0 : row[column]
      } else if (k === 'date') {
        // Without a time, JavaScript would read the date as UTC.
        const day = /^\d{4}-\d{2}-\d{2}$/.test(row[column])
        item[k] = new Date(day ? `${row[column]}T00:00` : row[column]).toISOString()
      } else {
        item[k] = row[column]
      }
    }
    data.push(item)
  }
  return data
}
