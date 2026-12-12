import { Forecast } from '../../components/final/Forecast.jsx'
import { RangeTrend } from '../../components/final/RangeTrend.jsx'
import { ArrowUpRight, Building2, Download, Send, Users, Wallet } from 'lucide-react'
import { Button as OriginalButton } from '../../components/ui'
import { useFinal } from '../../context/FinalSession.jsx'
import { exportToCSV } from '../../utils/formatters.js'
import { SvgBoxPlotChart } from '../../components/charts/InteractiveCharts.jsx'
import { useState } from 'react'
import { PUSAT, qs } from '../../api/finalApi.js'
import {
  Heading,
  Panel,
  Field,
  Button,
  Metrics,
  DataTable,
  Load,
  useQuery,
  Notice,
} from '../../components/final/Shared.jsx'
import { useManagedScope, ScopeFilters } from '../../components/final/Directory.jsx'
import { Trend } from '../../components/final/Visuals.jsx'
import {
  dayWIB,
  cycleYear,
  money,
  percent,
  kpiChange,
  centralDatasetView,
  knownSum,
} from '../../lib/finalFinance.js'
export function DashboardPage() {
  const q = useQuery('/keuangan/hierarchy?scope=managed')
  return <Load query={q}>{(d) => <Body directory={d} />}</Load>
}
function Body({ directory }) {
  const { user } = useFinal()
  const today = dayWIB(),
    [mode, setMode] = useState('month'),
    [month, setMonth] = useState(() =>
      new Date(Date.UTC(Number(today.slice(0, 4)), Number(today.slice(5, 7)) - 2, 1)).toISOString().slice(0, 7),
    ),
    [year, setYear] = useState(today.slice(0, 4)),
    [cycle, setCycle] = useState(cycleYear(today))
  const scope = useManagedScope(directory)
  const period = mode === 'month' ? month : year
  const q = useQuery(PUSAT + '/dashboard', { period, endYear: cycle, ...scope.body }, scope.valid && !!period)
  return (
    <>
      <div className="flex flex-wrap items-center justify-between gap-4 w-full">
        <div>
          <div className="flex items-center gap-2 flex-wrap mb-1">
            <span className="text-xs font-bold text-muted tracking-wider uppercase">
              HKBP · Ikhtisar Keuangan {period.slice(0, 4)}
            </span>
          </div>
          <h1 className="text-2xl sm:text-3xl font-extrabold text-ink tracking-tight leading-tight">
            Selamat datang, {user?.nama || 'Pengurus Pusat HKBP'}
          </h1>
          <p className="text-xs sm:text-sm text-muted mt-1">
            Penerimaan administratif bagian Pusat, kelengkapan laporan dan target Huria.
          </p>
        </div>
        <OriginalButton
          variant="primary"
          size="md"
          className="rounded-full shadow-xs cursor-pointer"
          disabled={!q.data}
          onClick={() =>
            exportToCSV(
              q.data.accepted.periods.map((p) => ({
                periode: p.period,
                diterima_rp: p.value,
                dilaporkan_belum_diterima_rp: q.data.pending.periods.find((row) => row.period === p.period)?.value,
              })),
              'Ringkasan-Pusat-' + period + '.csv',
            )
          }
        >
          <Download className="w-4 h-4" />
          Ekspor Laporan (CSV)
        </OriginalButton>
      </div>
      <Panel title="Cakupan Dashboard">
        <Button secondary onClick={q.reload}>
          Muat ulang
        </Button>
        <details>
          <summary>Filter distrik, ressort dan Huria</summary>
          <ScopeFilters scope={scope} />
        </details>
        <div className="kf-filters">
          <Field label="Mode">
            <select value={mode} onChange={(e) => setMode(e.target.value)}>
              <option value="month">Bulanan</option>
              <option value="year">Tahunan</option>
            </select>
          </Field>
          {mode === 'month' ? (
            <Field label="Bulan">
              <input
                type="month"
                max={today.slice(0, 7)}
                value={month}
                onChange={(e) => e.target.value && setMonth(e.target.value)}
              />
            </Field>
          ) : (
            <Field label="Tahun">
              <select value={year} onChange={(e) => setYear(e.target.value)}>
                {Array.from({ length: Math.max(1, Number(today.slice(0, 4)) - 2022) }, (_, i) =>
                  String(2023 + i),
                ).map((y) => (
                  <option key={y}>{y}</option>
                ))}
              </select>
            </Field>
          )}
          <Field label="Siklus target (Des-Nov)">
            <select value={cycle} onChange={(e) => setCycle(Number(e.target.value))}>
              {[cycleYear(today) - 2, cycleYear(today) - 1, cycleYear(today), cycleYear(today) + 1].map((y) => (
                <option key={y} value={y}>
                  {y - 1} Des - {y} Nov
                </option>
              ))}
            </select>
          </Field>
        </div>
        {!scope.valid && <Notice error>Persempit cakupan menjadi maksimal 50 Huria.</Notice>}
      </Panel>
      {scope.valid && (
        <Load query={q}>
          {(d) => {
            const accepted = d.accepted,
              pending = d.pending,
              t = d.target
            const series = centralDatasetView(accepted).series
            return (
              <>
                <KartuPusat data={d} period={period} />
                <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 w-full">
                  <Panel className="lg:col-span-2" title="Penerimaan dan laporan pending">
                    <Metrics
                      items={[
                        {
                          label: 'Diterima aktif',
                          value: accepted.total.value,
                          detail: `${accepted.total.coverage.accepted}/${accepted.total.coverage.expected} minggu-Huria`,
                        },
                        {
                          label: 'Dilaporkan belum diterima',
                          value: pending.total.value,
                          detail: `${pending.total.coverage.pending} minggu-Huria pending`,
                        },
                      ]}
                    />
                    <Notice>
                      Penerimaan bukan bukti transfer bank. Data belum lengkap dan nominal target aktual parsial
                      tidak berarti pencapaian akhir.
                    </Notice>
                    <RangeTrend key={period} period={period} today={today} scope={scope.body} />
                  </Panel>
                  <Peringkat series={series} period={period} />
                </div>
                <Panel
                  title="Penerimaan per tahun kalender"
                  detail="Tahun berjalan mungkin parsial. Tahun tanpa penerimaan tidak diisi nol."
                >
                  <Trend
                    points={d.annual.map((p) => ({
                      period: p.period,
                      values: accepted.owners.map(
                        (o) =>
                          d.annualByHuria.find((x) => x.period === p.period && x.huriaId === o.huriaId)?.value ??
                          null,
                      ),
                    }))}
                    names={accepted.owners.map((o) => o.huriaName)}
                    bar
                  />
                </Panel>
                <Panel title="Kontribusi Huria">
                  <DataTable
                    headers={['Distrik', 'Ressort', 'Huria', 'Diterima tercatat', 'Pending tercatat']}
                    rows={accepted.owners.map((o) => [
                      o.districtName,
                      o.resortName,
                      o.huriaName,
                      money(knownSum(accepted.byHuria.filter((x) => x.huriaId === o.huriaId).map((x) => x.value))),
                      money(knownSum(pending.byHuria.filter((x) => x.huriaId === o.huriaId).map((x) => x.value))),
                    ])}
                  />
                </Panel>
                <Panel title="Distribusi penerimaan per Huria">
                  <SvgBoxPlotChart
                    data={accepted.observations.map((o) => ({
                      label: o.week,
                      [o.huriaId]: o.value,
                      __observations: { [o.huriaId]: 1 },
                    }))}
                    series={accepted.owners.map((o, i) => ({
                      key: o.huriaId,
                      label: o.huriaName,
                      color: 'var(--color-chart-' + ((i % 6) + 1) + ')',
                    }))}
                  />
                </Panel>
                <Panel title="Kelengkapan laporan per Huria">
                  <DataTable
                    headers={['Huria', ...accepted.periods.map((p) => p.period)]}
                    rows={accepted.owners.map((o) => [
                      o.huriaName,
                      ...accepted.periods.map((p) => {
                        const v = accepted.byHuria.find(
                          (x) => x.period === p.period && x.huriaId === o.huriaId,
                        )?.coverage
                        return v?.expected ? (
                          <span
                            title={v.reported + ' dari ' + v.expected + ' minggu tercatat'}
                            style={{
                              backgroundColor:
                                'rgba(28,105,169,' + (0.08 + (0.32 * v.reported) / v.expected) + ')',
                              padding: '4px 6px',
                            }}
                          >
                            {v.reported}/{v.expected}
                          </span>
                        ) : (
                          '—'
                        )
                      }),
                    ])}
                  />
                </Panel>
                <Metrics
                  items={[
                    {
                      label: 'Pencapaian target tercatat',
                      value: t.achievementPercent,
                      percent: true,
                      detail:
                        'Aktual ' +
                        money(t.actual) +
                        ' · ' +
                        t.ownersWithActual +
                        '/' +
                        t.ownersWithTarget +
                        ' Huria dengan target',
                    },
                  ]}
                />
                <Forecast owners={accepted.owners} />
                <Panel title="Temuan pelaporan">
                  <p>
                    {accepted.total.value == null
                      ? 'Belum ada penerimaan administratif aktif pada cakupan ini.'
                      : `Penerimaan aktif tercatat ${money(accepted.total.value)}.`}
                  </p>
                  <p>
                    Nominal dilaporkan tetapi belum diterima: {money(pending.total.value)}. Kelengkapan pelaporan{' '}
                    {percent(d.reportingPercent)}.
                  </p>
                  <p>
                    Pembanding: {d.calendarComparison}. Persentase pertumbuhan tidak tersedia bila cakupan tidak
                    lengkap atau tidak sebanding.
                  </p>
                </Panel>
              </>
            )
          }}
        </Load>
      )}
    </>
  )
}

