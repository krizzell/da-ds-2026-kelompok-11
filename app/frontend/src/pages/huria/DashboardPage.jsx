import { useState, useMemo } from 'react';
import {
  Wallet,
  ArrowDownLeft,
  ArrowUpRight,
  Landmark,
  Church,
  ChartNoAxesCombined,
  TrendingUp,
  TrendingDown,
  Minus,
  CalendarRange,
} from 'lucide-react';
import { useAuth } from '../../context/AuthContext';
import { useKeuangan, useMonth } from '../../context/KeuanganContext';
import { Button, Card, Badge } from '../../components/ui';
import { SvgLineChart } from '../../components/charts/InteractiveCharts';
import { Empty, Loading, Problem, PeriodHeader, KPI } from '../../components/huria/keuangan/Shared';
import { money, percent, sumKnown, dateLabel, monthLabel, INCOME, EXPENSE } from '../../lib/keuangan';
import {
  analyzeWeeklyTrend,
  analyzeMonthlyHistory,
  analyzeCategories,
  analyzeTransactionHistogram,
  buildDashboardInsightsAndStory,
} from '../../components/huria/dashboard/dashboardEda';
import { CategoryHorizontalBarChart } from '../../components/huria/dashboard/CategoryHorizontalBarChart';
import { TransactionHistogramCard } from '../../components/huria/dashboard/TransactionHistogramCard';
import { InsightsAndStorytelling } from '../../components/huria/dashboard/InsightsAndStorytelling';

const series = [
  { key: 'local', label: 'Pemasukan Huria (45%)', color: 'var(--color-chart-1)' },
  { key: 'expense', label: 'Pengeluaran', color: 'var(--color-chart-2)' },
];

function TrendIndicator({ trend }) {
  if (!trend || trend.status === 'insufficient') {
    return (
      <span className="inline-flex items-center gap-1.5 text-sm font-semibold text-muted">
        <Minus className="w-4 h-4" />
        {trend?.label || 'Data belum cukup'}
      </span>
    );
  }
  const pctText =
    trend.pct != null
      ? ` (${trend.pct > 0 ? '+' : ''}${trend.pct.toLocaleString('id-ID', { maximumFractionDigits: 1 })}%)`
      : '';
  if (trend.status === 'up') {
    return (
      <span className="inline-flex items-center gap-1.5 text-sm sm:text-base font-extrabold text-success tabular-nums">
        <TrendingUp className="w-4 h-4 shrink-0" />
        Naik {money(trend.delta)}
        {pctText}
      </span>
    );
  }
  if (trend.status === 'down') {
    return (
      <span className="inline-flex items-center gap-1.5 text-sm sm:text-base font-extrabold text-danger tabular-nums">
        <TrendingDown className="w-4 h-4 shrink-0" />
        Turun {money(Math.abs(trend.delta))}
        {pctText}
      </span>
    );
  }
  return (
    <span className="inline-flex items-center gap-1.5 text-sm sm:text-base font-extrabold text-primary tabular-nums">
      <Minus className="w-4 h-4 shrink-0" />
      Stabil ({money(trend.currVal)})
    </span>
  );
}

