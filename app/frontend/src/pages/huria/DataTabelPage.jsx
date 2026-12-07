import { useState, useMemo } from 'react';
import { FileSpreadsheet, ArrowUpDown, Wallet, Info } from 'lucide-react';
import { Card, Button, Input, Table, TableHeader, TableBody, TableRow, TableHead, TableCell, Pagination } from '../../components/ui';
import { useKeuangan, useMonth } from '../../context/KeuanganContext';
import { PageHeading, KindTabs, Problem, Loading, Empty, KPI, RealizationTable } from '../../components/huria/keuangan/Shared';
import { CategoryChecklist } from '../../components/huria/keuangan/CategoryChecklist';
import { SeriesControls, useSeriesRequest, useSeriesData } from '../../components/huria/keuangan/SeriesControls';
import { ExportDialog } from '../../components/huria/keuangan/ExportDialog';
import { money, sumKnown, dateLabel, monthLabel, INCOME } from '../../lib/keuangan';

const BULAN_ID = [
  'Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni',
  'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember',
];

function getIsoWeekNumber(dateStr) {
  if (!dateStr || !/^\d{4}-\d{2}-\d{2}$/.test(dateStr)) return null;
  const [y, m, d] = dateStr.split('-').map(Number);
  const utcDate = new Date(Date.UTC(y, m - 1, d));
  const dayNum = utcDate.getUTCDay() || 7;
  utcDate.setUTCDate(utcDate.getUTCDate() + 4 - dayNum);
  const yearStart = new Date(Date.UTC(utcDate.getUTCFullYear(), 0, 1));
  return Math.ceil((((utcDate - yearStart) / 86400000) + 1) / 7);
}

function formatPeriodWithTimeMeta(period, mode) {
  if (!period) return { label: '-', bulan: '-', mingguKe: '-' };

  if (/^\d{4}-\d{2}-\d{2}$/.test(period)) {
    const year = period.substring(0, 4);
    const monthIdx = parseInt(period.substring(5, 7), 10) - 1;
    const bulan = monthIdx >= 0 && monthIdx < 12 ? `${BULAN_ID[monthIdx]} ${year}` : period.substring(0, 7);
    const weekNum = getIsoWeekNumber(period);
    const mingguKe = weekNum ? `Minggu ke-${weekNum} (${year})` : 'Mingguan';
    return { label: dateLabel(period), bulan, mingguKe };
  }

  if (/^\d{4}-\d{2}$/.test(period)) {
    const year = period.substring(0, 4);
    const monthIdx = parseInt(period.substring(5, 7), 10) - 1;
    const bulan = monthIdx >= 0 && monthIdx < 12 ? `${BULAN_ID[monthIdx]} ${year}` : monthLabel(period);
    return {
      label: monthLabel(period),
      bulan,
      mingguKe: mode === 'week' ? 'Rekap Mingguan' : 'Rekap Bulanan',
    };
  }

  return {
    label: period,
    bulan: period,
    mingguKe: mode === 'week' ? 'Rekap Mingguan' : 'Rekap Bulanan',
  };
}

function classifyPeleanGroup(seriesItem) {
  const text = `${seriesItem?.name || ''} ${seriesItem?.group || ''} ${seriesItem?.id || ''}`.toLowerCase();
  if (text.includes('1a') || text.includes('1b') || text.includes('pelean 1') || text.includes('pelean i')) {
    return 'PELEAN_1';
  }
  if (text.includes('2a') || text.includes('2b') || text.includes('pelean 2') || text.includes('pelean ii')) {
    return 'PELEAN_2';
  }
  return 'OTHER';
}

