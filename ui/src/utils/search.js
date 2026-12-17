// Keeps the entries where every word of the query is found in one of the
// given texts (case and accents ignored), and whose date is in the year, if set.
const fold = (text) =>
  String(text ?? '')
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()

export function searchEntries(entries, query, texts, year = '') {
  const words = fold(query).split(/\s+/).filter(Boolean)
  return entries.filter((entry) => {
    if (year && String(new Date(entry.date).getFullYear()) !== String(year)) return false
    const haystack = fold(texts(entry).join(' '))
    return words.every((word) => haystack.includes(word))
  })
}

export function entryYears(entries) {
  return [...new Set(entries.map((e) => new Date(e.date).getFullYear()))].sort((a, b) => b - a)
}
