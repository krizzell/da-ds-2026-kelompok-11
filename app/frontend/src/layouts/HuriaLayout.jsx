import { useState, useEffect, useCallback } from 'react';
import { Navbar } from '../components/huria/Navbar';
import { Sidebar } from '../components/huria/Sidebar';
import { KeuanganProvider, useKeuangan } from '../context/KeuanganContext';
import { Loading, Problem } from '../components/huria/keuangan/Shared';
import { DashboardPage } from '../pages/huria/DashboardPage';
import { StudioVisualisasiPage } from '../pages/huria/StudioVisualisasiPage';
import { DataTabelPage } from '../pages/huria/DataTabelPage';
import { KelolaKategoriPage } from '../pages/huria/KelolaKategoriPage';
import { KelolaKeuanganPage } from '../pages/huria/KelolaKeuanganPage';
import { AnggaranPage } from '../pages/huria/AnggaranPage';
import { WilayahLevelPage } from '../pages/huria/WilayahLevelPage';
import { ROLE_HURIA } from '../auth/roles';
import { localPath, rolePath, tabFor, ROUTES_HURIA } from '../auth/roleRoutes';
const titles = { dashboard: 'Dashboard Huria', tabel: 'Data Tabel', studio: 'Visualisasi', kategori: 'Kelola Kategori', keuangan: 'Kelola Keuangan', anggaran: 'Anggaran & Target', perbandingan: 'Wilayah & Huria' };
function Workspace() {
    const { data, loading, error, refresh, busy, notice, setNotice, setMonth } = useKeuangan();
    const [path, setPath] = useState(() => localPath(ROLE_HURIA, rolePath(ROLE_HURIA, window.location.pathname)));
    const [collapsed, setCollapsed] = useState(false);
    const [mobile, setMobile] = useState(false);
    const active = tabFor(ROLE_HURIA, path);
    useEffect(() => {
        const sync = () => { const next = rolePath(ROLE_HURIA, window.location.pathname); if (next !== window.location.pathname)
            window.history.replaceState(null, '', next); setPath(localPath(ROLE_HURIA, next)); };
        sync();
        window.addEventListener('popstate', sync);
        return () => window.removeEventListener('popstate', sync);
    }, []);
    const navigate = useCallback(next => {
        const canonical = rolePath(ROLE_HURIA, next);
        window.history.pushState({}, '', canonical);
        setPath(localPath(ROLE_HURIA, canonical));
        window.scrollTo(0, 0);
    }, []);
    const selectTab = tab => { if (ROUTES_HURIA[tab] !== undefined)
        navigate(ROUTES_HURIA[tab]); };
    return <div className="min-h-screen w-full bg-canvas flex font-sans text-ink">
    
      <Sidebar activeTab={active} onSelectTab={selectTab} isCollapsed={collapsed} onToggleCollapse={() => setCollapsed(v => !v)} isMobileOpen={mobile} onCloseMobile={() => setMobile(false)}/>
    
      <div className="flex-1 flex flex-col min-w-0 w-full min-h-screen">
      
        <Navbar onRefreshData={async () => { if (busy)
        throw new Error('Sedang menyimpan'); await refresh(); }} activeTabTitle={titles[active]} reminders={data?.reminders || []} onReminder={r => { setMonth(r.week.month); navigate(`/keuangan/${r.kind === 'PEMASUKAN' ? 'pemasukan' : 'pengeluaran'}`); }} onOpenMobileSidebar={() => setMobile(true)}/>
      
        <main className="flex-1 p-5 sm:p-7 lg:p-8 w-full max-w-full">
        
            {notice && <div role="status" className="mb-4 p-3 rounded-xl bg-success/10 text-success flex justify-between text-sm">
                {notice}
                <button onClick={() => setNotice('')} className="underline">Tutup</button>
              </div>}
        
            <Problem error={error} retry={() => refresh().catch(() => { })}/>
        
            {!data ? (loading ? <Loading /> : null) : <div className="flex flex-col gap-6 pb-12">
          
                <div className="text-[11px] font-semibold text-muted">DATA KEUANGAN SIMULASI · master wilayah dari laporan sumber</div>
          
                {active === 'dashboard' && <DashboardPage onNavigate={navigate}/>}
          
                {active === 'tabel' && <DataTabelPage />}
          
                {active === 'studio' && <StudioVisualisasiPage />}
          
                {active === 'kategori' && <KelolaKategoriPage />}
          
                {active === 'keuangan' && <KelolaKeuanganPage key={path} path={path} onNavigate={navigate}/>}
          
                {active === 'anggaran' && <AnggaranPage />}
          
                {active === 'perbandingan' && <WilayahLevelPage key={path} path={path} onNavigate={navigate}/>}
        
              </div>}
      
          </main>
    
      </div>
  
    </div>;
}
export default function HuriaLayout() { return <KeuanganProvider><Workspace /></KeuanganProvider>; }
