import {
  Sparkles,
  BookOpenText,
  ArrowDownLeft,
  ArrowUpRight,
  Scale,
  CalendarArrowUp,
  TrendingUp,
  Award,
  Lightbulb,
} from 'lucide-react';
import { Card, Badge } from '../../ui';

const INSIGHT_ICONS = {
  'total-income': ArrowDownLeft,
  'total-expense': ArrowUpRight,
  'net-difference': Scale,
  'peak-income-period': CalendarArrowUp,
  'peak-expense-period': TrendingUp,
  'top-income-category': Award,
  'top-expense-category': Award,
  'pattern-finding': Lightbulb,
};

export function InsightsAndStorytelling({ edaResult, periodLabel }) {
  const { insights, interestingFindings, storyParagraphs, hasAnyData } = edaResult;

  return (
    <div className="flex flex-col gap-6">
      {/* Bagian Insight / Hasil Analisis Otomatis */}
      <Card className="rounded-2xl p-5 sm:p-6">
        <div className="flex flex-wrap items-start justify-between gap-3 mb-5">
          <div className="space-y-1">
            <div className="flex flex-wrap items-center gap-2.5">
              <h2 className="text-lg sm:text-xl font-extrabold text-ink tracking-tight">
                Insight &amp; Hasil Analisis
              </h2>
              <Badge variant="primary">EDA</Badge>
            </div>
            <p className="text-sm text-muted">
              Ringkasan otomatis kondisi keuangan Huria untuk periode {periodLabel}.
            </p>
          </div>
          <span className="inline-flex items-center gap-1.5 text-xs font-semibold text-primary bg-primary-50 border border-primary-100 px-3 py-1.5 rounded-full">
            <Sparkles className="w-3.5 h-3.5" />
            Data tercatat
          </span>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4">
          {insights.map((item) => {
            const Icon = INSIGHT_ICONS[item.id] || Sparkles;
            return (
              <div
                key={item.id}
                className="rounded-xl border border-line bg-canvas/55 p-4 flex flex-col justify-between gap-2.5"
              >
                <div>
                  <div className="flex items-center justify-between gap-2 mb-2">
                    <span className="text-xs font-bold text-muted uppercase tracking-wide">
                      {item.title}
                    </span>
                    <div className="w-8 h-8 rounded-lg bg-surface border border-line text-primary flex items-center justify-center shrink-0">
                      <Icon className="w-4 h-4" />
                    </div>
                  </div>
                  <div className="text-lg sm:text-xl font-extrabold text-ink tracking-tight break-words tabular-nums">
                    {item.value}
                  </div>
                </div>
                <p className="text-sm text-muted leading-relaxed">{item.description}</p>
              </div>
            );
          })}
        </div>

        {interestingFindings.length > 1 && (
          <div className="mt-5 pt-4 border-t border-line">
            <div className="text-sm font-bold text-ink mb-2 flex items-center gap-2">
              <Lightbulb className="w-4 h-4 text-primary" />
              Temuan Penting Lainnya
            </div>
            <ul className="space-y-1.5 text-sm text-muted list-disc pl-5">
              {interestingFindings.slice(1).map((finding, idx) => (
                <li key={idx} className="leading-relaxed">
                  {finding}
                </li>
              ))}
            </ul>
          </div>
        )}
      </Card>

      {/* Bagian Data Storytelling Otomatis */}
      <Card className="rounded-2xl p-5 sm:p-6 border-primary-100 bg-linear-to-br from-surface to-primary-50/40">
        <div className="flex flex-wrap items-start justify-between gap-3 mb-5">
          <div className="flex items-center gap-3.5">
            <div className="w-11 h-11 rounded-xl bg-primary text-white flex items-center justify-center shrink-0 shadow-xs">
              <BookOpenText className="w-5 h-5" />
            </div>
            <div className="space-y-0.5">
              <div className="flex flex-wrap items-center gap-2.5">
                <h2 className="text-lg sm:text-xl font-extrabold text-ink tracking-tight">
                  Data Storytelling Keuangan
                </h2>
                <Badge variant={hasAnyData ? 'primary' : 'muted'}>Ringkasan Naratif</Badge>
              </div>
              <p className="text-sm text-muted">
                Penjelasan singkat kondisi keuangan gereja pada {periodLabel}.
              </p>
            </div>
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
          {storyParagraphs.map((sec, idx) => (
            <div
              key={idx}
              className={`rounded-xl border border-line bg-surface p-4 sm:p-5 shadow-2xs ${
                storyParagraphs.length === 1 ? 'lg:col-span-3' : ''
              }`}
            >
              <h3 className="text-xs font-extrabold text-primary uppercase tracking-wider mb-2">
                {sec.heading}
              </h3>
              <p className="text-sm sm:text-[15px] text-ink leading-relaxed">{sec.body}</p>
            </div>
          ))}
        </div>
      </Card>
    </div>
  );
}