export function DataTabelPage() {
  const q = useSeriesRequest('week');
  const { series, loading, error, retry } = useSeriesData(
    { ...q.request, mode: q.mode === 'year' ? 'month' : q.mode },
    q.rangeOk
  );
  const [exportOpen, setExportOpen] = useState(false);
  const [search, setSearch] = useState('');
  const [sort, setSort] = useState('name');
  const [page, setPage] = useState(1);
  const [showFilters, setShowFilters] = useState(true);

  const periods = useMemo(
    () => [...new Set(series.flatMap((s) => s.points.map((p) => p.period)))].sort(),
    [series]
  );

  const periodMetaList = useMemo(
    () => periods.map((p) => ({ period: p, ...formatPeriodWithTimeMeta(p, q.mode) })),
    [periods, q.mode]
  );

  const visible = useMemo(() => {
    return series
      .filter((s) => s.name.toLowerCase().includes(search.toLowerCase()))
      .sort((a, b) =>
        sort === 'total'
          ? (sumKnown(b.points.map((p) => p.value)) ?? -1) -
            (sumKnown(a.points.map((p) => p.value)) ?? -1)
          : a.name.localeCompare(b.name, 'id')
      );
  }, [series, search, sort]);

  const peleanSummary = useMemo(() => {
    let pelean1Sum = 0;
    let pelean2Sum = 0;
    let hasPelean1 = false;
    let hasPelean2 = false;

    visible.forEach((s) => {
      const grp = classifyPeleanGroup(s);
      const val = sumKnown(s.points.map((p) => p.value));
      if (val != null) {
        if (grp === 'PELEAN_1') {
          pelean1Sum += val;
          hasPelean1 = true;
        } else if (grp === 'PELEAN_2') {
          pelean2Sum += val;
          hasPelean2 = true;
        }
      }
    });

    return {
      pelean1: hasPelean1 ? pelean1Sum : null,
      pelean2: hasPelean2 ? pelean2Sum : null,
    };
  }, [visible]);

  const tableDescription = useMemo(() => {
    if (q.mode === 'week') {
      return {
        title: 'Keterangan Rekap Mingguan Huria',
        desc: 'Menampilkan nilai per kategori pada tiap periode mingguan (Tanggal, Bulan, dan Minggu ke-) dalam rentang yang dipilih. Pelean 1 (1a & 1b) diperuntukkan bagi Pusat, sedangkan Pelean 2 (2a & 2b) diperuntukkan bagi Huria & Pendidikan.',
        timeInfo: `Rentang: ${q.from || '-'} s/d ${q.to || '-'} · ${periods.length} kolom periode terdeteksi`,
      };
    }
    if (q.mode === 'month') {
      return {
        title: 'Keterangan Rekap Bulanan Huria',
        desc: 'Menampilkan akumulasi nilai per kategori berdasarkan Bulan periode laporan, dengan pemisahan kategori Pelean 1 (Pusat) dan Pelean 2 (Huria & Pendidikan) serta informasi waktu yang konsisten saat diekspor ke Excel.',
        timeInfo: `Rentang Bulan: ${q.from || '-'} s/d ${q.to || '-'} · ${periods.length} bulan terdeteksi`,
      };
    }
    return {
      title: 'Keterangan Rekap Tahunan per Bulan Huria',
      desc: 'Menampilkan rincian bulanan dalam rentang tahun/bulan yang dipilih agar perbandingan antarbulan, Pelean 1, dan Pelean 2 terlihat jelas.',
      timeInfo: `Rentang: ${q.from || '-'} s/d ${q.to || '-'} · ${periods.length} kolom bulan`,
    };
  }, [q.mode, q.from, q.to, periods.length]);

  const pages = Math.max(1, Math.ceil(visible.length / 12));
  const current = Math.min(page, pages);
  const singleMonth = q.rangeOk && q.from === q.to;

  return (
    <>
      <PageHeading
        title="Data Tabel & Rekap"
        subtitle="Laporan keuangan mingguan, bulanan, dan tahunan Huria. Pilih kategori, tanggal/bulan/minggu, serta Pelean 1 & Pelean 2; unduh Excel dengan kolom pilihan."
        actions={
          <Button onClick={() => setExportOpen(true)}>
            <FileSpreadsheet className="w-4 h-4" />
            Custom Export Excel
          </Button>
        }
      />

      {singleMonth && <CashStrip month={q.from} />}

      <Card className="rounded-2xl space-y-4">
        <div className="flex flex-wrap gap-2 items-center justify-between">
          <KindTabs value={q.kind} onChange={q.changeKind} />
          <Button variant="outline" onClick={() => setShowFilters((v) => !v)}>
            {showFilters ? 'Sembunyikan' : 'Tampilkan'} filter
          </Button>
        </div>
        {showFilters && (
          <div className="grid lg:grid-cols-[260px_1fr] gap-4 border-t border-line pt-4">
            <div className="border-r border-line pr-3">
              <h3 className="font-bold text-sm mb-2">Kategori</h3>
              <CategoryChecklist
                categories={q.categories}
                selected={q.ids}
                onChange={q.setSelection}
              />
            </div>
            <div>
              <SeriesControls q={q} />
              <p className="mt-3 text-xs text-muted">
                Mode Tahunan menampilkan kolom bulan dalam rentang yang dipilih. Pilih Januari sampai Desember untuk satu tahun lengkap.
              </p>
            </div>
          </div>
        )}
      </Card>

      <Card className="rounded-2xl space-y-4">
        <div className="flex flex-wrap justify-between items-center gap-2">
          <div>
            <h2 className="text-lg font-bold">
              {q.mode === 'week'
                ? 'Rekap mingguan'
                : q.mode === 'month'
                ? 'Rekap bulanan'
                : 'Rekap tahunan per bulan'}
            </h2>
            <p className="text-xs text-muted">
              {q.from} — {q.to} · {q.ids.length} kategori dipilih
            </p>
          </div>
          <div className="flex gap-2">
            <Input
              placeholder="Cari baris kategori"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                setPage(1);
              }}
            />
            <Button variant="outline" onClick={() => setSort((v) => (v === 'name' ? 'total' : 'name'))}>
              <ArrowUpDown className="w-4 h-4" />
              {sort === 'name' ? 'Nama' : 'Total'}
            </Button>
          </div>
        </div>

        <div className="rounded-xl border border-primary-100 bg-primary-50/50 p-3.5 text-xs space-y-2">
          <div className="flex items-start gap-2">
            <Info className="w-4 h-4 text-primary shrink-0 mt-0.5" />
            <div className="space-y-1">
              <div className="font-bold text-ink">{tableDescription.title}</div>
              <p className="text-ink leading-relaxed">{tableDescription.desc}</p>
              <div className="text-[11px] font-semibold text-muted">{tableDescription.timeInfo}</div>
            </div>
          </div>

          <div className="grid sm:grid-cols-2 gap-2 pt-2 border-t border-primary-100/80">
            <div className="rounded-lg bg-surface px-3 py-2 border border-line">
              <div className="text-[11px] font-bold text-blue-700">Pelean 1 (1a + 1b · Pusat)</div>
              <div className="text-sm font-extrabold text-ink mt-0.5">{money(peleanSummary.pelean1)}</div>
            </div>
            <div className="rounded-lg bg-surface px-3 py-2 border border-line">
              <div className="text-[11px] font-bold text-emerald-700">Pelean 2 (2a + 2b · Huria & Pendidikan)</div>
              <div className="text-sm font-extrabold text-ink mt-0.5">{money(peleanSummary.pelean2)}</div>
            </div>
          </div>
        </div>

        <Problem error={error} retry={retry} />
        {loading ? (
          <Loading />
        ) : (
          !error &&
          (visible.length ? (
            <Table className="min-w-max">
              <TableHeader>
                <TableRow>
                  <TableHead className="sticky left-0 bg-primary-50">Kategori</TableHead>
                  {periodMetaList.map((pm) => (
                    <TableHead key={pm.period} className="text-right whitespace-nowrap">
                      <div>{pm.label}</div>
                      <div className="text-[10px] font-normal text-muted">
                        {pm.bulan} · {pm.mingguKe}
                      </div>
                    </TableHead>
                  ))}
                  <TableHead className="text-right">Total</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {visible.slice((current - 1) * 12, current * 12).map((s) => {
                  const map = new Map(s.points.map((p) => [p.period, p]));
                  const grp = classifyPeleanGroup(s);
                  const grpBadge =
                    grp === 'PELEAN_1'
                      ? 'Pelean 1 (Pusat)'
                      : grp === 'PELEAN_2'
                      ? 'Pelean 2 (Huria & Pend.)'
                      : s.group;
                  return (
                    <TableRow key={s.id}>
                      <TableCell className="sticky left-0 bg-surface font-semibold min-w-44">
                        {s.name}
                        <div className="text-xs text-muted">{grpBadge}</div>
                      </TableCell>
                      {periods.map((p) => {
                        const pt = map.get(p);
                        return (
                          <TableCell
                            key={p}
                            className="text-right whitespace-nowrap"
                            title={pt ? `${pt.reported}/${pt.expected} observasi` : 'Tidak tersedia'}
                          >
                            {money(pt?.value)}
                            {pt?.value != null && pt.reported < pt.expected && (
                              <span className="text-warning text-xs"> *</span>
                            )}
                          </TableCell>
                        );
                      })}
                      <TableCell className="text-right whitespace-nowrap font-bold">
                        {money(sumKnown(s.points.map((p) => p.value)))}
                      </TableCell>
                    </TableRow>
                  );
                })}
                <TableRow className="bg-primary-50 font-bold">
                  <TableCell>Total hasil filter</TableCell>
                  {periods.map((p) => (
                    <TableCell key={p} className="text-right whitespace-nowrap">
                      {money(sumKnown(visible.map((s) => s.points.find((x) => x.period === p)?.value)))}
                    </TableCell>
                  ))}
                  <TableCell className="text-right">
                    {money(sumKnown(visible.flatMap((s) => s.points.map((p) => p.value))))}
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
          ) : (
            <Empty>Pilih kategori atau ubah filter untuk melihat data.</Empty>
          ))
        )}
        <p className="text-xs text-muted">
          — = belum dilaporkan atau belum berlaku; Rp0 = nilai nol tercatat. * = periode parsial. Total menjumlahkan hanya nilai yang tersedia.
        </p>
        <Pagination currentPage={current} totalPages={pages} onPageChange={setPage} />
      </Card>

      {singleMonth && q.mode === 'month' && (
        <MonthlyRealization
          month={q.from}
          kind={q.kind}
          ids={q.ids.filter((id) => visible.some((s) => s.id === id))}
        />
      )}

      {exportOpen && (
        <ExportDialog
          request={{
            ...q.request,
            from: q.from,
            to: q.to,
            kind: q.kind,
            categories: q.categories,
            series,
            categoryIds: q.ids.filter((id) => !search || visible.some((s) => s.id === id)),
          }}
          onClose={() => setExportOpen(false)}
        />
      )}
    </>
  );
}

