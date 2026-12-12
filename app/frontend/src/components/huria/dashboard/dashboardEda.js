import { INCOME, EXPENSE, money, monthLabel, dateLabel } from '../../../lib/keuangan';
import { formatCompactRupiah } from '../../../utils/formatters';

const SHORT_MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];

export function shortMonthYearLabel(ym) {
  if (!/^\d{4}-\d{2}$/.test(String(ym || ''))) return String(ym || '—');
  const [y, m] = ym.split('-');
  const idx = Number(m) - 1;
  return `${SHORT_MONTHS[idx] || m} ${y}`;
}

function calcTrendDirection(points, valueKey) {
  const valid = points.filter((p) => p[valueKey] != null && Number.isFinite(Number(p[valueKey])));
  if (valid.length < 2) {
    return {
      status: 'insufficient',
      label: valid.length === 1 ? 'Baru 1 periode tercatat' : 'Belum ada data tercatat',
      delta: null,
      pct: null,
      fromLabel: valid[0]?.label || null,
      toLabel: valid[0]?.label || null,
      overallDelta: null,
      overallPct: null,
    };
  }
  const prev = valid[valid.length - 2];
  const curr = valid[valid.length - 1];
  const first = valid[0];
  const prevVal = Number(prev[valueKey]);
  const currVal = Number(curr[valueKey]);
  const firstVal = Number(first[valueKey]);

  const delta = currVal - prevVal;
  const pct = prevVal > 0 ? (delta / prevVal) * 100 : null;
  const overallDelta = currVal - firstVal;
  const overallPct = firstVal > 0 ? (overallDelta / firstVal) * 100 : null;

  let status = 'stable';
  let label = 'Stabil';
  if (delta > 0) {
    status = 'up';
    label = 'Naik';
  } else if (delta < 0) {
    status = 'down';
    label = 'Turun';
  }

  return {
    status,
    label,
    delta,
    pct,
    prevVal,
    currVal,
    fromLabel: prev.label,
    toLabel: curr.label,
    firstLabel: first.label,
    overallDelta,
    overallPct,
  };
}

function findExtremes(points, valueKey) {
  const valid = points.filter((p) => p[valueKey] != null && Number.isFinite(Number(p[valueKey])));
  if (!valid.length) return { highest: null, lowest: null, average: null, count: 0, total: null };

  let highest = valid[0];
  let lowest = valid[0];
  let total = 0;

  for (const pt of valid) {
    const val = Number(pt[valueKey]);
    total += val;
    if (val > Number(highest[valueKey])) highest = pt;
    if (val < Number(lowest[valueKey])) lowest = pt;
  }

  return {
    highest: { label: highest.label, fullLabel: highest.fullLabel || highest.label, value: Number(highest[valueKey]) },
    lowest: { label: lowest.label, fullLabel: lowest.fullLabel || lowest.label, value: Number(lowest[valueKey]) },
    average: total / valid.length,
    count: valid.length,
    total,
  };
}

function formatSignedPct(pct) {
  if (pct == null || !Number.isFinite(pct)) return '';
  const sign = pct > 0 ? '+' : '';
  return `${sign}${pct.toLocaleString('id-ID', { maximumFractionDigits: 1 })}%`;
}

