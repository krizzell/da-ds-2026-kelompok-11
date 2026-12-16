import { Forecast } from '../../components/final/Forecast.jsx'
import { DashboardPeriodTrend } from '../../components/final/RangeTrend.jsx'
import { ArrowDownRight, ArrowUpRight, Minus, Building2, Download, RefreshCw, Send, Users, Wallet } from 'lucide-react'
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
  const [filtersOpen, setFiltersOpen] = useState(false)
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
        <div className="flex flex-col items-end gap-2">
          <OriginalButton
            type="button"
            variant="outline"
            size="sm"
            className="rounded-full"
            aria-label="Muat ulang dashboard"
            title="Muat ulang dashboard"
            aria-busy={q.loading}
            disabled={!scope.valid || !period || q.loading}
            onClick={q.reload}
          >
            <RefreshCw className={`w-4 h-4 ${q.loading ? 'animate-spin' : ''}`} aria-hidden="true" />
          </OriginalButton>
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
      </div>
      {scope.valid && !q.loading && !q.error && q.data && (
        <KartuPusat data={q.data} period={period} />
      )}
      <div className="flex items-center gap-3 flex-wrap">
        <OriginalButton variant="outline" type="button" aria-expanded={filtersOpen} aria-controls="pusat-scope" onClick={() => setFiltersOpen(v => !v)}>{filtersOpen ? "Tutup filter" : "Buka filter"} · Cakupan Dashboard</OriginalButton>
        <span className="text-xs text-muted">{scope.selected.length} Huria terpilih · {period}</span>
      </div>
      <div className={`grid grid-cols-1 gap-5 items-start w-full ${filtersOpen ? "lg:grid-cols-10" : ""}`}>
        <aside id="pusat-scope" className={filtersOpen ? "min-w-0 lg:col-span-3" : "hidden"}>
          <Panel title="Cakupan Dashboard">
            <ScopeFilters scope={scope} />
            <div className="flex flex-col gap-3">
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
        </aside>
        <div className={`min-w-0 flex flex-col gap-5 ${filtersOpen ? "lg:col-span-7" : ""}`}>
          {scope.valid && (
            <Load query={q}>
              {(d) => {
                const accepted = d.accepted,
                  pending = d.pending,
                  t = d.target
                const series = centralDatasetView(accepted).series
                return (
                  <>
                    <div className={`grid grid-cols-1 gap-5 items-start min-w-0 ${filtersOpen ? "2xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]" : "xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]"}`}>
                      <Panel className="w-full min-w-0" title="Penerimaan dan laporan pending">
                          <div className="min-w-0">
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
                          </div>
                        <div className="w-full min-w-0 border-t border-line pt-4 mt-4">
                          <DashboardPeriodTrend key={period} period={period} today={today} scope={scope.body} />
                        </div>
                      </Panel>
                      <Panel className="w-full min-w-0">
                        <Peringkat series={series} period={period} />
                      </Panel>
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
                        fit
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
        </div>
      </div>
    </>
  )
}

function KpiDelta({ kpi }) {
  const difference = kpi?.difference
  if (difference == null || !Number.isFinite(difference)) return null
  const sign = difference > 0 ? '+' : difference < 0 ? '-' : ''
  const absolute = Math.abs(difference)
  const unit = absolute >= 1e9 ? [1e9, ' M'] : absolute >= 1e6 ? [1e6, ' jt'] : absolute >= 1e3 ? [1e3, ' rb'] : [1, '']
  const nominal = sign + (absolute / unit[0]).toLocaleString('id-ID', { maximumFractionDigits: 2 }) + unit[1]
  const Icon = difference > 0 ? ArrowUpRight : difference < 0 ? ArrowDownRight : Minus
  const color = difference > 0 ? 'bg-emerald-100 text-emerald-800' : difference < 0 ? 'bg-red-100 text-red-800' : 'bg-slate-100 text-slate-700'
  const comparison = Number.isFinite(kpi.percent) ? ` (${percent(Math.abs(kpi.percent))})` : ''
  return (
    <span className={`inline-flex items-center gap-1 text-xs font-bold px-2 py-0.5 rounded-full ${color}`}
      title={`${sign}${money(absolute)} vs pembanding${kpi.status === 'ZERO_BASE' ? ' (basis nol)' : ''}`}>
      <Icon className="w-3 h-3 shrink-0" aria-hidden="true" />
      {nominal}{comparison}
    </span>
  )
}

function KartuPusat({ data, period }) {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4 w-full min-w-0">
      <div className="bg-primary text-white rounded-2xl p-5 shadow-sm flex flex-col justify-between relative overflow-hidden">
        <div className="flex items-center justify-between mb-3">
          <span className="text-xs text-white/80 font-medium">Pemasukan Pusat</span>
          <div className="w-9 h-9 rounded-full bg-surface text-primary flex items-center justify-center shrink-0 shadow-2xs">
            <Wallet className="w-4 h-4" />
          </div>
        </div>
        <div>
          <div className="text-2xl font-extrabold tracking-tight leading-tight">
            {money(data.totalKpi.current)}
          </div>
          <div className="flex flex-wrap items-center gap-2 mt-2.5">
            <KpiDelta kpi={data.totalKpi} />
            <span className="text-xs text-white/60">Periode {period}</span>
          </div>
        </div>
      </div>

      <div className="bg-surface border border-line rounded-2xl p-5 shadow-xs flex flex-col justify-between">
        <div className="flex items-center justify-between mb-3">
          <span className="text-xs text-muted font-medium" title="Rata-rata bagian Pusat yang diterima per Huria tercatat">Rata-rata pemasukan Huria</span>
          <div className="w-9 h-9 rounded-full bg-indigo-50 text-indigo-600 flex items-center justify-center shrink-0">
            <Send className="w-4 h-4" />
          </div>
        </div>
        <div>
          <div className="text-2xl font-extrabold text-ink tracking-tight leading-tight">
            {money(data.averageKpi.current)}
          </div>
          <div className="flex flex-wrap items-center gap-2 mt-2.5">
            <KpiDelta kpi={data.averageKpi} />
            <span className="text-xs text-muted">{data.averageDenominator} Huria tercatat</span>
          </div>
        </div>
      </div>

      <div className="bg-surface border border-line rounded-2xl p-5 shadow-xs flex flex-col justify-between">
        <div className="flex items-center justify-between mb-3">
          <span className="text-xs text-muted font-medium">Kelengkapan pelaporan Huria</span>
          <div className="w-9 h-9 rounded-full bg-emerald-50 text-emerald-600 flex items-center justify-center shrink-0">
            <Building2 className="w-4 h-4" />
          </div>
        </div>
        <div>
          <div className="text-2xl font-extrabold text-ink tracking-tight leading-tight">
            {percent(data.reportingPercent)}
          </div>

        </div>
      </div>

      <div className="bg-surface border border-line rounded-2xl p-5 shadow-xs flex flex-col justify-between">
        <div className="flex items-center justify-between mb-3">
          <span className="text-xs text-muted font-medium">Total target Huria terdaftar</span>
          <div className="w-9 h-9 rounded-full bg-primary-50 text-primary flex items-center justify-center shrink-0">
            <Users className="w-4 h-4" />
          </div>
        </div>
        <div>
          <div className="text-2xl font-extrabold text-ink tracking-tight leading-tight">
            {money(data.target.target)}
          </div>
          <div className="flex flex-wrap items-center gap-2 mt-2.5">
            <KpiDelta kpi={data.targetKpi} />
            <span className="text-xs text-muted">{data.target.ownersWithTarget}/{data.accepted.owners.length} Huria memiliki target</span>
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
  const totalCategory = knownSum(categoryBreakdown.map(c => c.total))
  const maxCategoryVal = Math.max(1, ...categoryBreakdown.map((c) => c.total))
  return (
    <div className="flex flex-col w-full min-w-0">
      <div className="mb-4">
        <h3 className="text-base font-bold text-ink">Peringkat Kategori Pemasukan</h3>
        <p className="text-xs text-muted mt-0.5">Bagian Pusat yang telah diterima pada {period}.</p>
      </div>

      <div className="grid grid-cols-1 gap-y-3.5 min-w-0">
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
                tabIndex={0}
                className="group relative min-w-0 pb-3 border-b border-canvas rounded-lg hover:bg-canvas focus:bg-canvas"
              >
                <div className="flex items-center justify-between mb-1.5">
                  <span className="text-xs font-semibold text-ink truncate pr-2">{cat.nama}</span>
                  <span className="text-xs font-bold text-primary shrink-0">{money(cat.total)}</span>
                </div>
                <div role="tooltip" className="hidden group-hover:block group-focus:block absolute right-0 top-full z-20 rounded-lg shadow-lg p-3 text-xs text-white pointer-events-none" style={{background:"#0f172a",maxWidth:"100%"}}>
                  <strong>{cat.nama}</strong><div>{period} · {money(cat.total)}</div><div>Kontribusi: {totalCategory > 0 ? percent(100 * cat.total / totalCategory) : "—"}</div>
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
