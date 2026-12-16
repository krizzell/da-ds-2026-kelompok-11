import { useState } from 'react'
import { PUSAT } from '../../api/finalApi.js'
import { useQuery, Load, Notice, Field } from './Shared.jsx'
import { Trend } from './Visuals.jsx'
import { PeriodControls } from './PeriodControls.jsx'
import { calendarEdge, changePeriod, chartMode, reportPoints } from '../../lib/pgPeriods.js'

function CentralSeries({ query, fit = false }) {
  const a = useQuery(PUSAT + '/dataset', { ...query, status: 'accepted' })
  const p = useQuery(PUSAT + '/dataset', { ...query, status: 'pending' })
  return (
    <Load query={a}>
      {(accepted) => (
        <Load query={p}>
          {(pending) => {
            const pendingMap = new Map(pending.periods.map((row) => [row.period, row.value]))
            if (fit) {
              const owners = accepted.owners
              const index = rows => new Map(rows.map(r => [JSON.stringify([r.period, r.huriaId]), r.value]))
              const ai = index(accepted.byHuria), pi = index(pending.byHuria)
              const periods = [...new Set([...accepted.periods, ...pending.periods].map(r => r.period))].sort()
              return <Trend fit names={owners.map(o => o.huriaName)} perOwnerStatus points={periods.map(period => {
                const statuses = owners.map(o => { const key = JSON.stringify([period, o.huriaId]); return [ai.get(key) ?? null, pi.get(key) ?? null] })
                return {period, statuses, values: statuses.map(([a,p]) => a == null && p == null ? null : (a ?? 0) + (p ?? 0))}
              })} />
            }
            return (
              <Trend
                points={accepted.periods.map((row) => ({
                  period: row.period,
                  values: [row.value, pendingMap.get(row.period) ?? null],
                }))}
                names={['Diterima', 'Pending']}
                fit={fit}
                combinedStatus={fit}
              />
            )
          }}
        </Load>
      )}
    </Load>
  )
}

export function RangeTrend({ period, today, scope, finance }) {
  const min = finance?.start || '2023-01-01',
    max = today
  const [q, set] = useState(() =>
    changePeriod({ from: period, to: period }, period.length === 4 ? 'year' : 'month', min, max),
  )
  const [resolution, setResolution] = useState('auto')
  const mode = chartMode(q, resolution)
  return (
    <section className="space-y-3" aria-label="Tren berdasarkan rentang">
      <p className="text-xs text-muted">
        Rentang ini hanya mengatur grafik tren. Kartu ringkasan mengikuti periode dashboard.
      </p>
      <div className="kf-filters">
        <PeriodControls
          filters={q}
          update={(patch) => set((old) => ({ ...old, ...patch }))}
          min={min}
          max={max}
          resolution={resolution}
          setResolution={setResolution}
        />
      </div>
      {!q.from || !q.to || q.from > q.to ? (
        <Notice error>Periksa urutan awal dan akhir periode.</Notice>
      ) : finance ? (
        <Trend
          points={reportPoints(finance.reports, q.from, q.to, mode)}
          names={['Pemasukan Huria', 'Pengeluaran']}
        />
      ) : (
        <CentralSeries query={{ ...scope, ...q, mode, categoryMode: 'group' }} />
      )}
    </section>
  )
}

// Pusat uses the dashboard period as the sole date-range source.
export function DashboardPeriodTrend({ period, today, scope }) {
  const [resolution, setResolution] = useState('auto')
  const precision = period.length === 4 ? 'year' : 'month'
  const [from, setFrom] = useState(period), [to, setTo] = useState(period)
  const q = {mode: precision, from: calendarEdge(from, precision, 'from', '2023-01-01', today), to: calendarEdge(to, precision, 'to', '2023-01-01', today)}
  const rangeInput = (value, setter) => precision === 'month' ? <input type="month" min="2023-01" max={today.slice(0,7)} value={value} onChange={e => setter(e.target.value)} /> : <select value={value} onChange={e => setter(e.target.value)}>{Array.from({length: Number(today.slice(0,4))-2022}, (_,i) => String(2023+i)).map(y => <option key={y}>{y}</option>)}</select>
  const mode = resolution === 'auto' ? (q.mode === 'year' ? 'month' : 'week') : resolution
  return (
    <section className="space-y-3 min-w-0 w-full" aria-label="Tren periode dashboard">
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <Field label={precision === 'year' ? 'Dari tahun' : 'Dari bulan'}>{rangeInput(from, setFrom)}</Field>
        <Field label={precision === 'year' ? 'Sampai tahun' : 'Sampai bulan'}>{rangeInput(to, setTo)}</Field>
      </div>
      <Field label="Rincian grafik">
        <select value={resolution} onChange={(e) => setResolution(e.target.value)}>
          <option value="auto">Otomatis · {q.mode === 'year' ? 'Bulanan' : 'Mingguan'}</option>
          <option value="week">Mingguan</option>
          <option value="month">Bulanan</option>
          {q.mode === 'year' && <option value="year">Tahunan</option>}
        </select>
      </Field>
      <p className="text-xs text-muted">Setiap warna mewakili satu Huria. Garis utuh: diterima; putus-putus: pending; titik-titik: sebagian pending. Nominal adalah total dilaporkan.</p>
      {!from || !to || from > to ? <Notice error>Periksa urutan rentang periode.</Notice> : <CentralSeries query={{ ...scope, ...q, mode, categoryMode: 'group' }} fit />}
    </section>
  )
}