function buildTrendNarrative({ incomeStats, expenseStats, incomeTrend, expenseTrend, unitLabel = 'mingguan', emptyMessage = 'Belum ada laporan yang tercatat pada periode ini.' }) {
  const sentences = [];
  if (incomeStats.count === 0 && expenseStats.count === 0) {
    return emptyMessage;
  }

  if (incomeStats.count >= 2) {
    const dir =
      incomeTrend.status === 'up'
        ? `naik ${money(incomeTrend.delta)}${incomeTrend.pct != null ? ` (${formatSignedPct(incomeTrend.pct)})` : ''}`
        : incomeTrend.status === 'down'
        ? `turun ${money(Math.abs(incomeTrend.delta))}${incomeTrend.pct != null ? ` (${formatSignedPct(incomeTrend.pct)})` : ''}`
        : `stabil di ${money(incomeTrend.currVal)}`;
    const peakNote =
      incomeStats.highest.label !== incomeStats.lowest.label
        ? `Puncak pemasukan ${unitLabel} di ${incomeStats.highest.fullLabel} (${money(incomeStats.highest.value)}), terendah di ${incomeStats.lowest.fullLabel} (${money(incomeStats.lowest.value)}).`
        : `Seluruh periode mencatat pemasukan seragam ${money(incomeStats.highest.value)}.`;
    sentences.push(`Pemasukan Huria ${dir} pada ${incomeTrend.toLabel}. ${peakNote}`);
  } else if (incomeStats.count === 1) {
    sentences.push(`Baru 1 laporan pemasukan ${unitLabel} pada ${incomeStats.highest.fullLabel} (${money(incomeStats.highest.value)}).`);
  } else {
    sentences.push(`Belum ada laporan pemasukan ${unitLabel} pada periode ini.`);
  }

  if (expenseStats.count >= 2) {
    const dir =
      expenseTrend.status === 'up'
        ? `naik ${money(expenseTrend.delta)}${expenseTrend.pct != null ? ` (${formatSignedPct(expenseTrend.pct)})` : ''}`
        : expenseTrend.status === 'down'
        ? `turun ${money(Math.abs(expenseTrend.delta))}${expenseTrend.pct != null ? ` (${formatSignedPct(expenseTrend.pct)})` : ''}`
        : `stabil di ${money(expenseTrend.currVal)}`;
    sentences.push(
      `Pengeluaran ${dir} pada ${expenseTrend.toLabel}, tertinggi ${money(expenseStats.highest.value)} (${expenseStats.highest.fullLabel}) dan terendah ${money(expenseStats.lowest.value)} (${expenseStats.lowest.fullLabel}).`
    );
  } else if (expenseStats.count === 1) {
    sentences.push(`Pengeluaran baru tercatat 1 kali pada ${expenseStats.highest.fullLabel} (${money(expenseStats.highest.value)}).`);
  } else {
    sentences.push(`Belum ada laporan pengeluaran ${unitLabel} pada periode ini.`);
  }

  return sentences.join(' ');
}

/**
 * Analisis tren mingguan untuk bulan terpilih (menggunakan data s.weeks asli).
 */
export function analyzeWeeklyTrend(weeks = []) {
  const points = (weeks || []).map((w) => ({
    id: w.week.id,
    number: w.week.number,
    label: `M${w.week.number} · ${dateLabel(w.week.id)}`,
    fullLabel: `M${w.week.number} · ${dateLabel(w.week.id)}`,
    local: w.local,
    gross: w.gross,
    expense: w.expense,
    cash: w.cash,
  }));

  const incomeStats = findExtremes(points, 'local');
  const expenseStats = findExtremes(points, 'expense');
  const incomeTrend = calcTrendDirection(points, 'local');
  const expenseTrend = calcTrendDirection(points, 'expense');
  const story = buildTrendNarrative({
    incomeStats,
    expenseStats,
    incomeTrend,
    expenseTrend,
    unitLabel: 'mingguan',
    emptyMessage: 'Belum ada laporan mingguan yang tercatat pada bulan ini.',
  });

  return {
    points,
    incomeStats,
    expenseStats,
    incomeTrend,
    expenseTrend,
    story,
  };
}

/**
 * Pengelompokan data bulanan menggunakan kunci Bulan + Tahun (YYYY-MM)
 * agar bulan dari tahun berbeda tidak pernah tercampur.
 */
