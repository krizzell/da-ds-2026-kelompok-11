import { useState, useEffect } from 'react';
import { Building2, Network, Church } from 'lucide-react';
import { getHierarchy, errorText } from '../../api/keuanganApi';
import { useAuth } from '../../context/AuthContext';
import { WilayahHeader } from './WilayahHeader';
import { WilayahCard } from './WilayahCard';
import { WilayahTable } from './WilayahTable';
import { ListControls } from './ListControls';
import { Pagination } from './Pagination';
import { Card, Button, Badge } from '../ui';
import { KPI, Problem, Loading, Empty } from '../huria/keuangan/Shared';
import { exportToExcel } from '../../utils/excelExporter';
export function MasterDirectory({ path = '/wilayah', onNavigate }) {
    const [state, setState] = useState({ value: null, error: '' }), [retry, setRetry] = useState(0);
    useEffect(() => { let live = true; getHierarchy().then(value => { if (live)
        setState({ value, error: '' }); }).catch(e => { if (live)
        setState({ value: null, error: errorText(e) }); }); return () => { live = false; }; }, [retry]);
    if (state.error)
        return <Problem error={state.error} retry={() => { setState({ value: null, error: '' }); setRetry(n => n + 1); }}/>;
    if (!state.value)
        return <Loading text="Memuat master wilayah HKBP..."/>;
    return <Directory data={state.value} path={path} onNavigate={onNavigate}/>;
}
function Directory({ data, path, onNavigate }) {
    const { user } = useAuth();
    const [query, setQuery] = useState(''), [sort, setSort] = useState('kode-asc'), [view, setView] = useState('card'), [page, setPage] = useState(1);
    const match = path.match(/^\/wilayah\/(distrik|resort|huria)\/([^/]+)\/?$/);
    const level = match?.[1], id = match?.[2];
    const h = level === 'huria' ? data.huria.find(n => n.id === id) : null;
    const r = level === 'resort' ? data.resorts.find(n => n.id === id) : h ? data.resorts.find(n => n.id === h.parent) : null;
    const d = level === 'distrik' ? data.districts.find(n => n.id === id) : r ? data.districts.find(n => n.id === r.parent) : null;
    const breadcrumbs = [{ label: 'Wilayah HKBP', href: '/wilayah' }];
    if (d)
        breadcrumbs.push({ label: d.name, href: `/wilayah/distrik/${d.id}` });
    if (r)
        breadcrumbs.push({ label: r.name, href: `/wilayah/resort/${r.id}` });
    if (h)
        breadcrumbs.push({ label: h.name }); // no legacy role clipping; this is public directory metadata only
    if (level && !(level === 'distrik' ? d : level === 'resort' ? r : h))
        return <Empty title="Wilayah tidak ditemukan"><Button onClick={() => onNavigate('/wilayah')}>Kembali ke daftar</Button></Empty>;
    if (h)
        return <>
          <WilayahHeader breadcrumbs={breadcrumbs} title={h.name} subtitle="Identitas master dari laporan sumber" onNavigate={onNavigate}/>
          <Card className="rounded-2xl">
            <div className="flex gap-3 items-center">
              <Church className="w-8 h-8 text-primary"/>
              <h2 className="font-bold text-lg">Profil Huria</h2>
              {user?.role === 'HURIA' && user.idHuria === h.id && <Badge variant="success">Huria akun Anda</Badge>}
            </div>
            <dl className="grid sm:grid-cols-2 gap-4 mt-6 text-sm">{[['ID internal', h.id], ['Nomor laporan', h.sourceNo], ['Distrik', d?.name], ['Resort', r?.name], ['Keterangan sumber', h.note || 'Tidak ada'], ['Status aktif', 'Belum diverifikasi']].map(([k, v]) => <div key={k}>
                <dt className="text-muted text-xs">{k}</dt>
                <dd className="font-semibold mt-1">{v || '—'}</dd>
              </div>)}</dl>
            {h.duplicate && <p className="mt-4 text-warning text-sm">Nama hierarki berulang pada sumber; record dipertahankan dengan ID berbeda.</p>}
            <p className="text-sm text-muted mt-5">Master ini tidak memuat jumlah jemaat, pimpinan, atau data keuangan gereja lain.</p>
            {user?.role === 'HURIA' && user.idHuria === h.id && <Button className="mt-4" onClick={() => onNavigate('/')}>Buka Dashboard Huria</Button>}
          </Card>
        </>;
    const childLevel = level === 'resort' ? 'huria' : level === 'distrik' ? 'resort' : 'distrik';
    const nodes = childLevel === 'distrik' ? data.districts : childLevel === 'resort' ? data.resorts.filter(n => n.parent === id) : data.huria.filter(n => n.parent === id);
    const children = childLevel === 'distrik' ? data.resorts : childLevel === 'resort' ? data.huria : [];
    const counts = new Map();
    children.forEach(n => counts.set(n.parent, (counts.get(n.parent) || 0) + 1));
    const items = nodes.map(n => ({ ...n, nama: n.name, kode: n.id, jumlahAnak: counts.get(n.id) || 0 })).filter(n => `${n.name} ${n.id} ${n.sourceNo || ''}`.toLowerCase().includes(query.toLowerCase())).sort((a, b) => sort === 'nama-asc' ? a.nama.localeCompare(b.nama, 'id') : sort === 'nama-desc' ? b.nama.localeCompare(a.nama, 'id') : a.id.localeCompare(b.id, 'id', { numeric: true }));
    const limit = 24, current = Math.min(page, Math.max(1, Math.ceil(items.length / limit))), shown = items.slice((current - 1) * limit, current * limit);
    const download = () => exportToExcel({ filename: `HKBP_Wilayah_${childLevel}.xlsx`, sheets: [{ name: 'Master wilayah', rows: [['ID internal', 'Nama', 'ID induk', 'No. laporan', 'Jumlah anak', 'Keterangan sumber'], ...items.map(n => [n.id, n.name, n.parent, n.sourceNo || '', childLevel === 'huria' ? null : n.jumlahAnak, n.note || ''])] }, { name: 'Informasi', rows: [[data.source], ['Jumlah record sesuai filter', items.length]] }] });
    return <>
      <WilayahHeader breadcrumbs={breadcrumbs} title={r?.name || d?.name || 'Wilayah HKBP'} subtitle={`${nodes.length} ${childLevel} dalam cakupan`} onNavigate={onNavigate} onExport={download}/>
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <KPI primary label="Label distrik" value={data.districts.length.toLocaleString('id-ID')} icon={Building2}/>
        <KPI label="Resort" value={data.resorts.length.toLocaleString('id-ID')} icon={Network}/>
        <KPI label="Baris unit Huria" value={data.huria.length.toLocaleString('id-ID')} icon={Church}/>
      </div>
      <p className="text-xs text-muted">{data.source}. Jumlah ini adalah record sumber, bukan jumlah gereja aktif terverifikasi.</p>
      <ListControls directoryOnly searchQuery={query} onSearchChange={v => { setQuery(v); setPage(1); }} onResetSearch={() => { setQuery(''); setPage(1); }} sort={sort} onSortChange={v => { setSort(v); setPage(1); }} status="semua" view={view} onViewChange={setView} totalResults={items.length}/>
      {shown.length ? view === 'table' ? <WilayahTable directoryOnly items={shown} level={childLevel} onNavigate={onNavigate}/> : <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">{shown.map(item => <WilayahCard directoryOnly key={item.id} item={item} level={childLevel} onNavigate={onNavigate}/>)}</div> : <Empty>Tidak ada wilayah sesuai pencarian.</Empty>}
      <Pagination currentPage={current} pageSize={limit} totalItems={items.length} onPageChange={setPage}/>
    </>;
}
