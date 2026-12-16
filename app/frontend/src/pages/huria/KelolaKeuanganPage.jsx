import { ArrowDownLeft, ArrowUpRight, ChevronRight } from 'lucide-react'
import { Card } from '../../components/ui/index.jsx'
import { kindLabel } from '../../lib/keuangan.js'
import { useState } from 'react'
import { HURIA, qs } from '../../api/finalApi.js'
import { useFinal } from '../../context/FinalSession.jsx'
import {
  Heading,
  Panel,
  Button,
  Field,
  DataTable,
  Load,
  useQuery,
  useAction,
  ActionResult,
  Balance,
  Status,
  Notice,
  RowDetails,
} from '../../components/final/Shared.jsx'
import { FinanceEditor } from '../../components/final/FinanceEditor.jsx'
import { lastEndedSunday, sundays, INCOME, EXPENSE, money, knownSum, statusText } from '../../lib/finalFinance.js'
export function KelolaKeuanganPage({ path, onNavigate, reminder }) {
  const q = useQuery(HURIA + '/finance')
  return (
    <>
      <Heading
        title="Kelola Keuangan"
        detail="Pencatatan mingguan Senin-Minggu WIB, mulai Senin berikutnya. Toleransi ketepatan H+3."
      />
      <Load query={q}>
        {(s) =>
          path === '/keuangan' ? (
            <FinanceHome state={s} onNavigate={onNavigate} />
          ) : s.finance.start.slice(0, 7) > s.today.slice(0, 7) ? (
            <Panel title="Periode onboarding belum dimulai">
              <p>
                Pencatatan mulai minggu {s.finance.start}. Saldo awal sudah tercatat; belum ada periode yang bisa
                dikelola.
              </p>
            </Panel>
          ) : (
            <FinanceBody
              key={`${path}:${reminder?.month || ''}:${reminder?.week || ''}`}
              state={s}
              path={path}
              onNavigate={onNavigate}
              reminder={reminder}
              reload={(v) => (v?.finance ? q.replace(v) : q.reload())}
            />
          )
        }
      </Load>
    </>
  )
}
function FinanceBody({ state, reload, path, onNavigate, reminder }) {
  const { api } = useFinal(),
    a = useAction(),
    f = state.finance
  const [month, setMonth] = useState(() => {
      const d = lastEndedSunday(state.today)
      return reminder?.month >= f.start.slice(0, 7) && reminder.month <= state.today.slice(0, 7)
        ? reminder.month
        : (d < f.start ? state.today : d).slice(0, 7)
    }),
    [weekChoice, setWeek] = useState(reminder?.week || ''),
    [editing, setEditing] = useState(!!reminder?.week),
    [kind, setKind] = useState(path?.endsWith('/pengeluaran') ? EXPENSE : INCOME),
    [reason, setReason] = useState('')
  const weeks = sundays(month).filter((w) => w >= f.start && w < state.today),
    week = weeks.includes(weekChoice) ? weekChoice : weeks.at(-1) || ''
  const acc = useQuery(qs(HURIA + '/acceptance', { month }))
  const dash = useQuery(qs(HURIA + '/dashboard', { month }))
  const closed = f.closed.includes(month)
  const locked =
    kind === INCOME && (!acc.data || acc.data.version !== f.version || acc.data.acceptance.status === 'ACCEPTED')
  const validClose =
    month < state.today.slice(0, 7) &&
    weeks.length > 0 &&
    weeks.every((w) => [INCOME, EXPENSE].every((k) => f.reports.some((r) => r.week === w && r.kind === k)))
  async function close() {
    await a.run(async () => {
      const v = await api(HURIA + '/commands/' + (closed ? 'reopen' : 'close'), {
        body: { version: f.version, month, ...(closed ? { reason: reason.trim() } : {}) },
      })
      reload(v)
      acc.reload()
      dash.reload()
    })
  }
  return (
    <>
      <Balance balance={state.balance} />
      <Button secondary onClick={() => onNavigate('/keuangan')}>
        ← Kelola Keuangan
      </Button>
      <Panel title="Periode pencatatan">
        <div className="kf-filters">
          <Field label="Bulan">
            <input
              type="month"
              min={f.start.slice(0, 7)}
              max={state.today.slice(0, 7)}
              value={month}
              onChange={(e) => {
                if (e.target.value) {
                  setMonth(e.target.value)
                  setWeek('')
                  setEditing(false)
                }
              }}
            />
          </Field>
        </div>
        <Load query={acc}>
          {(x) => (
            <p>
              Status penerimaan Pusat: <Status value={x.acceptance.status} />
            </p>
          )}
        </Load>
        <Notice>
          {closed
            ? 'Bulan lokal sudah ditutup.'
            : 'Satu batch per jenis per minggu. Laporan nol harus disimpan secara eksplisit.'}
        </Notice>
      </Panel>
      <Panel title={'Daftar laporan ' + kindLabel(kind).toLowerCase() + ' mingguan'}>
        <Load query={dash}>
          {(x) => (
            <DataTable
              headers={['Minggu', 'Mulai', 'Tenggat H+3', 'Status', 'Nominal', 'Aksi']}
              rows={x.dashboard.month.weeks.map((w) => {
                const exists = f.reports.some((r) => r.kind === kind && r.week === w.week.id)
                return [
                  w.week.id,
                  w.week.start,
                  w.week.deadline,
                  kind === INCOME ? <IncomeStatus value={w.incomeStatus} /> : <Status value={w.expenseStatus} />,
                  money(kind === INCOME ? w.gross : w.expense),
                  <Button
                    secondary
                    disabled={!w.elapsed}
                    onClick={() => {
                      setWeek(w.week.id)
                      setEditing(true)
                    }}
                  >
                    {exists ? 'Lihat / koreksi' : 'Input mingguan'}
                  </Button>,
                ]
              })}
            />
          )}
        </Load>
      </Panel>
      {editing && week && (
        <FinanceEditor
          key={`${f.version}:${week}:${kind}`}
          state={state}
          period={week}
          kind={kind}
          locked={locked}
          reload={(v) => {
            reload(v)
            acc.reload()
            dash.reload()
            setEditing(false)
          }}
        />
      )}
      <Panel
        title="Penutupan bulan lokal"
        detail="Penutupan mengakhiri pencadangan bulan terkait; berbeda dengan penerimaan Pusat."
      >
        {closed && (
          <Field label="Alasan membuka kembali">
            <textarea value={reason} onChange={(e) => setReason(e.target.value)} maxLength={500} />
          </Field>
        )}
        <Button disabled={a.busy || (closed ? !reason.trim() : !validClose)} onClick={close}>
          {closed ? 'Buka kembali bulan' : 'Tutup bulan'}
        </Button>
        <ActionResult action={a} />
      </Panel>
      <History key={f.version} version={f.version} />
    </>
  )
}
function History({ version }) {
  const [cursor, setCursor] = useState(''),
    [snapshot, setSnapshot] = useState(version)
  const q = useQuery(qs(HURIA + '/history', { limit: 50, beforeVersion: cursor }))
  const s = useQuery(
    qs(HURIA + '/history/version', { version: snapshot }),
    undefined,
    Number.isSafeInteger(snapshot) && snapshot > 0,
  )
  return (
    <Panel title="Histori revisi" detail="Snapshot historis read-only; tidak dapat menimpa data aktif.">
      <Load query={q}>
        {(h) => (
          <>
            <DataTable
              headers={['Versi', 'Aksi', 'Sumber', 'Waktu', 'Alasan', 'Detail']}
              rows={h.events.map((e) => [
                e.version,
                e.action,
                e.source,
                e.at,
                e.reason || e.reference,
                <Button secondary onClick={() => setSnapshot(e.version)}>
                  Buka versi
                </Button>,
              ])}
              empty="Belum ada perubahan sejak versi awal."
            />
            <div className="kf-actions">
              <Button secondary onClick={() => setCursor('')}>
                Terbaru
              </Button>
              <Button secondary disabled={!h.nextBeforeVersion} onClick={() => setCursor(h.nextBeforeVersion)}>
                Lebih lama
              </Button>
            </div>
            <p className="kf-muted">
              Versi dapat dibaca: {h.oldestVersion}-{h.version}.{' '}
              {h.olderHistoryRetained ? 'Histori lama tetap disimpan.' : ''}
            </p>
            <Field label="Pilih nomor versi">
              <input
                type="number"
                min={h.oldestVersion}
                max={h.version}
                value={snapshot}
                onChange={(e) => setSnapshot(Number(e.target.value))}
              />
            </Field>
          </>
        )}
      </Load>
      <Load query={s}>
        {(v) => (
          <>
            <b>
              Snapshot versi {v.snapshotVersion} (aktif: {v.version})
            </b>
            <Balance balance={v.balance} />
            <DataTable
              headers={['Minggu', 'Jenis', 'Nominal bruto/aktual', 'Rincian']}
              rows={v.finance.reports.map((r) => [
                r.week,
                r.kind,
                money(knownSum(r.rows.map((x) => x.amount))),
                <details>
                  <summary>Rincian</summary>
                  <RowDetails rows={r.rows} kind={r.kind} />
                </details>,
              ])}
            />
            <p>
              {v.finance.categories.length} kategori - {v.finance.plans.length} anggaran -{' '}
              {v.finance.closed.length} bulan ditutup
            </p>
          </>
        )}
      </Load>
    </Panel>
  )
}

