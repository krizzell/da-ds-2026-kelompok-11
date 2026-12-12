import { useState } from 'react'
import { HURIA } from '../../api/finalApi.js'
import { useFinal } from '../../context/FinalSession.jsx'
import {
  Heading,
  Panel,
  Button,
  Load,
  useQuery,
  useAction,
  ActionResult,
  DataTable,
  Notice,
} from '../../components/final/Shared.jsx'
import { CategoryEditor } from './KelolaKategoriPage.jsx'
import { money, list, lastEndedSunday, addDays } from '../../lib/finalFinance.js'
export function FasilitasGerejaPage() {
  const q = useQuery(HURIA + '/finance')
  return (
    <>
      <Heading title="Fasilitas Gereja" detail="Modul opsional penerimaan fasilitas; 100% bagian Huria." />
      <Load query={q}>{(s) => <Facility key={s.finance.version} state={s} reload={q.reload} />}</Load>
    </>
  )
}
function Facility({ state, reload }) {
  const { api } = useFinal(),
    a = useAction()
  const f = state.finance,
    previous = lastEndedSunday(state.today)
  const latest = f.facilityPeriods.at(-1)
  const floor = f.facilityPeriods.filter((p) => p.until).at(-1)?.until || f.start
  const open = state.facilityActive ? latest?.from : null
  const options = []
  for (let day = state.currentWeek; day >= floor; day = addDays(day, -7)) {
    if (f.closed.includes(day.slice(0, 7))) break
    if (!open || day < open) options.push(day)
  }
  const [week, setWeek] = useState(options.includes(previous) ? previous : options[0])
  function toggle(enabled) {
    a.run(async () => {
      await api(HURIA + '/commands/facility-toggle', {
        body: { version: f.version, enabled, ...(enabled ? { week } : {}) },
      })
      reload()
    })
  }
  return (
    <>
      <Panel title={open ? 'Modul aktif' : 'Modul nonaktif'}>
        <Notice>
          {open ? 'Berlaku mulai ' + open + '. ' : ''}Pilih Minggu yang mencakup laporan di Kelola Keuangan. Nilai
          yang sudah disimpan hanya berubah setelah koreksi. Bulan tertutup atau diterima Pusat tetap terkunci.
        </Notice>
        <div className="kf-filters">
          {week && (
            <label className="kf-field">
              Mulai berlaku
              <select value={week} onChange={(e) => setWeek(e.target.value)}>
                {options.map((d) => (
                  <option key={d} value={d}>
                    {d}
                    {d === previous
                      ? ' · minggu terakhir selesai'
                      : d === state.currentWeek
                        ? ' · minggu berjalan'
                        : ''}
                  </option>
                ))}
              </select>
            </label>
          )}
          {week && (
            <Button disabled={a.busy} onClick={() => toggle(true)}>
              {open ? 'Majukan tanggal mulai' : 'Aktifkan fasilitas'}
            </Button>
          )}
          {open && (
            <Button secondary disabled={a.busy} onClick={() => toggle(false)}>
              Nonaktifkan fasilitas
            </Button>
          )}
        </div>
        <ActionResult action={a} />
        <DataTable
          headers={['Mulai', 'Sampai (eksklusif)']}
          rows={state.finance.facilityPeriods.map((p) => [p.from, p.until || 'Aktif'])}
        />
      </Panel>
      <CategoryEditor state={state} reload={reload} facility />
      <Panel title="Histori penerimaan fasilitas">
        <DataTable
          headers={['Minggu', 'Kategori', 'Bagian Huria', 'Bagian Pusat']}
          rows={state.finance.reports.flatMap((r) =>
            list(r.rows)
              .filter((x) => x.facility)
              .map((x) => [r.week, x.name, money(x.local), money(x.central)]),
          )}
        />
      </Panel>
    </>
  )
}