export function analyzeMonthlyHistory(reports = [], upToMonth = '') {
  const byMonth = new Map();

  for (const r of reports || []) {
    const ym = String(r?.week || '').slice(0, 7);
    if (!/^\d{4}-\d{2}$/.test(ym)) continue;
    if (upToMonth && ym > upToMonth) continue;

    if (!byMonth.has(ym)) {
      byMonth.set(ym, {
        month: ym,
        label: shortMonthYearLabel(ym),
        fullLabel: monthLabel(ym),
        local: null,
        gross: null,
        expense: null,
        incomeReports: 0,
        expenseReports: 0,
      });
    }
    const bucket = byMonth.get(ym);

    if (r.kind === INCOME) {
      bucket.incomeReports += 1;
      if (bucket.local == null) bucket.local = 0;
      if (bucket.gross == null) bucket.gross = 0;
      for (const row of r.rows || []) {
        bucket.local += Number(row.local) || 0;
        bucket.gross += Number(row.amount) || 0;
      }
    } else if (r.kind === EXPENSE) {
      bucket.expenseReports += 1;
      if (bucket.expense == null) bucket.expense = 0;
      for (const row of r.rows || []) {
        bucket.expense += Number(row.amount) || 0;
      }
    }
  }

  const months = [...byMonth.values()].sort((a, b) => a.month.localeCompare(b.month));
  const incomeMonths = months.filter((m) => m.local != null);
  const expenseMonths = months.filter((m) => m.expense != null);

  const hasMultipleIncomeMonths = incomeMonths.length >= 2;
  const hasMultipleExpenseMonths = expenseMonths.length >= 2;

  const incomeExtremes = hasMultipleIncomeMonths ? findExtremes(incomeMonths, 'local') : null;
  const expenseExtremes = hasMultipleExpenseMonths ? findExtremes(expenseMonths, 'expense') : null;

  // Perbandingan bulan terpilih (upToMonth) dengan bulan terlapor sebelumnya
  let currentVsPrev = null;
  if (upToMonth) {
    const idx = months.findIndex((m) => m.month === upToMonth);
    if (idx > 0) {
      const curr = months[idx];
      const prev = months[idx - 1];
      const incomeDelta = curr.local != null && prev.local != null ? curr.local - prev.local : null;
      const incomePct = incomeDelta != null && prev.local > 0 ? (incomeDelta / prev.local) * 100 : null;
      const expenseDelta = curr.expense != null && prev.expense != null ? curr.expense - prev.expense : null;
      const expensePct = expenseDelta != null && prev.expense > 0 ? (expenseDelta / prev.expense) * 100 : null;
      currentVsPrev = {
        currentMonth: curr.fullLabel,
        prevMonth: prev.fullLabel,
        incomeDelta,
        incomePct,
        expenseDelta,
        expensePct,
      };
    }
  }

  const incomeStats = findExtremes(months, 'local');
  const expenseStats = findExtremes(months, 'expense');
  const incomeTrend = calcTrendDirection(months, 'local');
  const expenseTrend = calcTrendDirection(months, 'expense');
  const story = buildTrendNarrative({
    incomeStats,
    expenseStats,
    incomeTrend,
    expenseTrend,
    unitLabel: 'bulanan',
    emptyMessage: 'Belum ada laporan bulanan yang tercatat.',
  });

  return {
    months,
    hasMultipleMonths: months.length >= 2,
    hasMultipleIncomeMonths,
    hasMultipleExpenseMonths,
    incomeExtremes,
    expenseExtremes,
    incomeStats,
    expenseStats,
    incomeTrend,
    expenseTrend,
    story,
    currentVsPrev,
  };
}

/**
 * Analisis kategori pemasukan (bagian Huria 45%) & pengeluaran pada bulan terpilih.
 */
