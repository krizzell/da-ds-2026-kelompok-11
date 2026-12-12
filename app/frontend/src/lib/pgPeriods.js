import { addDays } from './finalFinance.js'

export function calendarEdge(value, mode, edge, min, max) {
  if (!value) return ''
  const year = Number(value.slice(0, 4)),
    month = Number(value.slice(5, 7))
  let date = value
  if (mode === 'year') date = value.slice(0, 4) + (edge === 'from' ? '-01-01' : '-12-31')
  if (mode === 'month')
    date =
      edge === 'from' ? value.slice(0, 7) + '-01' : new Date(Date.UTC(year, month, 0)).toISOString().slice(0, 10)
  return date < min ? min : date > max ? max : date
}

export function changePeriod(q, mode, min, max) {
  return { mode, from: calendarEdge(q.from, mode, 'from', min, max), to: calendarEdge(q.to, mode, 'to', min, max) }
}

// Range precision and point spacing are independent. A single month or year
// defaults to its Sundays, a wider range to one point per chosen unit.
export function chartMode({ mode, from, to }, resolution = 'auto') {
  if (mode === 'week') return 'week'
  if (resolution === 'week' || resolution === 'month' || resolution === 'year') return resolution
  const length = mode === 'year' ? 4 : 7
  return from.slice(0, length) === to.slice(0, length) ? 'week' : mode
}

export function reportPoints(reports, from, to, mode) {
  const buckets = new Map()
  const key = (week) => week.slice(0, mode === 'year' ? 4 : mode === 'month' ? 7 : 10)
  if (!from || !to || from > to) return []
  const first = addDays(from, (7 - new Date(from + 'T00:00:00Z').getUTCDay()) % 7)
  for (let d = first; d <= to; d = addDays(d, 7)) buckets.set(key(d), [null, null])
  for (const r of reports) {
    if (r.week < from || r.week > to) continue
    const values = buckets.get(key(r.week)),
      i = r.kind === 'PEMASUKAN' ? 0 : 1
    if (values) values[i] = (values[i] ?? 0) + r.rows.reduce((sum, row) => sum + (i ? row.amount : row.local), 0)
  }
  return [...buckets].map(([period, values]) => ({ period, values }))
}