function KartuPusat({ data, period }) {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 w-full">
      <div className="bg-primary text-white rounded-2xl p-5 shadow-sm flex flex-col justify-between relative overflow-hidden">
        <div className="flex items-center justify-between mb-3">
          <span className="text-xs text-white/80 font-medium">Penerimaan diterima</span>
          <div className="w-9 h-9 rounded-full bg-surface text-primary flex items-center justify-center shrink-0 shadow-2xs">
            <Wallet className="w-4 h-4" />
          </div>
        </div>
        <div>
          <div className="text-2xl font-extrabold tracking-tight leading-tight">
            {money(data.totalKpi.current)}
          </div>
          <div className="flex items-center gap-2 mt-2.5">
            <span className="inline-flex items-center gap-1 bg-accent text-primary text-xs font-bold px-2 py-0.5 rounded-full">
              <ArrowUpRight className="w-3 h-3" />
              {kpiChange(data.totalKpi)}
            </span>
            <span className="text-xs text-white/60">Periode {period}</span>
          </div>
        </div>
      </div>

      <div className="bg-surface border border-line rounded-2xl p-5 shadow-xs flex flex-col justify-between">
        <div className="flex items-center justify-between mb-3">
          <span className="text-xs text-muted font-medium">Rata-rata per Huria tercatat</span>
          <div className="w-9 h-9 rounded-full bg-indigo-50 text-indigo-600 flex items-center justify-center shrink-0">
            <Send className="w-4 h-4" />
          </div>
        </div>
        <div>
          <div className="text-2xl font-extrabold text-ink tracking-tight leading-tight">
            {money(data.averageKpi.current)}
          </div>
          <div className="flex items-center gap-2 mt-2.5">
            <span className="inline-flex items-center gap-1 bg-indigo-500/15 text-indigo-600 border border-indigo-500/30 text-xs font-bold px-2 py-0.5 rounded-full">
              <ArrowUpRight className="w-3 h-3" />
              {kpiChange(data.averageKpi)}
            </span>
            <span className="text-xs text-muted">{data.averageDenominator} Huria</span>
          </div>
        </div>
      </div>

      <div className="bg-surface border border-line rounded-2xl p-5 shadow-xs flex flex-col justify-between">
        <div className="flex items-center justify-between mb-3">
          <span className="text-xs text-muted font-medium">Kelengkapan pelaporan</span>
          <div className="w-9 h-9 rounded-full bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
            <Building2 className="w-4 h-4" />
          </div>
        </div>
        <div>
          <div className="text-2xl font-extrabold text-ink tracking-tight leading-tight">
            {percent(data.reportingPercent)}
          </div>
          <div className="flex items-center gap-2 mt-2.5">
            <span className="inline-flex items-center gap-1 bg-emerald-500/15 text-emerald-600 border border-emerald-500/30 text-xs font-bold px-2 py-0.5 rounded-full">
              <ArrowUpRight className="w-3 h-3" />
              {percent(data.previousReportingPercent)}
            </span>
            <span className="text-xs text-muted">Periode pembanding</span>
          </div>
        </div>
      </div>

      <div className="bg-surface border border-line rounded-2xl p-5 shadow-xs flex flex-col justify-between">
        <div className="flex items-center justify-between mb-3">
          <span className="text-xs text-muted font-medium">Target siklus terpilih</span>
          <div className="w-9 h-9 rounded-full bg-primary-50 text-primary flex items-center justify-center shrink-0">
            <Users className="w-4 h-4" />
          </div>
        </div>
        <div>
          <div className="text-2xl font-extrabold text-ink tracking-tight leading-tight">
            {money(data.target.target)}
          </div>
          <div className="flex items-center gap-2 mt-2.5">
            <span className="inline-flex items-center gap-1 bg-success/15 text-success border border-success/30 text-xs font-bold px-2 py-0.5 rounded-full">
              <ArrowUpRight className="w-3 h-3" />
              {kpiChange(data.targetKpi)}
            </span>
            <span className="text-xs text-muted">{data.target.ownersWithTarget} Huria</span>
          </div>
        </div>
      </div>
    </div>
  )
}