export function analyzeCategories(categorySummaries = []) {
  const incomeItems = [];
  const expenseItems = [];

  for (const row of categorySummaries || []) {
    if (row.actual == null) continue;
    const val = Number(row.actual) || 0;
    const item = {
      id: row.category.id,
      name: row.category.name,
      group: row.category.group || 'Lainnya',
      kind: row.category.kind,
      value: val,
      target: row.target,
      percentage: row.percentage,
    };
    if (row.category.kind === INCOME) {
      incomeItems.push(item);
    } else if (row.category.kind === EXPENSE) {
      expenseItems.push(item);
    }
  }

  incomeItems.sort((a, b) => b.value - a.value || a.name.localeCompare(b.name, 'id'));
  expenseItems.sort((a, b) => b.value - a.value || a.name.localeCompare(b.name, 'id'));

  const totalIncome = incomeItems.reduce((sum, x) => sum + x.value, 0);
  const totalExpense = expenseItems.reduce((sum, x) => sum + x.value, 0);

  const withShare = (list, total) =>
    list.map((item) => ({
      ...item,
      share: total > 0 ? (item.value / total) * 100 : 0,
    }));

  const incomeRanked = withShare(incomeItems, totalIncome);
  const expenseRanked = withShare(expenseItems, totalExpense);
  const combinedRanked = [...incomeRanked, ...expenseRanked].sort(
    (a, b) => b.value - a.value || a.name.localeCompare(b.name, 'id')
  );

  const topIncome = incomeRanked.find((x) => x.value > 0) || incomeRanked[0] || null;
  const topExpense = expenseRanked.find((x) => x.value > 0) || expenseRanked[0] || null;

  const topTwoIncomeShare = incomeRanked.slice(0, 2).reduce((s, x) => s + x.share, 0);
  const topTwoExpenseShare = expenseRanked.slice(0, 2).reduce((s, x) => s + x.share, 0);

  const parts = [];
  if (topIncome && totalIncome > 0) {
    parts.push(
      `Pemasukan terbesar berasal dari ${topIncome.name} (${money(topIncome.value)} · ${topIncome.share.toFixed(1).replace('.', ',')}%).`
    );
  } else if (incomeRanked.length > 0) {
    parts.push('Seluruh kategori pemasukan tercatat Rp 0.');
  } else {
    parts.push('Belum ada kategori pemasukan tercatat.');
  }

  if (topExpense && totalExpense > 0) {
    parts.push(
      `Pengeluaran terbesar pada ${topExpense.name} (${money(topExpense.value)} · ${topExpense.share.toFixed(1).replace('.', ',')}%).`
    );
  } else if (expenseRanked.length > 0) {
    parts.push('Seluruh kategori pengeluaran tercatat Rp 0.');
  } else {
    parts.push('Belum ada kategori pengeluaran tercatat.');
  }

  return {
    incomeRanked,
    expenseRanked,
    combinedRanked,
    totalIncome,
    totalExpense,
    topIncome,
    topExpense,
    topTwoIncomeShare,
    topTwoExpenseShare,
    summaryText: parts.join(' '),
  };
}

function medianOf(sorted) {
  if (!sorted.length) return 0;
  const mid = Math.floor(sorted.length / 2);
  return sorted.length % 2 === 0 ? (sorted[mid - 1] + sorted[mid]) / 2 : sorted[mid];
}

/**
 * Ekstraksi observasi kategori-minggu (baris kategori bernilai > 0) pada bulan terpilih
 * dan pembentukan bin Histogram yang memisahkan Pemasukan vs Pengeluaran.
 */
