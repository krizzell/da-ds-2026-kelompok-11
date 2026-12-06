import { Wallet, ArrowDownLeft, ArrowUpRight, Landmark, Church, ChartNoAxesCombined } from 'lucide-react';
import { useAuth } from '../../context/AuthContext';
import { useKeuangan, useMonth } from '../../context/KeuanganContext';
import { Button, Card, Badge } from '../../components/ui';
import { SvgLineChart } from '../../components/charts/InteractiveCharts';
import { Empty, Loading, Problem, PeriodHeader, KPI } from '../../components/huria/keuangan/Shared';
import { money, percent, sumKnown, dateLabel, INCOME, EXPENSE } from '../../lib/keuangan';
const series = [{ key: 'local', label: 'Pemasukan Huria (45%)', color: 'var(--color-chart-1)' }, { key: 'expense', label: 'Pengeluaran', color: 'var(--color-chart-2)' }];
export function DashboardPage({ onNavigate }) {
    const { user } = useAuth();
    const { month } = useKeuangan();
    const { value, error, loading, retry } = useMonth(month);
    const s = value?.summary;
    const trend = s?.weeks.map(w => ({ label: `M${w.week.number} · ${dateLabel(w.week.id)}`, local: w.local, expense: w.expense })) || [];
    const planStats = kind => { const rows = s.categories.filter(r => r.category.kind === kind && r.target != null); const target = sumKnown(rows.map(r => r.target)); const actual = sumKnown(rows.map(r => r.actual)); return target > 0 && actual != null ? actual / target * 100 : null; };
    return <>
    
      <div className="rounded-2xl bg-primary text-white p-6 sm:p-8 relative overflow-hidden">
        <div className="flex items-center gap-3 text-xs font-semibold tracking-wider text-white/75 uppercase"><ChartNoAxesCombined className="w-4 h-4"/>Ringkasan keuangan Huria</div>
        <h1 className="text-2xl sm:text-3xl font-extrabold mt-2 tracking-tight">Dashboard {user.namaHuria}</h1>
        <p className="text-sm text-white/75 mt-2 max-w-2xl">Pantau perkembangan kas, pemasukan, pengeluaran, dan ketepatan pencatatan gereja.</p>
      </div>
    
      <PeriodHeader closed={s?.closed}/>
    
      <Problem error={error} retry={retry}/>
      {loading && <Loading />}
    
      {s && <>
      
        <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-5 gap-4">
        
            <KPI primary label="Uang Kas" value={money(s.cash)} icon={Wallet} note="Saldo akhir periode · sesuai laporan tercatat"/>
        
            <KPI label="Total Pemasukan" value={money(s.gross)} icon={ArrowDownLeft} note={s.gross == null ? "Belum dilaporkan" : "Sebelum pembagian 45% / 55%"}/>
        
            <KPI label="Pemasukan Huria (45%)" value={money(s.local)} icon={Church}/>
        
            <KPI label="Alokasi Pusat (55%)" value={money(s.central)} icon={Landmark} note="Bukan bukti pembayaran"/>
        
            <KPI label="Pengeluaran" value={money(s.expense)} icon={ArrowUpRight}/>
      
          </div>
      
        <Card className="rounded-2xl">
            <div className="flex flex-wrap gap-2 justify-between mb-4">
              <div>
                <h2 className="font-bold text-lg">Tren Keuangan Mingguan</h2>
                <p className="text-xs text-muted">Perbandingan pemasukan bagian Huria dan pengeluaran · berdasarkan laporan tercatat</p>
              </div>
              <Badge variant="primary">Line Chart</Badge>
            </div>
            {trend.some(r => r.local != null || r.expense != null) ? <SvgLineChart data={trend} series={series} height={270}/> : <Empty title="Belum ada laporan bulan ini">Tren muncul setelah laporan mingguan disimpan. Data yang belum dilaporkan tidak dihitung sebagai nol.</Empty>}
          </Card>
      
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <Card className="rounded-2xl">
              <h2 className="font-bold text-lg mb-3">Status Pelaporan</h2>
              <div className="grid grid-cols-2 gap-4">{[["Pemasukan", s.reportedIncome], ["Pengeluaran", s.reportedExpense]].map(([label, n]) => <div key={label}>
                  <p className="text-sm text-muted">{label}</p>
                  <p className="text-xl font-bold">{n} / {s.expected}</p>
                  <div className="h-2 bg-canvas rounded-full mt-2 overflow-hidden"><div className="h-full bg-primary rounded-full" style={{ width: `${s.expected ? n / s.expected * 100 : 0}%` }}/></div>
                </div>)}</div>
              <p className="text-xs text-muted mt-3">{s.dueMissing} laporan periode berakhir belum dibuat. Jumlah minggu termasuk minggu mendatang.</p>
              <Button variant="outline" className="mt-4" onClick={() => onNavigate('/keuangan')}>Kelola laporan</Button>
            </Card>
            <Card className="rounded-2xl">
              <h2 className="font-bold text-lg mb-3">Anggaran & Target</h2>
              {[["Pencapaian target", planStats(INCOME)], ["Penggunaan anggaran", planStats(EXPENSE)]].map(([label, n]) => <div key={label} className="mb-3">
                <div className="flex justify-between text-sm">
                  <span>{label}</span>
                  <b>{percent(n)}</b>
                </div>
                <div className="h-2 bg-canvas rounded-full overflow-hidden mt-2"><div className="h-full bg-success" style={{ width: `${Math.min(100, n ?? 0)}%` }}/></div>
              </div>)}
              <Button variant="outline" onClick={() => onNavigate('/anggaran')}>Lihat rincian anggaran</Button>
            </Card>
          </div>
    
      </>}
  
    </>;
}
