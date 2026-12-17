import { describe, expect, it } from 'vitest'
import { entryYears, searchEntries } from './search'

describe('searchEntries', () => {
  const entries = [
    { date: '2025-05-01', expenseType: 'Tagliando', comments: 'Officina Rossi' },
    { date: '2026-02-01', expenseType: 'Revisione', comments: 'Città' },
  ]
  const texts = (e) => [e.expenseType, e.comments]
  it('matches every word, ignoring case and accents', () => {
    expect(searchEntries(entries, 'tagl rossi', texts)).toHaveLength(1)
    expect(searchEntries(entries, 'citta', texts)[0].expenseType).toBe('Revisione')
    expect(searchEntries(entries, '', texts)).toHaveLength(2)
  })
  it('filters by year', () => {
    expect(searchEntries(entries, '', texts, 2025)).toHaveLength(1)
    expect(entryYears(entries)).toEqual([2026, 2025])
  })
})