export function DashboardPage({ onNavigate }) {
  const { user } = useAuth();
  const { data, month } = useKeuangan();
  const { value, error, loading, retry } = useMonth(month);
  const [chartScope, setChartScope] = useState('weekly');
  const s = value?.summary;

  const periodTitle = monthLabel(month);
  const reports = useMemo(() => data?.finance?.reports || [], [data?.finance?.reports]);

  const trend = useMemo(
    () =>
      s?.weeks.map((w) => ({
        label: `M${w.week.number} · ${dateLabel(w.week.id)}`,
        local: w.local,
        expense: w.expense,
      })) || [],
    [s]
  );

  const weeklyAnalysis = useMemo(() => analyzeWeeklyTrend(s?.weeks || []), [s]);
  const monthlyAnalysis = useMemo(() => analyzeMonthlyHistory(reports, month), [reports, month]);
  const categoryAnalysis = useMemo(() => analyzeCategories(s?.categories || []), [s]);
  const histogramAnalysis = useMemo(
    () => analyzeTransactionHistogram(reports, month, 'ALL'),
    [reports, month]
  );

  const edaResult = useMemo(
    () =>
      buildDashboardInsightsAndStory({
        month,
        summary: s,
        weeklyAnalysis,
        monthlyAnalysis,
        categoryAnalysis,
        histogramAnalysis,
      }),
    [month, s, weeklyAnalysis, monthlyAnalysis, categoryAnalysis, histogramAnalysis]
  );

  const activeScope = chartScope === 'monthly' && monthlyAnalysis.hasMultipleMonths ? 'monthly' : 'weekly';
  const activeLineAnalysis = activeScope === 'monthly' ? monthlyAnalysis : weeklyAnalysis;
  const activeLineData =
    activeScope === 'monthly'
      ? monthlyAnalysis.months.map((m) => ({
          label: m.label,
          local: m.local,
          expense: m.expense,
        }))
      : trend;

  const planStats = (kind) => {
    const rows = s.categories.filter((r) => r.category.kind === kind && r.target != null);
    const target = sumKnown(rows.map((r) => r.target));
    const actual = sumKnown(rows.map((r) => r.actual));
    return target > 0 && actual != null ? (actual / target) * 100 : null;
  };

  return (
    <>
      <div className="rounded-2xl bg-primary text-white p-6 sm:p-8 relative overflow-hidden">
        <div className="flex items-center gap-3 text-xs font-semibold tracking-wider text-white/75 uppercase">
          <ChartNoAxesCombined className="w-4 h-4" />
          Ringkasan keuangan Huria
        </div>
        <h1 className="text-2xl sm:text-3xl font-extrabold mt-2 tracking-tight">
          Dashboard {user.namaHuria}
        </h1>
        <p className="text-sm text-white/75 mt-2 max-w-2xl">
          Pantau perkembangan kas, pemasukan, pengeluaran, analisis eksploratif, dan narasi kondisi keuangan gereja.
        </p>
      </div>

      <PeriodHeader closed={s?.closed} />

      <Problem error={error} retry={retry} />
      {loading && <Loading />}

      {s && (
        <>
          <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-5 gap-4">
            <KPI
              primary
              label="Uang Kas"
              value={money(s.cash)}
              icon={Wallet}
              note="Saldo akhir periode · sesuai laporan tercatat"
            />
            <KPI
              label="Total Pemasukan"
              value={money(s.gross)}
              icon={ArrowDownLeft}
              note={s.gross == null ? 'Belum dilaporkan' : 'Sebelum pembagian 45% / 55%'}
            />
            <KPI label="Pemasukan Huria (45%)" value={money(s.local)} icon={Church} />
            <KPI label="Alokasi Pusat (55%)" value={money(s.central)} icon={Landmark} note="Bukan bukti pembayaran" />
            <KPI label="Pengeluaran" value={money(s.expense)} icon={ArrowUpRight} />
          </div>

          {/* 1. Penyempurnaan Line Chart */}
          <Card className="rounded-2xl p-5 sm:p-6">
            <div className="flex flex-wrap gap-3 justify-between items-start mb-5">
              <div className="space-y-1">
                <div className="flex flex-wrap items-center gap-2.5">
                  <h2 className="text-lg sm:text-xl font-extrabold text-ink tracking-tight">
                    {activeScope === 'monthly'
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

              {monthlyAnalysis.hasMultipleMonths && (
                <div className="inline-flex bg-canvas p-1 rounded-xl border border-line shrink-0">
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
                    Antarbulan ({monthlyAnalysis.months.length} bln)
                  </button>
                </div>
              )}
            </div>

            {activeLineData.some((r) => r.local != null || r.expense != null) ? (
              <SvgLineChart data={activeLineData} series={series} height={280} />
            ) : (
              <Empty title="Belum ada laporan bulan ini">
                Tren muncul setelah laporan mingguan disimpan. Data yang belum dilaporkan tidak dihitung sebagai nol.
              </Empty>
            )}

            {/* Analisis Otomatis Line Chart */}
            <div className="mt-5 pt-5 border-t border-line space-y-4">
              <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-3.5">
                <div className="rounded-xl border border-line bg-canvas/70 p-3.5">
                  <div className="text-xs font-semibold text-muted">Pemasukan Tertinggi &amp; Terendah</div>
                  {activeLineAnalysis.incomeStats.highest ? (
                    <div className="mt-1.5 space-y-1 text-sm">
                      <div className="text-ink">
                        Tertinggi: <strong>{activeLineAnalysis.incomeStats.highest.fullLabel}</strong> ·{' '}
                        <span className="font-extrabold text-primary tabular-nums">
                          {money(activeLineAnalysis.incomeStats.highest.value)}
                        </span>
                      </div>
                      <div className="text-xs text-muted tabular-nums">
                        Terendah: <strong>{activeLineAnalysis.incomeStats.lowest.fullLabel}</strong> ·{' '}
                        {money(activeLineAnalysis.incomeStats.lowest.value)}
                      </div>
                    </div>
                  ) : (
                    <div className="text-sm text-muted mt-1.5">Belum ada laporan pemasukan</div>
                  )}
                </div>

                <div className="rounded-xl border border-line bg-canvas/70 p-3.5">
                  <div className="text-xs font-semibold text-muted">Pengeluaran Tertinggi &amp; Terendah</div>
                  {activeLineAnalysis.expenseStats.highest ? (
                    <div className="mt-1.5 space-y-1 text-sm">
                      <div className="text-ink">
                        Tertinggi: <strong>{activeLineAnalysis.expenseStats.highest.fullLabel}</strong> ·{' '}
                        <span className="font-extrabold tabular-nums" style={{ color: 'var(--color-chart-2)' }}>
                          {money(activeLineAnalysis.expenseStats.highest.value)}
                        </span>
                      </div>
                      <div className="text-xs text-muted tabular-nums">
                        Terendah: <strong>{activeLineAnalysis.expenseStats.lowest.fullLabel}</strong> ·{' '}
                        {money(activeLineAnalysis.expenseStats.lowest.value)}
                      </div>
                    </div>
                  ) : (
                    <div className="text-sm text-muted mt-1.5">Belum ada laporan pengeluaran</div>
                  )}
                </div>

                <div className="rounded-xl border border-line bg-canvas/70 p-3.5">
                  <div className="text-xs font-semibold text-muted">
                    {activeScope === 'monthly' ? 'Tren Pemasukan Bulanan' : 'Tren Pemasukan Mingguan'}
                  </div>
                  <div className="mt-1.5">
                    <TrendIndicator trend={activeLineAnalysis.incomeTrend} />
                  </div>
                  {activeLineAnalysis.incomeTrend.fromLabel && activeLineAnalysis.incomeTrend.toLabel && (
                    <div className="text-xs text-muted mt-1">
                      {activeLineAnalysis.incomeTrend.fromLabel} → {activeLineAnalysis.incomeTrend.toLabel}
                    </div>
                  )}
                </div>

                <div className="rounded-xl border border-line bg-canvas/70 p-3.5">
                  <div className="text-xs font-semibold text-muted">
                    {activeScope === 'monthly' ? 'Tren Pengeluaran Bulanan' : 'Tren Pengeluaran Mingguan'}
                  </div>
                  <div className="mt-1.5">
                    <TrendIndicator trend={activeLineAnalysis.expenseTrend} />
                  </div>
                  {activeLineAnalysis.expenseTrend.fromLabel && activeLineAnalysis.expenseTrend.toLabel && (
                    <div className="text-xs text-muted mt-1">
                      {activeLineAnalysis.expenseTrend.fromLabel} → {activeLineAnalysis.expenseTrend.toLabel}
                    </div>
                  )}
                </div>
              </div>

              {/* Ringkasan Data Storytelling di bawah Line Chart */}
              <div className="rounded-xl border border-primary-100 bg-primary-50/45 p-4 text-sm text-ink leading-relaxed">
                <strong className="text-primary">
                  Ringkasan Tren ({activeScope === 'monthly' ? `s/d ${periodTitle}` : periodTitle}):{' '}
                </strong>
                {activeLineAnalysis.story}
              </div>

              {/* Analisis Lintas Bulan (menggunakan pengelompokan Bulan + Tahun) */}
              {monthlyAnalysis.hasMultipleIncomeMonths && monthlyAnalysis.incomeExtremes && (
                <div className="rounded-xl border border-line bg-canvas/60 p-4 flex flex-wrap items-start justify-between gap-3 text-sm">
                  <div className="flex items-start gap-3">
                    <CalendarRange className="w-4 h-4 text-primary shrink-0 mt-1" />
                    <div className="space-y-1">
                      <div className="font-bold text-ink">
                        Perbandingan Bulanan (Bulan &amp; Tahun s/d {periodTitle})
                      </div>
                      <p className="text-muted leading-relaxed">
                        Dari {monthlyAnalysis.incomeExtremes.count} bulan terlapor, pemasukan Huria{' '}
                        <strong className="text-ink">tertinggi</strong> pada{' '}
                        <strong className="text-primary">{monthlyAnalysis.incomeExtremes.highest.fullLabel}</strong>{' '}
                        ({money(monthlyAnalysis.incomeExtremes.highest.value)}) dan{' '}
                        <strong className="text-ink">terendah</strong> pada{' '}
                        <strong className="text-ink">{monthlyAnalysis.incomeExtremes.lowest.fullLabel}</strong>{' '}
                        ({money(monthlyAnalysis.incomeExtremes.lowest.value)}).
                        {monthlyAnalysis.currentVsPrev?.incomeDelta != null && (
                          <>
                            {' '}
                            Dibanding {monthlyAnalysis.currentVsPrev.prevMonth}, bulan ini{' '}
                            {monthlyAnalysis.currentVsPrev.incomeDelta > 0
                              ? `naik ${money(monthlyAnalysis.currentVsPrev.incomeDelta)}`
                              : monthlyAnalysis.currentVsPrev.incomeDelta < 0
                              ? `turun ${money(Math.abs(monthlyAnalysis.currentVsPrev.incomeDelta))}`
                              : 'stabil'}
                            .
                          </>
                        )}
                      </p>
                    </div>
                  </div>
                </div>
              )}
            </div>
          </Card>

          {/* 2 & 3. Horizontal Bar Chart & Histogram */}
          <div className="grid grid-cols-1 xl:grid-cols-2 gap-6">
            <CategoryHorizontalBarChart analysis={categoryAnalysis} periodLabel={periodTitle} />
            <TransactionHistogramCard reports={reports} month={month} periodLabel={periodTitle} />
          </div>

          {/* 4 & 5. Insight / Hasil Analisis & Data Storytelling Otomatis */}
          <InsightsAndStorytelling edaResult={edaResult} periodLabel={periodTitle} />

          {/* Fitur Dashboard yang sudah ada: Status Pelaporan & Anggaran */}
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            <Card className="rounded-2xl p-5 sm:p-6">
              <h2 className="text-lg sm:text-xl font-extrabold text-ink mb-4">Status Pelaporan</h2>
              <div className="grid grid-cols-2 gap-4">
                {[
                  ['Pemasukan', s.reportedIncome],
                  ['Pengeluaran', s.reportedExpense],
                ].map(([label, n]) => (
                  <div key={label}>
                    <p className="text-sm text-muted">{label}</p>
                    <p className="text-2xl font-extrabold text-ink mt-0.5 tabular-nums">
                      {n} / {s.expected}
                    </p>
                    <div className="h-2.5 bg-canvas rounded-full mt-2 overflow-hidden">
                      <div
                        className="h-full bg-primary rounded-full"
                        style={{ width: `${s.expected ? (n / s.expected) * 100 : 0}%` }}
                      />
                    </div>
                  </div>
                ))}
              </div>
              <p className="text-sm text-muted mt-4">
                {s.dueMissing} laporan periode berakhir belum dibuat. Jumlah minggu termasuk minggu mendatang.
              </p>
              <Button variant="outline" className="mt-4" onClick={() => onNavigate('/keuangan')}>
                Kelola laporan
              </Button>
            </Card>
            <Card className="rounded-2xl p-5 sm:p-6">
              <h2 className="text-lg sm:text-xl font-extrabold text-ink mb-4">Anggaran &amp; Target</h2>
              {[
                ['Pencapaian target', planStats(INCOME)],
                ['Penggunaan anggaran', planStats(EXPENSE)],
              ].map(([label, n]) => (
                <div key={label} className="mb-4">
                  <div className="flex justify-between text-sm">
                    <span className="font-medium text-ink">{label}</span>
                    <b className="text-base tabular-nums">{percent(n)}</b>
                  </div>
                  <div className="h-2.5 bg-canvas rounded-full overflow-hidden mt-2">
                    <div
                      className="h-full bg-success"
                      style={{ width: `${Math.min(100, n ?? 0)}%` }}
                    />
                  </div>
                </div>
              ))}
              <Button variant="outline" onClick={() => onNavigate('/anggaran')}>
                Lihat rincian anggaran
              </Button>
            </Card>
          </div>
        </>
      )}
    </>
  );
}
