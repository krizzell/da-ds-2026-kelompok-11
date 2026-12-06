import { useState, useEffect, useCallback } from 'react';
import { Building2, Landmark, Wallet } from 'lucide-react';
import { useAuth } from '../context/AuthContext';
import { getPusat, errorText } from '../api/keuanganApi';
import { Sidebar } from '../components/pusat/Sidebar';
import { Card, Input, Button, Table, TableHeader, TableBody, TableRow, TableHead, TableCell, Badge } from '../components/ui';
import { PageHeading, Loading, Problem, KPI } from '../components/huria/keuangan/Shared';
import { MasterDirectory } from '../components/wilayah/MasterDirectory';
import { wibMonth, money, sumKnown, monthLabel } from '../lib/keuangan';
export default function PusatTransisiLayout() {
    const { logout } = useAuth(), [month, setMonth] = useState(wibMonth), [collapsed, setCollapsed] = useState(false), [mobile, setMobile] = useState(false), [path, setPath] = useState('/'), [retry, setRetry] = useState(0), [state, setState] = useState({ key: '', rows: [], error: '' });
    const navigate = useCallback(p => { const next = p.startsWith('/wilayah') ? p : '/'; window.history.pushState({}, '', `/pusat${next === '/' ? '' : next}`); setPath(next); }, []);
    useEffect(() => { const sync = () => { const p = window.location.pathname.replace(/^\/pusat(?=\/|$)/, ''); setPath(p.startsWith('/wilayah') ? p : '/'); if (!window.location.pathname.startsWith('/pusat'))
        window.history.replaceState({}, '', '/pusat'); }; sync(); window.addEventListener('popstate', sync); return () => window.removeEventListener('popstate', sync); }, []);
    const key = `${month}:${retry}`;
    useEffect(() => { let live = true; getPusat(month).then(rows => { if (live)
        setState({ key, rows, error: '' }); }).catch(e => { if (live)
        setState({ key, rows: [], error: errorText(e) }); }); return () => { live = false; }; }, [month, key]);
    const rows = state.key === key ? state.rows : [], active = path.startsWith('/wilayah') ? 'perbandingan' : 'dashboard';
    return <div className="min-h-screen flex bg-canvas font-sans text-ink">
      <Sidebar availableTabs={['dashboard', 'perbandingan']} activeTab={active} onSelectTab={t => navigate(t === 'perbandingan' ? '/wilayah' : '/')} isCollapsed={collapsed} onToggleCollapse={() => setCollapsed(v => !v)} isMobileOpen={mobile} onCloseMobile={() => setMobile(false)}/>
      <div className="flex-1 min-w-0">
        <header className="flex items-center justify-between gap-2 p-4 bg-surface border-b border-line sticky top-0 z-30">
          <div className="flex gap-2 items-center">
            <Button variant="outline" className="md:hidden" onClick={() => setMobile(true)}>Menu</Button>
            <b>Pusat HKBP / {active === 'dashboard' ? 'Rekap transisi' : 'Wilayah'}</b>
          </div>
          <Button variant="outline" onClick={logout}>Keluar</Button>
        </header>
        <main className="p-5 sm:p-7 lg:p-8 flex flex-col gap-5">
          <div className="rounded-xl border border-primary-100 bg-primary-50 p-4 text-sm text-primary">Workspace transisi. Fitur Pusat lengkap belum dikembangkan; API lama tidak diaktifkan oleh backend baru. Data finansial berikut adalah simulasi.</div>
          {active === 'perbandingan' ? <MasterDirectory key={path} path={path} onNavigate={navigate}/> : <>
            <PageHeading title="Rekap Alokasi Pusat" subtitle="Rekap dua Huria yang memiliki data simulasi. Alokasi tidak sama dengan pembayaran setoran." actions={<Input type="month" aria-label="Bulan" min="2024-01" max={wibMonth()} value={month} onChange={e => { if (e.target.value)
        setMonth(e.target.value); }}/>}/>
            <h2 className="font-bold text-lg">{monthLabel(month)}</h2>
            {state.key !== key ? <Loading /> : state.error ? <Problem error={state.error} retry={() => setRetry(n => n + 1)}/> : <>
                  <div className="grid sm:grid-cols-3 gap-4">
                    <KPI label="Huria tersedia" value={rows.length} icon={Building2}/>
                    <KPI label="Total pemasukan tercatat" value={money(sumKnown(rows.map(r => r.gross)))} icon={Wallet}/>
                    <KPI primary label="Alokasi Pusat tercatat" value={money(sumKnown(rows.map(r => r.central)))} icon={Landmark}/>
                  </div>
                  <Card><Table>
                      <TableHeader><TableRow>{['Huria', 'Total pemasukan', 'Bagian Huria', 'Alokasi Pusat', 'Laporan pemasukan', 'Status'].map(h => <TableHead key={h}>{h}</TableHead>)}</TableRow></TableHeader>
                      <TableBody>{rows.map(r => <TableRow key={r.id}>
                          <TableCell>{r.huria}</TableCell>
                          <TableCell>{money(r.gross)}</TableCell>
                          <TableCell>{money(r.local)}</TableCell>
                          <TableCell>{money(r.central)}</TableCell>
                          <TableCell>{r.reported}/{r.expected}</TableCell>
                          <TableCell><Badge variant={r.closed ? 'muted' : 'primary'}>{r.closed ? 'Ditutup' : 'Terbuka'}</Badge></TableCell>
                        </TableRow>)}</TableBody>
                    </Table></Card>
                </>}
          </>}
        </main>
      </div>
    </div>;
}
