import { useState } from 'react';
import { FileSpreadsheet, ArrowUpDown, Wallet } from 'lucide-react';
import { Card, Button, Input, Table, TableHeader, TableBody, TableRow, TableHead, TableCell, Pagination } from '../../components/ui';
import { useKeuangan, useMonth } from '../../context/KeuanganContext';
import { PageHeading, KindTabs, Problem, Loading, Empty, KPI, RealizationTable } from '../../components/huria/keuangan/Shared';
import { CategoryChecklist } from '../../components/huria/keuangan/CategoryChecklist';
import { SeriesControls, useSeriesRequest, useSeriesData } from '../../components/huria/keuangan/SeriesControls';
import { ExportDialog } from '../../components/huria/keuangan/ExportDialog';
import { money, sumKnown, dateLabel, monthLabel, INCOME } from '../../lib/keuangan';
export function DataTabelPage() {
    const q = useSeriesRequest('week');
    const { series, loading, error, retry } = useSeriesData({ ...q.request, mode: q.mode === 'year' ? 'month' : q.mode }, q.rangeOk);
    const [exportOpen, setExportOpen] = useState(false), [search, setSearch] = useState(''), [sort, setSort] = useState('name'), [page, setPage] = useState(1), [showFilters, setShowFilters] = useState(true);
    const periods = [...new Set(series.flatMap(s => s.points.map(p => p.period)))].sort();
    const visible = series.filter(s => s.name.toLowerCase().includes(search.toLowerCase())).sort((a, b) => sort === 'total' ? (sumKnown(b.points.map(p => p.value)) ?? -1) - (sumKnown(a.points.map(p => p.value)) ?? -1) : a.name.localeCompare(b.name, 'id'));
    const pages = Math.max(1, Math.ceil(visible.length / 12)), current = Math.min(page, pages);
    const periodLabel = p => p.length === 10 ? dateLabel(p) : monthLabel(p);
    const singleMonth = q.rangeOk && q.from === q.to;
    return <>
      <PageHeading title="Data Tabel & Rekap" subtitle="Laporan keuangan mingguan, bulanan, dan tahunan. Pilih kategori serta rentang periode; unduh Excel dengan kolom pilihan." actions={<Button onClick={() => setExportOpen(true)}><FileSpreadsheet className="w-4 h-4"/>Custom Export Excel</Button>}/>
    
      {singleMonth && <CashStrip month={q.from}/>}
    
      <Card className="rounded-2xl space-y-4">
        <div className="flex flex-wrap gap-2 items-center justify-between">
          <KindTabs value={q.kind} onChange={q.changeKind}/>
          <Button variant="outline" onClick={() => setShowFilters(v => !v)}>{showFilters ? 'Sembunyikan' : 'Tampilkan'} filter</Button>
        </div>
        {showFilters && <div className="grid lg:grid-cols-[260px_1fr] gap-4 border-t border-line pt-4">
          <div className="border-r border-line pr-3">
            <h3 className="font-bold text-sm mb-2">Kategori</h3>
            <CategoryChecklist categories={q.categories} selected={q.ids} onChange={q.setSelection}/>
          </div>
          <div>
            <SeriesControls q={q}/>
            <p className="mt-3 text-xs text-muted">Mode Tahunan menampilkan kolom bulan dalam rentang yang dipilih. Pilih Januari sampai Desember untuk satu tahun lengkap.</p>
          </div>
        </div>}
      </Card>
    
      <Card className="rounded-2xl space-y-4">
        <div className="flex flex-wrap justify-between items-center gap-2">
          <div>
            <h2 className="text-lg font-bold">{q.mode === 'week' ? 'Rekap mingguan' : q.mode === 'month' ? 'Rekap bulanan' : 'Rekap tahunan per bulan'}</h2>
            <p className="text-xs text-muted">{q.from} — {q.to} · {q.ids.length} kategori dipilih</p>
          </div>
          <div className="flex gap-2">
            <Input placeholder="Cari baris kategori" value={search} onChange={e => { setSearch(e.target.value); setPage(1); }}/>
            <Button variant="outline" onClick={() => setSort(v => v === 'name' ? 'total' : 'name')}>
              <ArrowUpDown className="w-4 h-4"/>
              {sort === 'name' ? 'Nama' : 'Total'}
            </Button>
          </div>
        </div>
        <Problem error={error} retry={retry}/>
        {loading ? <Loading /> : !error && (visible.length ? <Table className="min-w-max">
          <TableHeader><TableRow>
              <TableHead className="sticky left-0 bg-primary-50">Kategori</TableHead>
              {periods.map(p => <TableHead key={p} className="text-right whitespace-nowrap">{periodLabel(p)}</TableHead>)}
              <TableHead className="text-right">Total</TableHead>
            </TableRow></TableHeader>
          <TableBody>
            {visible.slice((current - 1) * 12, current * 12).map(s => { const map = new Map(s.points.map(p => [p.period, p])); return <TableRow key={s.id}>
              <TableCell className="sticky left-0 bg-surface font-semibold min-w-44">
                {s.name}
                <div className="text-xs text-muted">{s.group}</div>
              </TableCell>
              {periods.map(p => { const pt = map.get(p); return <TableCell key={p} className="text-right whitespace-nowrap" title={pt ? `${pt.reported}/${pt.expected} observasi` : 'Tidak tersedia'}>
                {money(pt?.value)}
                {pt?.value != null && pt.reported < pt.expected && <span className="text-warning text-xs"> *</span>}
              </TableCell>; })}
              <TableCell className="text-right whitespace-nowrap font-bold">{money(sumKnown(s.points.map(p => p.value)))}</TableCell>
            </TableRow>; })}
            <TableRow className="bg-primary-50 font-bold">
              <TableCell>Total hasil filter</TableCell>
              {periods.map(p => <TableCell key={p} className="text-right whitespace-nowrap">{money(sumKnown(visible.map(s => s.points.find(x => x.period === p)?.value)))}</TableCell>)}
              <TableCell className="text-right">{money(sumKnown(visible.flatMap(s => s.points.map(p => p.value))))}</TableCell>
            </TableRow>
          </TableBody>
        </Table> : <Empty>Pilih kategori atau ubah filter untuk melihat data.</Empty>)}
        <p className="text-xs text-muted">— = belum dilaporkan atau belum berlaku; Rp0 = nilai nol tercatat. * = periode parsial. Total menjumlahkan hanya nilai yang tersedia.</p>
        <Pagination currentPage={current} totalPages={pages} onPageChange={setPage}/>
      </Card>
    
      {singleMonth && q.mode === 'month' && <MonthlyRealization month={q.from} kind={q.kind} ids={q.ids.filter(id => visible.some(s => s.id === id))}/>}
    
      {exportOpen && <ExportDialog request={{ ...q.request, categoryIds: q.ids.filter(id => !search || visible.some(s => s.id === id)) }} onClose={() => setExportOpen(false)}/>}
  
    </>;
}
function CashStrip({ month }) { const { value, error, loading, retry } = useMonth(month); const s = value?.summary; return loading ? <Loading /> : error ? <Problem error={error} retry={retry}/> : s && <div className="grid sm:grid-cols-2 xl:grid-cols-4 gap-4">
  <KPI label="Uang kas awal" value={money(s.opening)} icon={Wallet}/>
  <KPI label="Pemasukan Huria" value={money(s.local)}/>
  <KPI label="Pengeluaran" value={money(s.expense)}/>
  <KPI primary label="Uang kas akhir" value={money(s.cash)} note={monthLabel(month)}/>
</div>; }
function MonthlyRealization({ month, kind, ids }) { const { value, error, loading, retry } = useMonth(month); return <Card>
  <h2 className="font-bold text-lg mb-3">Realisasi {kind === INCOME ? 'target' : 'anggaran'} · {monthLabel(month)}</h2>
  {loading ? <Loading /> : error ? <Problem error={error} retry={retry}/> : <RealizationTable categories={(value?.summary.categories || []).filter(r => ids.includes(r.category.id))} kind={kind}/>}
</Card>; }