export function analyzeTransactionHistogram(reports = [], month = '', filterKind = 'ALL') {
  const transactions = [];

  for (const r of reports || []) {
    if (!r?.week || r.week.slice(0, 7) !== month) continue;
    for (const row of r.rows || []) {
      const val = r.kind === INCOME ? Number(row.local) || 0 : Number(row.amount) || 0;
      if (!row.checked || val <= 0) continue;
      transactions.push({
        week: r.week,
        weekLabel: dateLabel(r.week),
        kind: r.kind,
        categoryId: row.categoryId,
        categoryName: row.name,
        group: row.group,
        value: val,
      });
    }
  }

  const filtered =
    filterKind === INCOME || filterKind === EXPENSE
      ? transactions.filter((t) => t.kind === filterKind)
      : transactions;

  if (!filtered.length) {
    return {
      transactions: filtered,
      allCount: transactions.length,
      incomeCount: transactions.filter((t) => t.kind === INCOME).length,
      expenseCount: transactions.filter((t) => t.kind === EXPENSE).length,
      bins: [],
      modalBin: null,
      stats: null,
      summaryText:
        transactions.length === 0
          ? 'Belum ada pos kategori-minggu pemasukan maupun pengeluaran bernilai positif yang tercatat pada bulan ini.'
          : `Tidak ada pos kategori-minggu ${filterKind === INCOME ? 'pemasukan' : 'pengeluaran'} bernilai positif pada bulan ini.`,
    };
  }

  const values = filtered.map((t) => t.value).sort((a, b) => a - b);
  const minVal = values[0];
  const maxVal = values[values.length - 1];
  const mean = values.reduce((s, v) => s + v, 0) / values.length;
  const median = medianOf(values);

  const distinctCount = new Set(values).size;
  const binCount = minVal === maxVal ? 1 : Math.min(6, Math.max(3, distinctCount >= 5 ? 5 : distinctCount));
  const rawStep = (maxVal - minVal) / binCount;
  const step = rawStep === 0 ? 1 : rawStep;

  const bins = Array.from({ length: binCount }, (_, idx) => {
    const start = Math.round(minVal + idx * step);
    const end = idx === binCount - 1 ? maxVal : Math.round(minVal + (idx + 1) * step);
    const items = filtered.filter((t) =>
      idx === binCount - 1 ? t.value >= start && t.value <= end : t.value >= start && t.value < end
    );
    const incomeItems = items.filter((t) => t.kind === INCOME);
    const expenseItems = items.filter((t) => t.kind === EXPENSE);
    const incomeTotal = incomeItems.reduce((s, t) => s + t.value, 0);
    const expenseTotal = expenseItems.reduce((s, t) => s + t.value, 0);

    return {
      index: idx,
      start,
      end,
      rangeLabel:
        start === end
          ? formatCompactRupiah(start)
          : `${formatCompactRupiah(start)} – ${formatCompactRupiah(end)}`,
      totalCount: items.length,
      incomeCount: incomeItems.length,
      expenseCount: expenseItems.length,
      incomeTotal,
      expenseTotal,
      totalNominal: incomeTotal + expenseTotal,
      sharePct: (items.length / filtered.length) * 100,
    };
  });

  const modalBin = bins.reduce((best, b) => (b.totalCount > best.totalCount ? b : best), bins[0]);

  const incomeVals = filtered.filter((t) => t.kind === INCOME).map((t) => t.value);
  const expenseVals = filtered.filter((t) => t.kind === EXPENSE).map((t) => t.value);
  const incomeAvg = incomeVals.length ? incomeVals.reduce((s, v) => s + v, 0) / incomeVals.length : null;
  const expenseAvg = expenseVals.length ? expenseVals.reduce((s, v) => s + v, 0) / expenseVals.length : null;

  let skewLabel = 'Cenderung merata';
  let skewDesc;
  if (minVal === maxVal) {
    skewLabel = 'Seragam';
    skewDesc = `Seluruh pos kategori-minggu bernilai sama (${money(minVal)}).`;
  } else if (mean > median * 1.12) {
    skewLabel = 'Dominan nominal kecil–menengah';
    skewDesc = `Mayoritas pos kategori-minggu bernilai kecil–menengah (median ${money(Math.round(median))}, rata-rata ${money(Math.round(mean))}).`;
  } else if (mean < median * 0.88) {
    skewLabel = 'Dominan nominal menengah–tinggi';
    skewDesc = `Mayoritas pos kategori-minggu bernilai menengah–tinggi (median ${money(Math.round(median))}, rata-rata ${money(Math.round(mean))}).`;
  } else {
    skewDesc = `Sebaran nominal seimbang di sekitar median ${money(Math.round(median))}.`;
  }

  const summaryParts = [
    `Rentang tersering adalah ${modalBin.rangeLabel} (${modalBin.totalCount} dari ${filtered.length} pos kategori-minggu, ${modalBin.sharePct.toFixed(1).replace('.', ',')}%).`,
    skewDesc,
  ];

  return {
    transactions: filtered,
    allCount: transactions.length,
    incomeCount: incomeVals.length,
    expenseCount: expenseVals.length,
    bins,
    modalBin,
    stats: {
      count: filtered.length,
      min: minVal,
      max: maxVal,
      mean,
      median,
      incomeAvg,
      expenseAvg,
      skewLabel,
      skewDesc,
    },
    summaryText: summaryParts.join(' '),
  };
}