function CashStrip({ month }) {
  const { value, error, loading, retry } = useMonth(month);
  const s = value?.summary;
  return loading ? (
    <Loading />
  ) : error ? (
    <Problem error={error} retry={retry} />
  ) : (
    s && (
      <div className="grid sm:grid-cols-2 xl:grid-cols-4 gap-4">
        <KPI label="Uang kas awal" value={money(s.opening)} icon={Wallet} />
        <KPI label="Pemasukan Huria" value={money(s.local)} />
        <KPI label="Pengeluaran" value={money(s.expense)} />
        <KPI primary label="Uang kas akhir" value={money(s.cash)} note={monthLabel(month)} />
      </div>
    )
  );
}

function MonthlyRealization({ month, kind, ids }) {
  const { value, error, loading, retry } = useMonth(month);
  return (
    <Card>
      <h2 className="font-bold text-lg mb-3">
        Realisasi {kind === INCOME ? 'target' : 'anggaran'} · {monthLabel(month)}
      </h2>
      {loading ? (
        <Loading />
      ) : error ? (
        <Problem error={error} retry={retry} />
      ) : (
        <RealizationTable
          categories={(value?.summary.categories || []).filter((r) => ids.includes(r.category.id))}
          kind={kind}
        />
      )}
    </Card>
  );
}