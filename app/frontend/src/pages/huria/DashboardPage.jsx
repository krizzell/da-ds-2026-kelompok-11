import { RangeTrend } from '../../components/final/RangeTrend.jsx'
import { useFinal } from '../../context/FinalSession.jsx'
import { ChartNoAxesCombined, Wallet, ArrowDownLeft, Landmark, ArrowUpRight, Target, BarChart3 } from 'lucide-react'
import { Card, Badge } from '../../components/ui/index.jsx'
import { SvgLineChart } from '../../components/charts/InteractiveCharts.jsx'
import { useState } from 'react'
import { HURIA, qs } from '../../api/finalApi.js'
import { KPI } from '../../components/final/Presentation.jsx'
import {
  Heading,
  Panel,
  DataTable,
  Field,
  Status,
  Button,
  Load,
  useQuery,
} from '../../components/final/Shared.jsx'
import { money, coverageText, list } from '../../lib/finalFinance.js'
import { Trend } from '../../components/final/Visuals.jsx'
import { CategoryHorizontalBarChart } from '../../components/huria/dashboard/CategoryHorizontalBarChart.jsx'
import { TransactionHistogramCard } from '../../components/huria/dashboard/TransactionHistogramCard.jsx'
import { InsightsAndStorytelling } from '../../components/huria/dashboard/InsightsAndStorytelling.jsx'
import {
  analyzeCategories,
  analyzeWeeklyTrend,
  analyzeTransactionHistogram,
  buildDashboardInsightsAndStory,
} from '../../components/huria/dashboard/dashboardEda.js'
import { monthLabel } from '../../lib/keuangan.js'
const kpiIcons = [Wallet, ArrowDownLeft, Landmark, ArrowUpRight, Target, BarChart3]
const labels = {
  cash: 'Uang Kas',
  gross: 'Total Pemasukan',
  local: 'Pemasukan Huria',
  central: 'Alokasi Pusat',
  expense: 'Pengeluaran',
}
export function DashboardPage() {
  const f = useQuery(HURIA + '/finance')
  return (
    <Load query={f}>
      {(state) =>
        state.finance.start.slice(0, 7) > state.today.slice(0, 7) ? (
          <Panel title="Periode onboarding belum dimulai">
            <p>
              Pencatatan mulai minggu {state.finance.start}. Saldo awal sudah tercatat; belum ada periode yang bisa
              dikelola.
            </p>
          </Panel>
        ) : (
          <HuriaDashboard state={state} onReload={f.reload} />
        )
      }
    </Load>
  )
}
function HuriaDashboard({ state, onReload }) {
  const { user } = useFinal()
  const [month, setMonth] = useState(
    () =>
      list(state.finance.reports)
        .map((r) => r.week)
        .sort()
        .at(-1)
        ?.slice(0, 7) || state.today.slice(0, 7),
  )
  const q = useQuery(qs(HURIA + '/dashboard', { month }))
  const a = useQuery(qs(HURIA + '/acceptance', { month }))
  return (
    <>
      {' '}
      <div className="rounded-2xl bg-primary text-white p-6 sm:p-8 relative overflow-hidden">
        <div className="flex items-center gap-3 text-xs font-semibold tracking-wider text-white/75 uppercase">
          <ChartNoAxesCombined className="w-4 h-4" />
          Ringkasan keuangan Huria
        </div>
        <h1 className="text-2xl sm:text-3xl font-extrabold mt-2 tracking-tight">Dashboard {user.namaHuria}</h1>
        <p className="text-sm text-white/75 mt-2 max-w-2xl">
          Pantau perkembangan kas, pemasukan, pengeluaran, analisis eksploratif, dan narasi kondisi keuangan
          gereja.
        </p>
      </div>
      <div className="flex items-end justify-between gap-4">
        <Field label="Bulan">
          <input
            type="month"
            min={state.finance.start.slice(0, 7)}
            max={state.today.slice(0, 7)}
            value={month}
            onChange={(e) => e.target.value && setMonth(e.target.value)}
          />
        </Field>
        <Button
          secondary
          onClick={() => {
            onReload()
            q.reload()
            a.reload()
          }}
        >
          Muat ulang
        </Button>
      </div>
      <Load query={q}>
        {(res) => {
          const d = res.dashboard,
            m = d.month
          return (
            <>
              <div className="kf-metrics">
                {d.kpi.map((k, i) => (
                  <KPI
                    key={k.key || i}
                    primary={i === 0}
                    icon={kpiIcons[i % kpiIcons.length]}
                    label={labels[k.key] || k.key}
                    value={money(k.current)}
                  />
                ))}
              </div>
              <Panel
                title="Kelengkapan laporan dan saldo"
                detail={`Pembanding: ${d.comparison === 'SAME_ELAPSED_WEEKS' ? 'jumlah minggu selesai sama' : d.comparison === 'FULL_MONTH' ? 'bulan penuh' : 'belum tersedia'}. Saldo kas tercatat bukan saldo bank.`}
              >
                <div className="kf-grid">
                  <div>
                    <b>Pemasukan</b>
                    <p>{coverageText(m.incomeCoverage)}</p>
                  </div>
                  <div>
                    <b>Pengeluaran</b>
                    <p>{coverageText(m.expenseCoverage)}</p>
                  </div>
                  <div>
                    <b>Anggaran pengeluaran</b>
                    <p>{money(m.budget)}</p>
                  </div>
                  <div>
                    <b>Cadangan periode</b>
                    <p>{money(m.remainingReserve)}</p>
                  </div>
                </div>
                <Load query={a}>
                  {(s) => (
                    <p>
                      Status penerimaan Pusat: <Status value={s.acceptance.status} />{' '}
                      {s.acceptance.acceptedAt && <small>{s.acceptance.acceptedAt}</small>}
                    </p>
                  )}
                </Load>
              </Panel>
              <OriginalTrend state={state} weeks={m.weeks} month={month} />
              <Panel title="Rincian mingguan">
                <DataTable
                  headers={[
                    'Minggu',
                    'Pemasukan',
                    'Pengeluaran',
                    'Bruto',
                    'Huria',
                    'Pusat',
                    'Pengeluaran',
                    'Kas tercatat',
                  ]}
                  rows={list(m.weeks).map((w) => [
                    w.week.id,
                    <Status value={w.incomeStatus} />,
                    <Status value={w.expenseStatus} />,
                    money(w.gross),
                    money(w.local),
                    money(w.central),
                    money(w.expense),
                    money(w.recordedCash),
                  ])}
                />
              </Panel>
              <Panel title="Temuan berdasarkan laporan tercatat">
                <p>
                  {m.incomeCoverage.reported === 0
                    ? 'Belum ada laporan pemasukan; distribusi dan tren tidak dapat disimpulkan.'
                    : `Pemasukan tercatat ${money(m.gross)} pada ${m.incomeCoverage.reported} minggu. Bagian Huria ${money(m.local)} dan bagian Pusat ${money(m.central)}.`}
                </p>
                <p>
                  {m.expenseCoverage.reported === 0
                    ? 'Belum ada laporan pengeluaran.'
                    : `Pengeluaran tercatat ${money(m.expense)}. Anggaran ${money(m.budget)}; cadangan periode ${money(m.remainingReserve)}.`}
                </p>
                <p>
                  {m.incomeCoverage.reported !== m.incomeCoverage.expected ||
                  m.expenseCoverage.reported !== m.expenseCoverage.expected
                    ? 'Data belum lengkap: jangan menafsirkan periode kosong sebagai nol.'
                    : 'Cakupan minggu selesai lengkap untuk periode ini.'}
                </p>
              </Panel>
              <DashboardEDA state={state} res={res} month={month} />
            </>
          )
        }}
      </Load>
    </>
  )
}
function DashboardEDA({ state, res, month }) {
  // A single authorized aggregate snapshot supplies leaf amounts. Never combine
  // category observations from an older version with current KPI values.
  if (state.finance.version !== res.version || state.today !== res.today)
    return (
      <Panel title="Analisis kategori">
        <p>Versi data berubah. Gunakan Refresh Data untuk menyelaraskan snapshot.</p>
      </Panel>
    )
  const m = res.dashboard.month,
    reports = list(state.finance.reports),
    cats = new Map()
  for (const report of reports.filter((r) => r.week.slice(0, 7) === month))
    for (const row of list(report.rows)) {
      const key = JSON.stringify([report.kind, row.categoryId, row.name])
      const old = cats.get(key) || {
        category: { id: key, name: row.name, group: row.group, kind: report.kind },
        actual: 0,
      }
      old.actual += report.kind === 'PEMASUKAN' ? row.local : row.amount
      cats.set(key, old)
    }
  const categories = analyzeCategories([...cats.values()]),
    weekly = analyzeWeeklyTrend(list(m.weeks).map((w) => ({ ...w, cash: w.recordedCash }))),
    histogram = analyzeTransactionHistogram(reports, month),
    label = monthLabel(month)
  const summary = {
    gross: m.gross,
    local: m.local,
    central: m.central,
    expense: m.expense,
    cash: res.dashboard.kpi.find((k) => k.key === 'cash')?.current,
    reportedExpense: m.expenseCoverage.reported,
    dueMissing:
      Math.max(0, m.incomeCoverage.expected - m.incomeCoverage.reported) +
      Math.max(0, m.expenseCoverage.expected - m.expenseCoverage.reported),
  }
  // Comparisons use the server KPI comparability guard, not adjacent nonempty months.
  const story = buildDashboardInsightsAndStory({
    month,
    summary,
    weeklyAnalysis: weekly,
    monthlyAnalysis: null,
    categoryAnalysis: categories,
    histogramAnalysis: histogram,
  })
  return (
    <>
      <div className="grid grid-cols-1 xl:grid-cols-2 gap-6">
        <CategoryHorizontalBarChart analysis={categories} periodLabel={label} />
        <TransactionHistogramCard reports={reports} month={month} periodLabel={label} />
      </div>
      <InsightsAndStorytelling edaResult={story} periodLabel={label} />
    </>
  )
}