/**
 * Menghasilkan daftar Insight terstruktur dan Narasi Data Storytelling otomatis
 * sepenuhnya dari data terhitung pada periode aktif.
 */
export function buildDashboardInsightsAndStory({
  month,
  summary,
  weeklyAnalysis,
  monthlyAnalysis,
  categoryAnalysis,
  histogramAnalysis,
}) {
  const periodTitle = monthLabel(month);
  const gross = summary?.gross;
  const local = summary?.local;
  const central = summary?.central;
  const expense = summary?.expense;
  const cash = summary?.cash;
  const hasAnyData = gross != null || local != null || expense != null;

  const netDiff = local != null && expense != null ? local - expense : null;

  // Temuan menarik berbasis pola data aktual (ringkas & jelas)
  const interestingFindings = [];
  if (histogramAnalysis?.modalBin && histogramAnalysis.stats) {
    interestingFindings.push(
      `${histogramAnalysis.modalBin.sharePct.toFixed(1).replace('.', ',')}% pos kategori-minggu (${histogramAnalysis.modalBin.totalCount} dari ${histogramAnalysis.stats.count} pos) berada di rentang ${histogramAnalysis.modalBin.rangeLabel}.`
    );
  }
  if (categoryAnalysis?.topIncome && categoryAnalysis.incomeRanked.length >= 2 && categoryAnalysis.totalIncome > 0) {
    interestingFindings.push(
      `Dua kategori teratas (${categoryAnalysis.incomeRanked[0].name} & ${categoryAnalysis.incomeRanked[1].name}) menyumbang ${categoryAnalysis.topTwoIncomeShare.toFixed(1).replace('.', ',')}% pemasukan Huria.`
    );
  }
  if (
    weeklyAnalysis?.incomeStats?.highest &&
    weeklyAnalysis?.expenseStats?.highest &&
    weeklyAnalysis.incomeStats.count >= 2 &&
    weeklyAnalysis.expenseStats.count >= 2
  ) {
    const samePeak = weeklyAnalysis.incomeStats.highest.label === weeklyAnalysis.expenseStats.highest.label;
    interestingFindings.push(
      samePeak
        ? `Pemasukan dan pengeluaran sama-sama memuncak pada ${weeklyAnalysis.incomeStats.highest.label}.`
        : `Pemasukan tertinggi di ${weeklyAnalysis.incomeStats.highest.label}, sedangkan pengeluaran tertinggi di ${weeklyAnalysis.expenseStats.highest.label}.`
    );
  }
  if (summary?.dueMissing > 0) {
    interestingFindings.push(
      `Masih ada ${summary.dueMissing} laporan mingguan periode berakhir yang belum dibuat.`
    );
  }

  const insights = [
    {
      id: 'total-income',
      title: 'Total Pemasukan Huria',
      value: local != null ? money(local) : 'Belum dilaporkan',
      description:
        gross != null
          ? `Bagian Huria dari bruto ${money(gross)} (alokasi Pusat ${money(central)}; fasilitas sepenuhnya untuk Huria).`
          : `Belum ada laporan pemasukan pada ${periodTitle}.`,
      tone: 'primary',
    },
    {
      id: 'total-expense',
      title: 'Total Pengeluaran',
      value: expense != null ? money(expense) : 'Belum dilaporkan',
      description:
        expense != null
          ? `Tercatat dari ${summary.reportedExpense} laporan mingguan pada ${periodTitle}.`
          : `Belum ada laporan pengeluaran pada ${periodTitle}.`,
      tone: 'info',
    },
    {
      id: 'net-difference',
      title: 'Selisih Pemasukan & Pengeluaran',
      value: netDiff != null ? `${netDiff >= 0 ? '+' : '−'}${money(Math.abs(netDiff)).replace('Rp ', 'Rp ')}` : 'Belum lengkap',
      description:
        netDiff == null
          ? 'Menunggu kelengkapan laporan pemasukan & pengeluaran.'
          : netDiff > 0
          ? `Surplus ${money(netDiff)}; saldo kas akhir menjadi ${money(cash)}.`
          : netDiff < 0
          ? `Defisit ${money(Math.abs(netDiff))}; saldo kas akhir menjadi ${money(cash)}.`
          : `Impás (${money(0)}); saldo kas akhir tetap ${money(cash)}.`,
      tone: netDiff == null ? 'muted' : netDiff >= 0 ? 'success' : 'danger',
    },
    {
      id: 'peak-income-period',
      title: 'Periode Pemasukan Tertinggi',
      value: weeklyAnalysis?.incomeStats?.highest ? weeklyAnalysis.incomeStats.highest.label : 'Belum tersedia',
      description: weeklyAnalysis?.incomeStats?.highest
        ? `Nominal tertinggi ${money(weeklyAnalysis.incomeStats.highest.value)} pada ${periodTitle}.${
            monthlyAnalysis?.hasMultipleIncomeMonths && monthlyAnalysis.incomeExtremes?.highest
              ? ` Puncak bulanan: ${monthlyAnalysis.incomeExtremes.highest.fullLabel}.`
              : ''
          }`
        : 'Belum ada laporan pemasukan mingguan.',
      tone: 'primary',
    },
    {
      id: 'peak-expense-period',
      title: 'Periode Pengeluaran Tertinggi',
      value: weeklyAnalysis?.expenseStats?.highest ? weeklyAnalysis.expenseStats.highest.label : 'Belum tersedia',
      description: weeklyAnalysis?.expenseStats?.highest
        ? `Nominal tertinggi ${money(weeklyAnalysis.expenseStats.highest.value)} pada ${periodTitle}.`
        : 'Belum ada laporan pengeluaran mingguan.',
      tone: 'warning',
    },
    {
      id: 'top-income-category',
      title: 'Kategori Pemasukan Terbesar',
      value: categoryAnalysis?.topIncome ? categoryAnalysis.topIncome.name : 'Belum tersedia',
      description:
        categoryAnalysis?.topIncome && categoryAnalysis.totalIncome > 0
          ? `Menyumbang ${money(categoryAnalysis.topIncome.value)} (${categoryAnalysis.topIncome.share.toFixed(1).replace('.', ',')}%).`
          : 'Belum ada pemasukan kategori pada periode ini.',
      tone: 'success',
    },
    {
      id: 'top-expense-category',
      title: 'Kategori Pengeluaran Terbesar',
      value: categoryAnalysis?.topExpense ? categoryAnalysis.topExpense.name : 'Belum tersedia',
      description:
        categoryAnalysis?.topExpense && categoryAnalysis.totalExpense > 0
          ? `Menyerap ${money(categoryAnalysis.topExpense.value)} (${categoryAnalysis.topExpense.share.toFixed(1).replace('.', ',')}%).`
          : 'Belum ada pengeluaran kategori pada periode ini.',
      tone: 'warning',
    },
    {
      id: 'pattern-finding',
      title: 'Pola Pos Kategori-Minggu',
      value: histogramAnalysis?.modalBin ? histogramAnalysis.modalBin.rangeLabel : 'Belum tersedia',
      description:
        interestingFindings.length > 0
          ? interestingFindings[0]
          : 'Menunggu pos kategori-minggu tercatat pada bulan ini.',
      tone: 'primary',
    },
  ];

  // Narasi Data Storytelling Otomatis (ringkas, padat, dan langsung ke inti)
  const storyParagraphs = [];

  if (!hasAnyData) {
    storyParagraphs.push({
      heading: `Belum Ada Data pada ${periodTitle}`,
      body: `Belum ada laporan pemasukan maupun pengeluaran yang disimpan untuk ${periodTitle}.`,
    });
  } else {
    // 1. Kondisi Kas Periode
    let overview;
    if (local != null && expense != null) {
      const statusText =
        netDiff > 0
          ? `surplus ${money(netDiff)}`
          : netDiff < 0
          ? `defisit ${money(Math.abs(netDiff))}`
          : 'kondisi impas';
      overview = `Pada ${periodTitle}, pemasukan Huria tercatat ${money(local)} dan pengeluaran ${money(expense)} (${statusText}), dengan saldo kas akhir ${money(cash)}.`;
    } else if (local != null) {
      overview = `Pada ${periodTitle}, pemasukan Huria tercatat ${money(local)} (total jemaat ${money(gross)}), sedangkan pengeluaran belum dilaporkan.`;
    } else {
      overview = `Pada ${periodTitle}, pengeluaran tercatat ${money(expense)}, sedangkan pemasukan belum dilaporkan.`;
    }
    storyParagraphs.push({ heading: '1. Kondisi Kas Periode', body: overview });

    // 2. Tren Periode & Antarbulan
    const trendParts = [];
    if (weeklyAnalysis?.incomeStats?.highest) {
      const dir =
        weeklyAnalysis.incomeTrend.status === 'up'
          ? 'naik'
          : weeklyAnalysis.incomeTrend.status === 'down'
          ? 'turun'
          : 'stabil';
      trendParts.push(
        weeklyAnalysis.incomeStats.count >= 2
          ? `Pemasukan mingguan terakhir ${dir}, dengan puncak di ${weeklyAnalysis.incomeStats.highest.label} (${money(weeklyAnalysis.incomeStats.highest.value)}).`
          : `Pemasukan baru tercatat di ${weeklyAnalysis.incomeStats.highest.label} (${money(weeklyAnalysis.incomeStats.highest.value)}).`
      );
    }
    if (monthlyAnalysis?.currentVsPrev?.incomeDelta != null) {
      const cmp = monthlyAnalysis.currentVsPrev;
      const dir = cmp.incomeDelta > 0 ? 'naik' : cmp.incomeDelta < 0 ? 'turun' : 'sama';
      trendParts.push(
        cmp.incomeDelta === 0
          ? `Total bulan ini sama dengan ${cmp.prevMonth}.`
          : `Dibanding ${cmp.prevMonth}, pemasukan bulan ini ${dir} ${money(Math.abs(cmp.incomeDelta))}.`
      );
    }
    if (monthlyAnalysis?.hasMultipleIncomeMonths && monthlyAnalysis.incomeExtremes) {
      trendParts.push(
        `Rekor bulanan tertinggi terjadi pada ${monthlyAnalysis.incomeExtremes.highest.fullLabel}.`
      );
    }
    storyParagraphs.push({
      heading: '2. Tren Mingguan & Bulanan',
      body: trendParts.join(' ') || 'Belum cukup data tren untuk dibandingkan.',
    });

    // 3. Penggerak Kategori & Distribusi Nominal
    const driverParts = [];
    if (categoryAnalysis?.topIncome && categoryAnalysis.totalIncome > 0) {
      driverParts.push(
        `Pemasukan ditopang ${categoryAnalysis.topIncome.name} (${categoryAnalysis.topIncome.share.toFixed(1).replace('.', ',')}%).`
      );
    }
    if (categoryAnalysis?.topExpense && categoryAnalysis.totalExpense > 0) {
      driverParts.push(
        `Pengeluaran terbesar pada ${categoryAnalysis.topExpense.name} (${categoryAnalysis.topExpense.share.toFixed(1).replace('.', ',')}%).`
      );
    }
    if (histogramAnalysis?.modalBin) {
      driverParts.push(
        `Pos positif kategori-minggu paling sering berada di rentang ${histogramAnalysis.modalBin.rangeLabel}.`
      );
    }
    storyParagraphs.push({
      heading: '3. Kategori & Distribusi Nominal',
      body: driverParts.join(' ') || 'Belum ada rincian pos kategori-minggu pada periode ini.',
    });
  }

  return {
    hasAnyData,
    netDiff,
    insights,
    interestingFindings,
    storyParagraphs,
  };
}