function IncomeStatus({ value }) {
  const displayValue = value === 'JATUH_TEMPO' ? 'TEPAT_WAKTU' : value
  const tone =
    displayValue === 'TERLAMBAT_BELUM_LAPOR'
      ? 'kf-status-income-danger'
      : displayValue === 'TEPAT_WAKTU'
        ? 'kf-status-ok'
        : displayValue === 'SEDANG_BERJALAN'
          ? 'kf-status-income-warning'
          : ''
  return <span className={`kf-status ${tone}`.trim()}>{statusText(displayValue)}</span>
}

function FinanceHome({ state, onNavigate }) {
  return (
    <>
      <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
        {[
          {
            kind: INCOME,
            icon: ArrowDownLeft,
            path: 'pemasukan',
            desc: 'Catat persembahan, iuran dan penerimaan Huria. Pemasukan biasa dibagi 45% / 55%. Fasilitas sepenuhnya untuk Huria.',
          },
          {
            kind: EXPENSE,
            icon: ArrowUpRight,
            path: 'pengeluaran',
            desc: 'Catat biaya operasional, kegiatan dan kebutuhan gereja. Pengeluaran mengurangi uang kas.',
          },
        ].map((x) => (
          <button
            key={x.kind}
            onClick={() => onNavigate(`/keuangan/${x.path}`)}
            className="text-left bg-surface border border-line rounded-2xl p-6 hover:border-primary hover:shadow-md transition-all cursor-pointer"
          >
            <x.icon className="w-10 h-10 rounded-xl bg-primary-50 p-2 text-primary mb-4" />
            <h2 className="text-xl font-extrabold">{kindLabel(x.kind)}</h2>
            <p className="text-sm text-muted mt-2 min-h-12">{x.desc}</p>
            <div className="flex items-center justify-between border-t border-line pt-4 mt-5 text-primary font-semibold text-sm">
              Kelola {kindLabel(x.kind).toLowerCase()}
              <ChevronRight className="w-4 h-4" />
            </div>
          </button>
        ))}
      </div>
      <Card>
        <p className="text-xs text-muted">Uang kas sekarang</p>
        <p className="text-2xl font-bold">{money(state.balance.cash)}</p>
        <p className="text-xs text-muted mt-1">Rincian pencadangan tersedia di Anggaran.</p>
      </Card>
    </>
  )
}
