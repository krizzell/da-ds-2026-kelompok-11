import { describe, it, expect } from 'vitest';
import { INCOME, EXPENSE } from '../../../lib/keuangan';
import {
  analyzeWeeklyTrend,
  analyzeMonthlyHistory,
  analyzeCategories,
  analyzeTransactionHistogram,
  buildDashboardInsightsAndStory,
} from './dashboardEda';

describe('Dashboard Huria EDA & Data Storytelling', () => {
  it('analyzes weekly peaks, lows, and rise/fall while ignoring unreported null weeks', () => {
    const weeks = [
      { week: { id: '2026-11-01', number: 1 }, local: 500000, expense: 300000, gross: 1111111, cash: 1200000 },
      { week: { id: '2026-11-08', number: 2 }, local: 900000, expense: 200000, gross: 2000000, cash: 1900000 },
      { week: { id: '2026-11-15', number: 3 }, local: 650000, expense: 450000, gross: 1444444, cash: 2100000 },
      { week: { id: '2026-11-22', number: 4 }, local: null, expense: null, gross: null, cash: 2100000 },
    ];

    const res = analyzeWeeklyTrend(weeks);
    expect(res.incomeStats.count).toBe(3);
    expect(res.incomeStats.highest.value).toBe(900000);
    expect(res.incomeStats.lowest.value).toBe(500000);
    expect(res.expenseStats.highest.value).toBe(450000);
    expect(res.expenseStats.lowest.value).toBe(200000);

    // M2 (900k) -> M3 (650k) = turun 250k
    expect(res.incomeTrend.status).toBe('down');
    expect(res.incomeTrend.delta).toBe(-250000);

    // M2 (200k) -> M3 (450k) = naik 250k
    expect(res.expenseTrend.status).toBe('up');
    expect(res.expenseTrend.delta).toBe(250000);
    expect(res.story).toContain('turun');
    expect(res.story).toContain('naik');
  });

  it('groups monthly history strictly by YYYY-MM (month + year) and does not invent monthly extremes for 1 month', () => {
    const singleMonthReports = [
      {
        week: '2026-01-04',
        kind: INCOME,
        rows: [{ categoryId: 'I01', name: 'Pelean 1A', checked: true, amount: 1000000, local: 450000 }],
      },
    ];
    const single = analyzeMonthlyHistory(singleMonthReports, '2026-01');
    expect(single.hasMultipleMonths).toBe(false);
    expect(single.hasMultipleIncomeMonths).toBe(false);
    expect(single.incomeExtremes).toBeNull();

    const multiYearSameMonthReports = [
      {
        week: '2024-12-01',
        kind: INCOME,
        rows: [{ categoryId: 'I01', name: 'Pelean 1A', checked: true, amount: 1000000, local: 450000 }],
      },
      {
        week: '2025-12-07',
        kind: INCOME,
        rows: [{ categoryId: 'I01', name: 'Pelean 1A', checked: true, amount: 3000000, local: 1350000 }],
      },
      {
        week: '2026-01-04',
        kind: INCOME,
        rows: [{ categoryId: 'I01', name: 'Pelean 1A', checked: true, amount: 2000000, local: 900000 }],
      },
    ];

    const multi = analyzeMonthlyHistory(multiYearSameMonthReports, '2025-12');
    // Must filter upToMonth (exclude 2026-01) and keep 2024-12 vs 2025-12 separate
    expect(multi.months.map((m) => m.month)).toEqual(['2024-12', '2025-12']);
    expect(multi.hasMultipleIncomeMonths).toBe(true);
    expect(multi.incomeExtremes.highest.fullLabel).toContain('2025');
    expect(multi.incomeExtremes.highest.value).toBe(1350000);
    expect(multi.incomeExtremes.lowest.fullLabel).toContain('2024');
    expect(multi.incomeExtremes.lowest.value).toBe(450000);
  });

  it('analyzes categories and matches totals without fabricated entries', () => {
    const categories = [
      { category: { id: 'I1', name: 'Pelean 1A', kind: INCOME, group: 'Ibadah' }, actual: 600000, target: 500000 },
      { category: { id: 'I2', name: 'Hamuliateon', kind: INCOME, group: 'Syukur' }, actual: 400000, target: 400000 },
      { category: { id: 'E1', name: 'Biaya listrik', kind: EXPENSE, group: 'Rutin' }, actual: 250000, target: 300000 },
      { category: { id: 'E2', name: 'ATK', kind: EXPENSE, group: 'Rutin' }, actual: null, target: null },
    ];

    const res = analyzeCategories(categories);
    expect(res.totalIncome).toBe(1000000);
    expect(res.totalExpense).toBe(250000);
    expect(res.topIncome.name).toBe('Pelean 1A');
    expect(res.topIncome.share).toBeCloseTo(60, 1);
    expect(res.topExpense.name).toBe('Biaya listrik');
    expect(res.expenseRanked).toHaveLength(1);
  });

  it('bins histogram transactions separating income and expense and handles identical values', () => {
    const reports = [
      {
        week: '2026-10-04',
        kind: INCOME,
        rows: [
          { categoryId: 'I1', name: 'Pelean 1A', group: 'Ibadah', checked: true, amount: 200000, local: 90000 },
          { categoryId: 'I2', name: 'Pelean II', group: 'Ibadah', checked: true, amount: 220000, local: 99000 },
          { categoryId: 'I3', name: 'Kosong', group: 'Ibadah', checked: false, amount: 0, local: 0 },
        ],
      },
      {
        week: '2026-10-04',
        kind: EXPENSE,
        rows: [
          { categoryId: 'E1', name: 'Listrik', group: 'Rutin', checked: true, amount: 85000 },
          { categoryId: 'E2', name: 'Natal', group: 'Kegiatan', checked: true, amount: 500000 },
        ],
      },
    ];

    const hist = analyzeTransactionHistogram(reports, '2026-10', 'ALL');
    expect(hist.incomeCount).toBe(2);
    expect(hist.expenseCount).toBe(2);
    expect(hist.stats.count).toBe(4);
    expect(hist.bins.reduce((s, b) => s + b.incomeCount, 0)).toBe(2);
    expect(hist.bins.reduce((s, b) => s + b.expenseCount, 0)).toBe(2);
    expect(hist.modalBin.totalCount).toBeGreaterThanOrEqual(2);

    // Single / identical nominal edge case
    const identical = analyzeTransactionHistogram(
      [
        {
          week: '2026-10-04',
          kind: INCOME,
          rows: [{ categoryId: 'I1', name: 'Pelean', group: 'Ibadah', checked: true, amount: 100000, local: 45000 }],
        },
      ],
      '2026-10',
      'ALL'
    );
    expect(identical.bins).toHaveLength(1);
    expect(identical.bins[0].totalCount).toBe(1);
  });

  it('builds 8 structured insights and handles empty period honestly', () => {
    const emptySummary = {
      month: '2026-12',
      gross: null,
      local: null,
      central: null,
      expense: null,
      cash: 12000000,
      reportedIncome: 0,
      reportedExpense: 0,
      dueMissing: 0,
      weeks: [],
      categories: [],
    };
    const weekly = analyzeWeeklyTrend([]);
    const monthly = analyzeMonthlyHistory([], '2026-12');
    const cats = analyzeCategories([]);
    const hist = analyzeTransactionHistogram([], '2026-12');

    const result = buildDashboardInsightsAndStory({
      month: '2026-12',
      summary: emptySummary,
      weeklyAnalysis: weekly,
      monthlyAnalysis: monthly,
      categoryAnalysis: cats,
      histogramAnalysis: hist,
    });

    expect(result.hasAnyData).toBe(false);
    expect(result.insights).toHaveLength(8);
    expect(result.storyParagraphs).toHaveLength(1);
    expect(result.storyParagraphs[0].heading).toContain('Belum Ada Data');
  });
});
