import {localDatasetView} from '../../lib/finalFinance.js';
import { useState, useMemo } from 'react';
import { FileSpreadsheet, ArrowUpDown, Wallet, Info } from 'lucide-react';
import { Card, Button, Input, Table, TableHeader, TableBody, TableRow, TableHead, TableCell, Pagination } from '../../components/ui';
import {useQuery} from '../../components/final/Shared.jsx';
import {qs,HURIA} from '../../api/finalApi.js';
import { KindTabs, Problem, Loading, Empty, KPI } from '../../components/final/Presentation';
import {Heading} from '../../components/final/Shared.jsx'
import {WithFinance,useLocalDataset,CategoryFilter,SeriesControls,ExportSelection} from '../../components/final/StudioData.jsx';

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
      mingguKe: mode === 'year' ? 'Rekap Tahunan' : 'Rekap Bulanan',
    };
  }

  return {
    label: period,
    bulan: period,
    mingguKe: mode === 'year' ? 'Rekap Tahunan' : 'Rekap Bulanan',
  };
}

export function DataTabelPage() {
  return <WithFinance>{state=><TableWorkspace state={state}/>}</WithFinance>
}
function TableWorkspace({state}) {
  const q=useLocalDataset(state), {series,loading,error,retry}=q;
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

  const exportRequest=search.trim()?{...q.request,categoryIds:visible.map(s=>s.id)}:q.request;
  const exportData=useQuery(HURIA+'/dataset',exportRequest,Boolean(exportOpen&&q.view&&search.trim()));
  const filteredExport=search.trim()?(exportData.data&&localDatasetView(exportData.data)):q.view;
  const pages = Math.max(1, Math.ceil(visible.length / 12));
  const current = Math.min(page, pages);
  const singleMonth = q.rangeOk && q.from.slice(0,7) === q.to.slice(0,7);

  return (
    <>
      <div className="sticky top-16 z-20 bg-canvas flex flex-col gap-6 -mx-5 px-5 sm:-mx-7 sm:px-7 lg:-mx-8 lg:px-8 pt-2 -mt-2 pb-4 -mb-4">
        <Heading title="Data Tabel & Rekap" detail="Pilih kategori, periode, dan dasar nominal.">
          <Button disabled={!q.view} onClick={()=>setExportOpen(true)}><FileSpreadsheet className="w-4 h-4"/>Custom Export Excel</Button>
        </Heading>
        {singleMonth && <CashStrip month={q.from.slice(0,7)} />}
      </div>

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
              <CategoryFilter q={q}/>
            </div>
            <div>
              <SeriesControls q={q} />
              <Button size="sm" variant="ghost" onClick={()=>{q.reset();setSearch('');setPage(1)}}>Reset filter</Button>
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
                : 'Rekap tahunan'}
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

        <p className="text-sm text-muted">Total kategori terpilih · <strong>{money(q.view?.total.value)}</strong></p>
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
                  const grpBadge = s.group;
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

      {exportOpen && exportData.error&&<Problem error={exportData.error} retry={exportData.reload}/>}
      {exportOpen && filteredExport && q.view && (filteredExport.version!==q.view.version?<Problem error="Versi data berubah. Muat ulang tabel." retry={()=>{setExportOpen(false);q.retry()}}/>:<ExportSelection view={filteredExport} request={exportRequest} onClose={()=>setExportOpen(false)}/>)}
    </>
  );
}

function CashStrip({ month }) {
  const {data:value,error,loading,reload:retry}=useQuery(qs(HURIA+'/dashboard',{month}));
  const s = value?.dashboard.month;
  return loading ? (
    <Loading />
  ) : error ? (
    <Problem error={error} retry={retry} />
  ) : (
    s && (
      <div className="grid grid-cols-2 xl:grid-cols-4 gap-4 kf-sticky-cash">
        <KPI label="Uang kas awal" value={money(s.opening)} icon={Wallet} />
        <KPI label="Pemasukan Huria" value={money(s.local)} />
        <KPI label="Pengeluaran" value={money(s.expense)} />
        <KPI primary label="Uang kas akhir" value={money(s.recordedCash)} note={monthLabel(month)} />
      </div>
    )
  );
}

