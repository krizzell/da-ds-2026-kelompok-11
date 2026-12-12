import { calendarEdge, changePeriod, chartMode } from '../../lib/pgPeriods.js'
const modes = { week: 'Mingguan', month: 'Bulanan', year: 'Tahunan' }
const units = { week: 'tanggal', month: 'bulan', year: 'tahun' }
export function PeriodControls({ filters, update, min, max, resolution, setResolution, label = 'Mode periode' }) {
  const { mode } = filters
  const size = mode === 'week' ? 10 : mode === 'month' ? 7 : 4
  const first = Number(min.slice(0, 4)),
    last = Number(max.slice(0, 4))
  const choices = Object.entries(modes).map(([id, title]) => (
    <option key={id} value={id}>
      {title}
    </option>
  ))
  return (
    <>
      <label className="kf-field">
        {label}
        <select
          value={mode}
          onChange={(e) => {
            setResolution?.('auto')
            update(changePeriod(filters, e.target.value, min, max))
          }}
        >
          {choices}
        </select>
      </label>
      {['from', 'to'].map((edge) => {
        const attr = {
          value: filters[edge].slice(0, size),
          onChange: (e) => update({ [edge]: calendarEdge(e.target.value, mode, edge, min, max) }),
        }
        return (
          <label className="kf-field" key={edge}>
            {edge === 'from' ? 'Dari' : 'Sampai'} {units[mode]}
            {mode === 'year' ? (
              <select {...attr}>
                {Array.from({ length: last - first + 1 }, (_, i) => (
                  <option key={i}>{first + i}</option>
                ))}
              </select>
            ) : (
              <input
                type={mode === 'month' ? 'month' : 'date'}
                min={min.slice(0, size)}
                max={max.slice(0, size)}
                {...attr}
              />
            )}
          </label>
        )
      })}
      {setResolution && mode !== 'week' && (
        <label className="kf-field">
          Rincian grafik
          <select value={resolution} onChange={(e) => setResolution(e.target.value)}>
            <option value="auto">Otomatis · {modes[chartMode(filters)]}</option>
            <option value="week">Mingguan</option>
            <option value="month">Bulanan</option>
            {mode === 'year' && <option value="year">Tahunan</option>}
          </select>
        </label>
      )}
    </>
  )
}
