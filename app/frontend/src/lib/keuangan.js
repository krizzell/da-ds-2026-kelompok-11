export const INCOME = 'PEMASUKAN';
export const EXPENSE = 'PENGELUARAN';
export const MAX_MONEY = 1000000000000;
export const kindLabel = kind => kind === INCOME ? 'Pemasukan' : 'Pengeluaran';
export const money = n => n == null ? '—' : `Rp ${Number(n).toLocaleString('id-ID')}`;
export const percent = n => n == null ? '—' : `${Number(n).toLocaleString('id-ID', { maximumFractionDigits: 1 })}%`;
export const monthLabel = month => new Date(`${month}-01T00:00:00Z`).toLocaleDateString('id-ID', { month: 'long', year: 'numeric', timeZone: 'UTC' });
export const dateLabel = day => day ? new Date(`${day.slice(0, 10)}T00:00:00Z`).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }) : '—';
export const wibMonth = () => new Intl.DateTimeFormat('sv-SE', { timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit' }).format(new Date());
export const statusLabel = value => ({ SEDANG_BERJALAN: 'Sedang berjalan', MENUNGGU_LAPORAN: 'Menunggu laporan', JATUH_TEMPO: 'Jatuh tempo', TERLAMBAT_BELUM_LAPOR: 'Terlambat · belum lapor', TERLAMBAT_SUDAH_LAPOR: 'Terlambat · sudah lapor', TEPAT_WAKTU: 'Tepat waktu', WAKTU_TIDAK_VALID: 'Waktu tidak valid' }[value] || value || '—');
export const statusVariant = value => value === 'TEPAT_WAKTU' ? 'success' : value?.startsWith('TERLAMBAT') ? 'danger' : (value === 'JATUH_TEMPO' || value === 'SEDANG_BERJALAN') ? 'warning' : 'muted';
export const activeAt = (c, week) => c.from <= week && (!c.until || week < c.until);
export const sumKnown = values => values.some(v => v != null) ? values.reduce((s, v) => s + (v ?? 0), 0) : null;
export function moneyInput(value, max = MAX_MONEY) {
    const n = Number(value);
    return Number.isFinite(n) ? Math.min(max, Math.max(0, Math.floor(n))) : 0;
}
export function draftRows(categories, oldRows = [], kind, weeks) {
    const old = new Map((oldRows || []).map(r => [r.categoryId, r]));
    return (categories || []).filter(c => c.kind === kind && (weeks.some(w => activeAt(c, w)) || old.has(c.id)))
        .map(c => { const r = old.get(c.id); return { id: c.id, name: r?.name ?? c.name, group: r?.group ?? c.group, checked: r?.checked ?? false, amount: r?.amount ?? 0 }; });
}
export const payloadRows = rows => rows.map(({ id, checked, amount }) => ({ id, checked, amount: checked ? moneyInput(amount) : 0 }));
export function chartMatrix(series) {
    const periods = [...new Set(series.flatMap(s => s.points.map(p => p.period)))].sort();
    const maps = series.map(s => new Map(s.points.map(p => [p.period, p])));
    const definitions = series.map((s, i) => ({ key: `s${i}`, label: s.name, color: `var(--color-chart-${i % 6 + 1})` }));
    return { definitions, data: periods.map(period => {
            const row = { label: period, key: period, __observations: {} };
            maps.forEach((map, i) => { const point = map.get(period); row[`s${i}`] = point?.value ?? null; row.__observations[`s${i}`] = point?.reported ?? 0; });
            return row;
        }) };
}
export function maxBudgetFor(rows, id, actual, oldReserve, available) {
    const other = rows.filter(r => r.id !== id).reduce((sum, r) => sum + Math.max(0, (r.checked ? r.amount : 0) - (actual[r.id] || 0)), 0);
    return Math.max(0, Math.min(MAX_MONEY, available + oldReserve - other + (actual[id] || 0)));
}
export const validRange = (from, to, start, today) => /^\d{4}-\d{2}$/.test(from) && /^\d{4}-\d{2}$/.test(to) && from >= start && to <= today && from <= to;
export const EXPORT_COLUMNS = {
    ringkasan: ['Periode', 'Sumber', 'Status', 'Saldo awal', 'Total pemasukan', 'Bagian Huria', 'Alokasi Pusat', 'Pengeluaran', 'Uang kas', 'Laporan pemasukan', 'Laporan pengeluaran', 'Minggu'],
    mingguan: ['Periode', 'Minggu', 'Tanggal akhir', 'Jenis', 'ID kategori', 'Kategori', 'Kelompok', 'Nominal', 'Huria 45%', 'Pusat 55%', 'Status'],
    anggaran: ['Periode', 'Jenis', 'ID kategori', 'Kategori', 'Kelompok', 'Target atau anggaran', 'Realisasi', 'Persentase', 'Selisih'],
    pelaporan: ['Periode', 'Minggu', 'Awal', 'Akhir', 'Tenggat', 'Jenis', 'Status', 'Pertama disimpan'],
};
