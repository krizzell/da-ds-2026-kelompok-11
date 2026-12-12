import { it, expect } from 'vitest'
import { changePeriod, chartMode, reportPoints } from './pgPeriods.js'
const range = (from, to, mode) => changePeriod({ from, to }, mode, '2023-01-01', '2026-12-12')
it('includes the last leap day', () => expect(range('2024-02', '2024-02', 'month').to).toBe('2024-02-29'))
it('caps this year in WIB and expands both year edges', () =>
  expect(range('2024-02-04', '2026-11-01', 'year')).toEqual({
    mode: 'year',
    from: '2024-01-01',
    to: '2026-12-12',
  }))
it('shows Sundays within a single month or year', () => {
  for (const mode of ['month', 'year']) expect(chartMode(range('2026-11-01', '2026-11-29', mode))).toBe('week')
})
it('can compare months and switch to weekly detail', () => {
  const r = range('2025-12', '2026-01', 'month')
  expect(chartMode(r)).toBe('month')
  expect(chartMode(r, 'week')).toBe('week')
})
it('keeps missing weeks distinct from a zero and sums local shares only', () => {
  const r = [
    {
      week: '2026-11-01',
      kind: 'PEMASUKAN',
      rows: [
        { amount: 100, local: 45 },
        { amount: 20, local: 20 },
      ],
    },
    { week: '2026-11-08', kind: 'PENGELUARAN', rows: [{ amount: 0 }] },
  ]
  expect(reportPoints(r, '2026-11-01', '2026-11-30', 'week').map((p) => p.values)).toEqual([
    [65, null],
    [null, 0],
    [null, null],
    [null, null],
    [null, null],
  ])
  expect(reportPoints(r, '2026-11-01', '2026-11-30', 'month')[0].values).toEqual([65, 0])
})
