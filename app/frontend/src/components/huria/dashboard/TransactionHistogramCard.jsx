import { useState, useMemo } from 'react';
import { Activity } from 'lucide-react';
import { Card, Badge } from '../../ui';
import { Empty } from '../../final/Presentation.jsx';
import { money, INCOME, EXPENSE } from '../../../lib/keuangan';
import { formatCompactRupiah } from '../../../utils/formatters';
import { analyzeTransactionHistogram } from './dashboardEda';

const FILTER_OPTIONS = [
  { id: 'ALL', label: 'Semua' },
  { id: INCOME, label: 'Pemasukan' },
  { id: EXPENSE, label: 'Pengeluaran' },
];

export function TransactionHistogramCard({ reports, month, periodLabel }) {
  const [filterKind, setFilterKind] = useState('ALL');
  const [hoveredBin, setHoveredBin] = useState(null);

  const hist = useMemo(
    () => analyzeTransactionHistogram(reports, month, filterKind),
    [reports, month, filterKind]
  );

  const width = 680;
  const height = 265;
  const chartHeight = height - 58;
  const bins = hist.bins || [];
  const binCount = bins.length;
  const maxFreq = Math.max(...bins.map((b) => b.totalCount), 1);
  const spacing = binCount > 0 ? (width - 84) / binCount : 1;
  const barWidth = Math.max(28, Math.min(88, spacing - 16));

  return (
    <Card className="rounded-2xl p-5 sm:p-6 flex flex-col justify-between">
      <div>
        <div className="flex flex-wrap items-start justify-between gap-3 mb-5">
          <div className="space-y-1">
            <div className="flex flex-wrap items-center gap-2.5">
              <h2 className="text-lg sm:text-xl font-extrabold text-ink tracking-tight">
                Histogram Persebaran Pos Kategori-Minggu
              </h2>
              <Badge variant="primary">Histogram</Badge>
            </div>
            <p className="text-sm text-muted">
              Frekuensi nominal positif pos kategori-minggu pemasukan Huria &amp; pengeluaran pada {periodLabel}.
            </p>
          </div>

          <div className="inline-flex bg-canvas p-1 rounded-xl border border-line shrink-0">
            {FILTER_OPTIONS.map((opt) => (
              <button
                key={opt.id}
                type="button"
                onClick={() => {
                  setFilterKind(opt.id);
                  setHoveredBin(null);
                }}
                className={`px-3 py-1.5 rounded-lg text-xs font-semibold cursor-pointer transition-colors ${
                  filterKind === opt.id ? 'bg-primary text-white shadow-xs' : 'text-muted hover:text-ink'
                }`}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>

        {/* Ringkasan metrik distribusi */}
        {hist.stats && (
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3.5 mb-5">
            <div className="rounded-xl border border-line bg-canvas/70 p-3.5">
              <div className="text-xs font-semibold text-muted">Rentang Tersering</div>
              <div className="text-base font-extrabold text-primary mt-0.5">
                {hist.modalBin?.rangeLabel || '—'}
              </div>
              <div className="text-xs text-muted mt-0.5">
                {hist.modalBin
                  ? `${hist.modalBin.totalCount} pos kategori-minggu (${hist.modalBin.sharePct.toFixed(1).replace('.', ',')}%)`
                  : '—'}
              </div>
            </div>

            <div className="rounded-xl border border-line bg-canvas/70 p-3.5">
              <div className="text-xs font-semibold text-muted">Nilai Tengah (Median)</div>
              <div className="text-base font-extrabold text-ink mt-0.5">
                {money(Math.round(hist.stats.median))}
              </div>
              <div className="text-xs text-muted mt-0.5">
                Rata-rata: {formatCompactRupiah(Math.round(hist.stats.mean))}
              </div>
            </div>

            <div className="rounded-xl border border-line bg-canvas/70 p-3.5">
              <div className="text-xs font-semibold text-muted">Pola Persebaran</div>
              <div className="text-sm font-extrabold text-ink mt-1 truncate" title={hist.stats.skewLabel}>
                {hist.stats.skewLabel}
              </div>
              <div className="text-xs text-muted mt-0.5">
                {formatCompactRupiah(hist.stats.min)} – {formatCompactRupiah(hist.stats.max)}
              </div>
            </div>
          </div>
        )}

        {/* Legenda pemisah Pemasukan vs Pengeluaran */}
        <div className="flex flex-wrap items-center justify-between gap-2 mb-3 text-xs sm:text-sm">
          <div className="flex flex-wrap items-center gap-5">
            <div className="flex items-center gap-2">
              <span className="w-3 h-3 rounded-xs shrink-0" style={{ backgroundColor: 'var(--color-chart-1)' }} />
              <span className="text-muted font-medium">Pemasukan ({hist.incomeCount})</span>
            </div>
            <div className="flex items-center gap-2">
              <span className="w-3 h-3 rounded-xs shrink-0" style={{ backgroundColor: 'var(--color-chart-2)' }} />
              <span className="text-muted font-medium">Pengeluaran ({hist.expenseCount})</span>
            </div>
          </div>
          {hist.stats && (
            <span className="text-xs text-muted">
              Total: <strong className="text-ink">{hist.stats.count} pos</strong>
            </span>
          )}
        </div>

        {/* Histogram SVG */}
        {binCount === 0 ? (
          <Empty title="Belum ada pos kategori-minggu untuk histogram">{hist.summaryText}</Empty>
        ) : (
          <div className="relative w-full">
            <svg
              viewBox={`0 0 ${width} ${height}`}
              className="w-full h-auto overflow-visible"
              role="img"
              aria-label="Histogram persebaran nominal pos kategori-minggu pemasukan dan pengeluaran"
            >
              {[0, 0.25, 0.5, 0.75, 1].map((pct, i) => {
                const y = chartHeight - pct * (chartHeight - 36) + 16;
                const freqLabel = Math.round(maxFreq * pct);
                return (
                  <g key={i}>
                    <line x1="56" y1={y} x2={width} y2={y} stroke="var(--color-line)" strokeDasharray="3 3" />
                    <text x="50" y={y + 4} textAnchor="end" fontSize="11.5" fontWeight="500" fill="var(--color-muted)">
                      {freqLabel}×
                    </text>
                  </g>
                );
              })}

              {bins.map((b, idx) => {
                const x = 66 + idx * spacing + (spacing - barWidth) / 2;
                const totalHeight = maxFreq > 0 ? (b.totalCount / maxFreq) * (chartHeight - 36) : 0;
                const incomeHeight = b.totalCount > 0 ? (b.incomeCount / b.totalCount) * totalHeight : 0;
                const expenseHeight = Math.max(0, totalHeight - incomeHeight);

                const baseBottom = chartHeight + 16;
                const incomeY = baseBottom - incomeHeight;
                const expenseY = incomeY - expenseHeight;
                const isHovered = hoveredBin === idx;
                const labelX = x + barWidth / 2;
                const labelY = height - 12;

                return (
                  <g
                    key={b.index}
                    tabIndex={0}
                    onFocus={() => setHoveredBin(idx)}
                    onBlur={() => setHoveredBin(null)}
                    onMouseEnter={() => setHoveredBin(idx)}
                    onMouseLeave={() => setHoveredBin(null)}
                    className="cursor-pointer"
                  >
                    {isHovered && (
                      <rect
                        x={66 + idx * spacing + 2}
                        y={12}
                        width={spacing - 4}
                        height={chartHeight + 6}
                        fill="var(--color-primary-50)"
                        opacity="0.65"
                        rx="6"
                      />
                    )}

                    {incomeHeight > 0 && (
                      <rect
                        x={x}
                        y={incomeY}
                        width={barWidth}
                        height={Math.max(3, incomeHeight)}
                        rx={expenseHeight <= 0 ? 5 : 0}
                        fill="var(--color-chart-1)"
                        opacity={isHovered ? 1 : 0.88}
                      />
                    )}

                    {expenseHeight > 0 && (
                      <rect
                        x={x}
                        y={expenseY}
                        width={barWidth}
                        height={Math.max(3, expenseHeight)}
                        rx="5"
                        fill="var(--color-chart-2)"
                        opacity={isHovered ? 1 : 0.88}
                      />
                    )}

                    {b.totalCount > 0 && (
                      <text
                        x={labelX}
                        y={baseBottom - totalHeight - 7}
                        textAnchor="middle"
                        fontSize="12"
                        fontWeight={isHovered ? '800' : '700'}
                        fill={isHovered ? 'var(--color-primary)' : 'var(--color-ink)'}
                      >
                        {b.totalCount}×
                      </text>
                    )}

                    <text
                      x={labelX}
                      y={labelY}
                      textAnchor="middle"
                      fontSize="11"
                      fontWeight={isHovered ? '700' : '500'}
                      fill={isHovered ? 'var(--color-ink)' : 'var(--color-muted)'}
                    >
                      {b.rangeLabel}
                    </text>
                  </g>
                );
              })}
            </svg>

            {/* Interactive Tooltip */}
            {hoveredBin !== null && bins[hoveredBin] && (
              <div
                className="absolute z-30 pointer-events-none rounded-xl bg-ink text-surface p-3.5 text-xs shadow-2xl border border-line/20 min-w-[240px]"
                style={{
                  left: `${((hoveredBin + 0.5) / binCount) * 100}%`,
                  top: '4px',
                  transform:
                    hoveredBin > binCount * 0.7
                      ? 'translateX(-95%)'
                      : hoveredBin < binCount * 0.3
                      ? 'translateX(5%)'
                      : 'translateX(-50%)',
                }}
              >
                <div className="font-bold text-surface border-b border-surface/20 pb-1.5 mb-2 flex items-center justify-between gap-2">
                  <span>{bins[hoveredBin].rangeLabel}</span>
                  <span className="text-accent font-bold">
                    {bins[hoveredBin].totalCount}× ({bins[hoveredBin].sharePct.toFixed(1).replace('.', ',')}%)
                  </span>
                </div>
                <div className="space-y-1.5 text-xs">
                  <div className="flex items-center justify-between gap-3">
                    <span className="flex items-center gap-1.5 text-surface/80">
                      <span className="w-2.5 h-2.5 rounded-xs" style={{ backgroundColor: 'var(--color-chart-1)' }} />
                      Pemasukan:
                    </span>
                    <span className="font-semibold text-surface">
                      {bins[hoveredBin].incomeCount}× ({formatCompactRupiah(bins[hoveredBin].incomeTotal)})
                    </span>
                  </div>
                  <div className="flex items-center justify-between gap-3">
                    <span className="flex items-center gap-1.5 text-surface/80">
                      <span className="w-2.5 h-2.5 rounded-xs" style={{ backgroundColor: 'var(--color-chart-2)' }} />
                      Pengeluaran:
                    </span>
                    <span className="font-semibold text-surface">
                      {bins[hoveredBin].expenseCount}× ({formatCompactRupiah(bins[hoveredBin].expenseTotal)})
                    </span>
                  </div>
                </div>
              </div>
            )}
          </div>
        )}
      </div>

      <div className="mt-5 pt-4 border-t border-line flex items-start gap-2.5 text-sm text-ink">
        <Activity className="w-4 h-4 text-primary shrink-0 mt-1" />
        <p className="leading-relaxed">
          <strong className="text-primary">Pola Persebaran: </strong>
          {hist.summaryText}
        </p>
      </div>
    </Card>
  );
}