function OriginalTrend({ state, weeks, month }) {
  const [activeScope, setChartScope] = useState('weekly'),
    periodTitle = monthLabel(month)
  const first = state.finance.start.slice(0, 7),
    months = []
  const sums = new Map()
  for (const r of state.finance.reports) {
    const m = r.week.slice(0, 7),
      v = sums.get(m) || { local: null, expense: null }
    const key = r.kind === 'PEMASUKAN' ? 'local' : 'expense'
    v[key] = (v[key] ?? 0) + r.rows.reduce((a, x) => a + (key === 'local' ? x.local : x.amount), 0)
    sums.set(m, v)
  }
  for (
    let date = new Date(first + '-01T00:00:00Z');
    date.toISOString().slice(0, 7) <= month;
    date.setUTCMonth(date.getUTCMonth() + 1)
  ) {
    const m = date.toISOString().slice(0, 7)
    months.push({ label: m, ...(sums.get(m) || { local: null, expense: null }) })
  }
  const activeLineData =
    activeScope === 'monthly'
      ? months
      : weeks.map((w) => ({ label: w.week.id, local: w.local, expense: w.expense }))
  const series = [
    { key: 'local', label: 'Pemasukan Huria', color: 'var(--color-chart-1)' },
    { key: 'expense', label: 'Pengeluaran', color: 'var(--color-chart-2)' },
  ]
  return (
    <Card className="rounded-2xl p-5 sm:p-6">
      <div className="flex flex-wrap gap-3 justify-between items-start mb-5">
        <div className="space-y-1">
          <div className="flex flex-wrap items-center gap-2.5">
            <h2 className="text-lg sm:text-xl font-extrabold text-ink tracking-tight">
              {activeScope === 'custom'
                ? 'Tren Keuangan Pilihan'
                : activeScope === 'monthly'
                  ? `Tren Keuangan Antarbulan (s/d ${periodTitle})`
                  : 'Tren Keuangan Mingguan'}
            </h2>
            <Badge variant="primary">Line Chart</Badge>
          </div>
          <p className="text-sm text-muted">
            {activeScope === 'monthly'
              ? 'Perbandingan total pemasukan bagian Huria dan pengeluaran per bulan dan tahun · berdasarkan laporan tercatat'
              : 'Perbandingan pemasukan bagian Huria dan pengeluaran · berdasarkan laporan tercatat'}
          </p>
        </div>

        {months.length > 0 && (
          <div className="inline-flex flex-wrap bg-canvas p-1 rounded-xl border border-line shrink-0">
            <button
              type="button"
              onClick={() => setChartScope('weekly')}
              className={`px-3.5 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-colors ${
                activeScope === 'weekly' ? 'bg-primary text-white shadow-xs' : 'text-muted hover:text-ink'
              }`}
            >
              Mingguan ({periodTitle})
            </button>
            <button
              type="button"
              onClick={() => setChartScope('monthly')}
              className={`px-3.5 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-colors ${
                activeScope === 'monthly' ? 'bg-primary text-white shadow-xs' : 'text-muted hover:text-ink'
              }`}
            >
              Antarbulan ({months.length} bln)
            </button>
            <button
              type="button"
              onClick={() => setChartScope('custom')}
              className={
                'px-3.5 py-1.5 rounded-lg text-xs font-semibold ' +
                (activeScope === 'custom' ? 'bg-primary text-white' : 'text-muted')
              }
            >
              Pilih rentang
            </button>
          </div>
        )}
      </div>

      {activeScope === 'custom' ? (
        <RangeTrend key={month} period={month} today={state.today} finance={state.finance} />
      ) : activeLineData.some((r) => r.local != null || r.expense != null) ? (
        activeLineData.every((r) => r.local != null && r.expense != null) ? (
          <SvgLineChart data={activeLineData} series={series} height={280} />
        ) : (
          <Trend
            points={activeLineData.map((r) => ({ period: r.label, values: [r.local, r.expense] }))}
            names={['Pemasukan Huria', 'Pengeluaran']}
          />
        )
      ) : (
        <div className="text-muted p-6">
          Tren muncul setelah laporan mingguan disimpan. Data yang belum dilaporkan tidak dihitung sebagai nol.
        </div>
      )}
    </Card>
  )
}
