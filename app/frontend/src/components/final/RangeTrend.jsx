import { useState } from 'react'
import { PUSAT } from '../../api/finalApi.js'
import { useQuery, Load, Notice } from './Shared.jsx'
import { Trend } from './Visuals.jsx'
import { PeriodControls } from './PeriodControls.jsx'
import { changePeriod, chartMode, reportPoints } from '../../lib/pgPeriods.js'

function CentralSeries({ query }) {
  const a = useQuery(PUSAT + '/dataset', { ...query, status: 'accepted' })
  const p = useQuery(PUSAT + '/dataset', { ...query, status: 'pending' })
  return (
    <Load query={a}>
      {(accepted) => (
        <Load query={p}>
          {(pending) => {
            const pendingMap = new Map(pending.periods.map((row) => [row.period, row.value]))
            return (
              <Trend
                points={accepted.periods.map((row) => ({
                  period: row.period,
                  values: [row.value, pendingMap.get(row.period) ?? null],
                }))}
                names={['Diterima', 'Pending']}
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