function Peringkat({ series, period }) {
  const categoryBreakdown = series
    .map((s) => ({ nama: s.name, total: knownSum(s.points.map((p) => p.value)) }))
    .filter((c) => c.total != null)
    .sort((a, b) => b.total - a.total)
  const maxCategoryVal = Math.max(1, ...categoryBreakdown.map((c) => c.total))
  return (
    <div className="bg-surface border border-line rounded-2xl p-5 sm:p-6 shadow-xs flex flex-col">
      <div className="mb-4">
        <h3 className="text-base font-bold text-ink">Peringkat Kategori Pemasukan</h3>
        <p className="text-xs text-muted mt-0.5">Bagian Pusat yang telah diterima pada {period}.</p>
      </div>

      <div className="flex flex-col gap-3.5 flex-1 justify-center">
        {categoryBreakdown.length === 0 ? (
          <div className="text-center text-xs text-muted py-8">Tidak ada data pemasukan</div>
        ) : (
          categoryBreakdown.slice(0, 6).map((cat, idx) => {
            const pct = Math.round((cat.total / maxCategoryVal) * 100)
            const barColors = [
              'var(--color-chart-1)',
              'var(--color-chart-2)',
              'var(--color-chart-3)',
              'var(--color-chart-4)',
              'var(--color-chart-5)',
              'var(--color-chart-6)',
            ]
            return (
              <div
                key={idx}
                className={`pb-3 ${
                  idx < Math.min(categoryBreakdown.length, 6) - 1 ? 'border-b border-canvas' : ''
                }`}
              >
                <div className="flex items-center justify-between mb-1.5">
                  <span className="text-xs font-semibold text-ink truncate pr-2">{cat.nama}</span>
                  <span className="text-xs font-bold text-primary shrink-0">{money(cat.total)}</span>
                </div>
                {/* Progress bar */}
                <div className="h-1.5 rounded-full bg-canvas overflow-hidden">
                  <div
                    className="h-full rounded-full transition-all duration-500"
                    style={{
                      width: `${pct}%`,
                      backgroundColor: barColors[idx % barColors.length],
                    }}
                  />
                </div>
              </div>
            )
          })
        )}
      </div>
    </div>
  )
}
