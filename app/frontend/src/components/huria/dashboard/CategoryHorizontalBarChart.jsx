import { useState } from 'react';
import { BarChart3, ArrowDownLeft, ArrowUpRight } from 'lucide-react';
import { Card, Badge } from '../../ui';
import { Empty } from '../../final/Presentation.jsx';
import { money, INCOME, EXPENSE } from '../../../lib/keuangan';
import { formatCompactRupiah } from '../../../utils/formatters';

const FILTER_OPTIONS = [
  { id: 'ALL', label: 'Semua' },
  { id: INCOME, label: 'Pemasukan' },
  { id: EXPENSE, label: 'Pengeluaran' },
];

export function CategoryHorizontalBarChart({ analysis, periodLabel }) {
  const [filterKind, setFilterKind] = useState('ALL');
  const [hoveredId, setHoveredId] = useState(null);

  const rows =
    filterKind === INCOME
      ? analysis.incomeRanked
      : filterKind === EXPENSE
      ? analysis.expenseRanked
      : analysis.combinedRanked;

  const hasData = rows.length > 0;
  const maxVal = Math.max(...rows.map((r) => r.value), 1);

  return (
    <Card className="rounded-2xl p-5 sm:p-6 flex flex-col justify-between">
      <div>
        <div className="flex flex-wrap items-start justify-between gap-3 mb-5">
          <div className="space-y-1">
            <div className="flex flex-wrap items-center gap-2.5">
              <h2 className="text-lg sm:text-xl font-extrabold text-ink tracking-tight">
                Perbandingan Kategori
              </h2>
              <Badge variant="primary">Horizontal Bar</Badge>
            </div>
            <p className="text-sm text-muted">
              Pemasukan bagian Huria &amp; pengeluaran per kategori pada {periodLabel}.
            </p>
          </div>

          <div className="inline-flex bg-canvas p-1 rounded-xl border border-line shrink-0">
            {FILTER_OPTIONS.map((opt) => (
              <button
                key={opt.id}
                type="button"
                onClick={() => setFilterKind(opt.id)}
                className={`px-3 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-colors ${
                  filterKind === opt.id ? 'bg-primary text-white shadow-xs' : 'text-muted hover:text-ink'
                }`}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>

        {/* Sorotan kategori terbesar */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5 mb-5">
          <div className="rounded-xl border border-line bg-canvas/70 p-3.5 flex items-start gap-3">
            <div className="w-9 h-9 rounded-lg bg-primary-50 text-primary flex items-center justify-center shrink-0">
              <ArrowDownLeft className="w-4 h-4" />
            </div>
            <div className="min-w-0">
              <div className="text-xs font-semibold text-muted">Pemasukan Terbesar</div>
              <div className="text-base font-extrabold text-ink truncate mt-0.5">
                {analysis.topIncome && analysis.totalIncome > 0 ? analysis.topIncome.name : 'Belum tersedia'}
              </div>
              <div className="text-sm text-primary font-bold tabular-nums">
                {analysis.topIncome && analysis.totalIncome > 0
                  ? `${money(analysis.topIncome.value)} (${analysis.topIncome.share.toFixed(1).replace('.', ',')}%)`
                  : 'Belum ada nominal'}
              </div>
            </div>
          </div>

          <div className="rounded-xl border border-line bg-canvas/70 p-3.5 flex items-start gap-3">
            <div className="w-9 h-9 rounded-lg bg-primary-50 text-primary flex items-center justify-center shrink-0">
              <ArrowUpRight className="w-4 h-4" />
            </div>
            <div className="min-w-0">
              <div className="text-xs font-semibold text-muted">Pengeluaran Terbesar</div>
              <div className="text-base font-extrabold text-ink truncate mt-0.5">
                {analysis.topExpense && analysis.totalExpense > 0 ? analysis.topExpense.name : 'Belum tersedia'}
              </div>
              <div className="text-sm font-bold tabular-nums" style={{ color: 'var(--color-chart-2)' }}>
                {analysis.topExpense && analysis.totalExpense > 0
                  ? `${money(analysis.topExpense.value)} (${analysis.topExpense.share.toFixed(1).replace('.', ',')}%)`
                  : 'Belum ada nominal'}
              </div>
            </div>
          </div>
        </div>

        {/* Legenda */}
        <div className="flex flex-wrap items-center gap-5 text-xs sm:text-sm mb-3.5">
          <div className="flex items-center gap-2">
            <span className="w-3 h-3 rounded-xs shrink-0" style={{ backgroundColor: 'var(--color-chart-1)' }} />
            <span className="text-muted font-medium">Pemasukan Huria</span>
          </div>
          <div className="flex items-center gap-2">
            <span className="w-3 h-3 rounded-xs shrink-0" style={{ backgroundColor: 'var(--color-chart-2)' }} />
            <span className="text-muted font-medium">Pengeluaran</span>
          </div>
        </div>

        {/* Horizontal Bars */}
        {!hasData ? (
          <Empty title="Belum ada data kategori pada periode ini">
            Perbandingan kategori muncul setelah laporan mingguan disimpan pada {periodLabel}.
          </Empty>
        ) : (
          <div className="space-y-2.5 max-h-[420px] overflow-y-auto pr-1">
            {rows.map((item) => {
              const isIncome = item.kind === INCOME;
              const barColor = isIncome ? 'var(--color-chart-1)' : 'var(--color-chart-2)';
              const widthPct = maxVal > 0 ? (item.value / maxVal) * 100 : 0;
              const isHovered = hoveredId === item.id;

              return (
                <div
                  key={item.id}
                  tabIndex={0}
                  onFocus={() => setHoveredId(item.id)}
                  onBlur={() => setHoveredId(null)}
                  onMouseEnter={() => setHoveredId(item.id)}
                  onMouseLeave={() => setHoveredId(null)}
                  className={`relative rounded-xl p-2.5 transition-colors ${isHovered ? 'bg-primary-50/75' : ''}`}
                >
                  <div className="flex items-center justify-between gap-2 text-sm mb-1.5">
                    <div className="flex items-center gap-2 min-w-0">
                      <span className="w-2.5 h-2.5 rounded-full shrink-0" style={{ backgroundColor: barColor }} />
                      <span className="font-semibold text-ink truncate" title={item.name}>
                        {item.name}
                      </span>
                      <span className="hidden sm:inline-block text-[11px] font-medium px-2 py-0.5 rounded-full bg-canvas border border-line text-muted shrink-0">
                        {isIncome ? 'Pemasukan' : 'Pengeluaran'}
                      </span>
                    </div>
                    <div className="text-right shrink-0 tabular-nums">
                      <span className="font-bold text-ink">{money(item.value)}</span>
                      <span className="text-xs text-muted ml-1.5">
                        ({item.share.toFixed(1).replace('.', ',')}%)
                      </span>
                    </div>
                  </div>

                  {isHovered && <div role="status" className="rounded-lg p-2 mb-2 text-xs text-white" style={{background:"#0f172a"}}><strong>{item.name}</strong><div>{item.group} · {periodLabel}</div><div>{money(item.value)} · {item.share.toFixed(1).replace(".", ",")}%</div></div>}
                  <div className="h-3.5 rounded-full bg-canvas overflow-hidden border border-line/60">
                    <div
                      className="h-full rounded-full transition-all duration-300"
                      style={{
                        width: `${item.value > 0 ? Math.max(2, widthPct) : 0}%`,
                        backgroundColor: barColor,
                        opacity: isHovered ? 1 : 0.88,
                      }}
                      title={`${item.name} (${item.group}): ${money(item.value)} · ${item.share.toFixed(1)}%`}
                    />
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>

      {/* Penjelasan singkat hasil perbandingan */}
      <div className="mt-5 pt-4 border-t border-line flex items-start gap-2.5 text-sm text-ink">
        <BarChart3 className="w-4 h-4 text-primary shrink-0 mt-1" />
        <p className="leading-relaxed">
          <strong className="text-primary">Kesimpulan: </strong>
          {analysis.summaryText} Total pemasukan Huria{' '}
          <strong>{formatCompactRupiah(analysis.totalIncome)}</strong> dan pengeluaran{' '}
          <strong>{formatCompactRupiah(analysis.totalExpense)}</strong>.
        </p>
      </div>
    </Card>
  );
}
