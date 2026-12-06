import { useState } from 'react';
import { ArrowDownLeft, ArrowUpRight, ChevronRight, Plus, Eye, Pencil, Trash2, Lock, Unlock } from 'lucide-react';
import { useKeuangan, useMonth } from '../../context/KeuanganContext';
import { Button, Card, Modal, Input, Table, TableHeader, TableBody, TableRow, TableHead, TableCell, Badge } from '../../components/ui';
import { PageHeading, PeriodHeader, Problem, Loading, KPI, Status, BreadcrumbBack } from '../../components/huria/keuangan/Shared';
import { ReportForm } from '../../components/huria/keuangan/ReportForm';
import { INCOME, EXPENSE, kindLabel, money, dateLabel } from '../../lib/keuangan';
import { errorText } from '../../api/keuanganApi';
export function KelolaKeuanganPage({ path, onNavigate }) {
    const { data, month } = useKeuangan();
    if (path === '/keuangan' || path === '/keuangan/')
        return <>
          <PageHeading title="Kelola Keuangan" subtitle="Pilih jenis pencatatan. Setiap minggu memiliki satu laporan pemasukan dan satu laporan pengeluaran."/>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-5">{[{ kind: INCOME, icon: ArrowDownLeft, path: 'pemasukan', desc: 'Catat persembahan, iuran dan penerimaan Huria. Alokasi 45% / 55% dihitung otomatis.' }, { kind: EXPENSE, icon: ArrowUpRight, path: 'pengeluaran', desc: 'Catat biaya operasional, kegiatan dan kebutuhan gereja. Pengeluaran mengurangi uang kas.' }].map(x => <button key={x.kind} onClick={() => onNavigate(`/keuangan/${x.path}`)} className="text-left bg-surface border border-line rounded-2xl p-6 hover:border-primary hover:shadow-md transition-all cursor-pointer">
              <x.icon className="w-10 h-10 rounded-xl bg-primary-50 p-2 text-primary mb-4"/>
              <h2 className="text-xl font-extrabold">{kindLabel(x.kind)}</h2>
              <p className="text-sm text-muted mt-2 min-h-12">{x.desc}</p>
              <div className="flex items-center justify-between border-t border-line pt-4 mt-5 text-primary font-semibold text-sm">Kelola {kindLabel(x.kind).toLowerCase()}<ChevronRight className="w-4 h-4"/></div>
            </button>)}</div>
          <Card>
            <p className="text-xs text-muted">Uang kas sekarang</p>
            <p className="text-2xl font-bold">{money(data.balance.cash)}</p>
            <p className="text-xs text-muted mt-1">Rincian pencadangan tersedia di Anggaran & Target.</p>
          </Card>
        </>;
    return <FinanceList key={path + month} kind={path.includes('/pengeluaran') ? EXPENSE : INCOME} onNavigate={onNavigate}/>;
}
function FinanceList({ kind, onNavigate }) {
    const { data, month, busy, mutate } = useKeuangan();
    const { value, error, loading, retry } = useMonth(month);
    const [form, setForm] = useState(null), [action, setAction] = useState(null), [reason, setReason] = useState(''), [actionError, setActionError] = useState(''), [choose, setChoose] = useState(false);
    const s = value?.summary;
    const reportFor = w => data.finance.reports.find(r => r.week === w.week.id && r.kind === kind);
    const available = s?.weeks.filter(w => !s.closed && w.week.id < data.today && !reportFor(w)) || [];
    const open = (w, readOnly = false) => { setChoose(false); setForm({ week: w.week, report: reportFor(w), readOnly }); };
    const ask = (type, w) => { setReason(''); setActionError(''); setAction({ type, w, version: data.finance.version }); };
    const confirm = async () => { setActionError(''); try {
        await mutate(action.type, action.type === 'cancel-report' ? { week: action.w.week.id, kind, reason: reason.trim() } : { month, ...(action.type === 'reopen' ? { reason: reason.trim() } : {}) }, action.version);
        setAction(null);
    }
    catch (e) {
        setActionError(errorText(e));
    } };
    return <>
      <BreadcrumbBack label="Kelola Keuangan" onClick={() => onNavigate('/keuangan')}/>
      <PageHeading title={`Laporan ${kindLabel(kind)}`} subtitle="Lihat riwayat, tambahkan laporan, atau koreksi catatan pada bulan yang terbuka." actions={<Button disabled={!available.length || busy} onClick={() => setChoose(true)}><Plus className="w-4 h-4"/>Input Mingguan</Button>}/>
      <PeriodHeader closed={s?.closed}/>
      <Problem error={error} retry={retry}/>
      {loading && <Loading />}
      {s && <>
  
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <KPI label={`Total ${kindLabel(kind)}`} value={money(kind === INCOME ? s.gross : s.expense)} primary/>
        <KPI label="Laporan tersedia" value={`${kind === INCOME ? s.reportedIncome : s.reportedExpense} / ${s.expected}`}/>
        <KPI label="Uang kas akhir periode" value={money(s.cash)}/>
      </div>
  
        <Card className="rounded-2xl space-y-4">
        <div className="flex flex-wrap justify-between gap-3">
          <div>
            <h2 className="font-bold text-lg">Daftar laporan mingguan</h2>
            <p className="text-xs text-muted">Senin–Minggu · laporan final dapat dibuat mulai Senin · tenggat Rabu.</p>
          </div>
          <Button variant="outline" disabled={busy || (!s.closed && month >= data.today.slice(0, 7))} onClick={() => ask(s.closed ? 'reopen' : 'close')}>
            {s.closed ? <Unlock className="w-4 h-4"/> : <Lock className="w-4 h-4"/>}
            {s.closed ? 'Buka kembali bulan' : 'Tutup bulan'}
          </Button>
        </div>
  
        {s.closed && <div className="bg-primary-50 rounded-lg p-3 text-sm text-primary">Bulan ditutup. Laporan hanya dapat dilihat. Buka kembali dengan alasan untuk mengoreksi.</div>}
  
        {!available.length && !s.closed && <p className="text-xs text-muted">Belum ada minggu berakhir yang dapat diisi pada periode ini. Pilih bulan lain untuk histori, atau gunakan Edit jika laporan sudah tersedia. Laporan minggu berjalan baru dapat dibuat mulai Senin berikutnya.</p>}
  
        <Table>
          <TableHeader><TableRow>{['Minggu', 'Periode', 'Tenggat', 'Status', 'Total', 'Tindakan'].map(h => <TableHead key={h}>{h}</TableHead>)}</TableRow></TableHeader>
          <TableBody>{s.weeks.map(w => { const report = reportFor(w); return <TableRow key={w.week.id}>
              <TableCell className="font-semibold">Minggu {w.week.number}</TableCell>
              <TableCell>{dateLabel(w.week.start)} – {dateLabel(w.week.id)}</TableCell>
              <TableCell>{dateLabel(w.week.deadline)}</TableCell>
              <TableCell><Status value={kind === INCOME ? w.incomeStatus : w.expenseStatus}/></TableCell>
              <TableCell className="text-right font-semibold">{money(kind === INCOME ? w.gross : w.expense)}</TableCell>
              <TableCell><div className="flex flex-wrap gap-1">{report ? <>
                    <Button variant="outline" size="sm" onClick={() => open(w, true)}><Eye className="w-3.5 h-3.5"/>Lihat</Button>
                    {!s.closed && <>
                      <Button variant="outline" size="sm" onClick={() => open(w)}><Pencil className="w-3.5 h-3.5"/>Edit</Button>
                      <Button variant="ghost" size="sm" onClick={() => ask('cancel-report', w)}><Trash2 className="w-3.5 h-3.5"/>Batalkan</Button>
                    </>}
                  </> : available.includes(w) ? <Button size="sm" onClick={() => open(w)}>Isi laporan</Button> : <Badge variant="muted">Belum tersedia</Badge>}</div></TableCell>
            </TableRow>; })}</TableBody>
        </Table>
      </Card>
      </>}
  
      {choose && <Modal isOpen onClose={() => setChoose(false)} title="Pilih minggu yang akan diisi"><div className="space-y-2">{available.map(w => <Button className="w-full justify-between" variant="outline" key={w.week.id} onClick={() => open(w)}>Minggu {w.week.number} · {dateLabel(w.week.id)}<ChevronRight className="w-4 h-4"/></Button>)}</div></Modal>}
  
      {form && <ReportForm {...form} kind={kind} onClose={() => setForm(null)}/>}
  
      {action && <Modal isOpen onClose={() => !busy && setAction(null)} title={action.type === 'close' ? 'Tutup bulan' : action.type === 'reopen' ? 'Buka kembali bulan' : 'Batalkan laporan'} footer={<>
        <Button variant="outline" disabled={busy} onClick={() => setAction(null)}>Kembali</Button>
        <Button disabled={busy || (action.type !== 'close' && !reason.trim())} variant={action.type === 'cancel-report' ? 'danger' : 'primary'} onClick={confirm}>Konfirmasi</Button>
      </>}><div className="space-y-3">
        <Problem error={actionError}/>
        <p className="text-sm">{action.type === 'close' ? 'Semua laporan harus lengkap. Sisa cadangan bulan ini akan dilepas.' : action.type === 'reopen' ? 'Periode dibuka kembali untuk koreksi. Sisa cadangan akan dihitung ulang.' : 'Laporan dibatalkan dari rekap aktif dan kas dihitung ulang. Revisi historis dipertahankan.'}</p>
        {action.type !== 'close' && <label className="block text-sm font-semibold">Alasan<Input className="mt-2" value={reason} maxLength={200} onChange={e => setReason(e.target.value)}/></label>}
      </div></Modal>}
  
    </>;
}
