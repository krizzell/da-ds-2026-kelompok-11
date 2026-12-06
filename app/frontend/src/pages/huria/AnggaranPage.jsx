import { useState } from 'react';
import { Wallet, Target, Plus, Pencil, Trash2, Lock } from 'lucide-react';
import { useKeuangan, useMonth } from '../../context/KeuanganContext';
import { Button, Card, Input, Modal, Badge } from '../../components/ui';
import { PageHeading, PeriodHeader, KindTabs, Problem, Loading, KPI, RealizationTable } from '../../components/huria/keuangan/Shared';
import { changeFinance, errorText } from '../../api/keuanganApi';
import { INCOME, EXPENSE, money, moneyInput, draftRows, payloadRows, maxBudgetFor, monthLabel } from '../../lib/keuangan';
export function AnggaranPage() {
    const { data, month, mutate, busy } = useKeuangan();
    const { value, error, loading, retry } = useMonth(month);
    const [kind, setKind] = useState(INCOME), [form, setForm] = useState(null), [reason, setReason] = useState(''), [problem, setProblem] = useState('');
    const summary = value?.summary;
    const plan = data.finance.plans.find(p => p.month === month && p.kind === kind);
    const cancel = async () => { setProblem(''); try {
        await mutate('cancel-plan', { month: form.month, kind: form.kind, reason: reason.trim() }, form.version);
        setForm(null);
    }
    catch (e) {
        setProblem(errorText(e));
    } };
    return <>
      <PageHeading title="Anggaran & Target" subtitle="Tetapkan target pemasukan bulanan dan cadangkan dana pengeluaran tanpa langsung mengurangi uang kas."/>
    
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <KPI primary label="Uang kas saat ini" value={money(data.balance.cash)} icon={Wallet}/>
        <KPI label="Dana dicadangkan" value={money(data.balance.reserved)} icon={Target} note="Sisa anggaran semua bulan terbuka"/>
        <KPI label="Kas tersedia" value={money(data.balance.available)} icon={Wallet} note="Uang kas dikurangi cadangan"/>
      </div>
    
      <PeriodHeader closed={summary?.closed}/>
      <Problem error={error} retry={retry}/>
      {loading && <Loading />}
    
      {summary && <Card className="rounded-2xl space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <KindTabs value={kind} onChange={setKind}/>
          <div className="flex gap-2">
            {plan && !summary.closed && <Button variant="outline" onClick={() => { setReason(''); setProblem(''); setForm({ type: 'cancel', month, kind, version: data.finance.version }); }}><Trash2 className="w-4 h-4"/>Batalkan rencana</Button>}
            <Button disabled={summary.closed || busy} onClick={() => setForm({ type: 'edit', month, kind, plan, summary, version: data.finance.version })}>
              {plan ? <Pencil className="w-4 h-4"/> : <Plus className="w-4 h-4"/>}
              {plan ? 'Edit' : 'Tetapkan'} 
              {kind === INCOME ? 'target' : 'anggaran'}
            </Button>
          </div>
        </div>
    
        {summary.closed && <p className="bg-primary-50 text-primary rounded-xl p-3 text-sm flex items-center gap-2"><Lock className="w-4 h-4"/>Bulan ditutup. Untuk koreksi, buka kembali bulan melalui Kelola Keuangan.</p>}
    
        <div>
          <h2 className="font-bold text-lg">{kind === INCOME ? 'Target dan realisasi pemasukan' : 'Anggaran dan realisasi pengeluaran'}</h2>
          <p className="text-xs text-muted mt-1">{kind === INCOME ? 'Target menggunakan bagian Huria 45%.' : 'Realisasi mengurangi uang kas dan sisa cadangan.'} Tanda — berarti tidak tersedia; Rp0 berarti nilai nol tercatat.</p>
        </div>
    
        <RealizationTable categories={summary.categories} kind={kind}/>
      </Card>}
    
      {kind === INCOME && value?.targetEstimates?.length > 0 && <Card>
        <h2 className="font-bold text-lg">Estimasi pencapaian sebelum minggu terakhir</h2>
        <p className="text-xs text-muted mb-4">Estimasi rata-rata historis bulan berjalan, bukan model ML.</p>
        <div className="space-y-2">{value.targetEstimates.map(e => <div key={e.categoryId} className="flex flex-wrap gap-2 justify-between border-b border-line py-2 text-sm">
            <span>{data.finance.categories.find(c => c.id === e.categoryId)?.name}</span>
            <span>{money(e.estimatedFinal)} / {money(e.target)}</span>
            <Badge variant={e.risk ? 'warning' : 'success'}>{e.risk ? 'Berisiko tidak tercapai' : 'Diperkirakan tercapai'}</Badge>
          </div>)}</div>
      </Card>}
    
      {form?.type === 'edit' && <PlanForm form={form} onClose={() => setForm(null)}/>}
    
      {form?.type === 'cancel' && <Modal isOpen onClose={() => !busy && setForm(null)} title="Batalkan rencana bulanan" footer={<>
          <Button variant="outline" disabled={busy} onClick={() => setForm(null)}>Kembali</Button>
          <Button variant="danger" disabled={busy || !reason.trim()} onClick={cancel}>Batalkan rencana</Button>
        </>}><div className="space-y-3">
          <Problem error={problem}/>
          <p className="text-sm">Rencana aktif dibatalkan, histori dipertahankan dan laporan aktual tidak dihapus. Sisa cadangan dihitung kembali.</p>
          <label className="block text-sm">Alasan<Input className="mt-2" value={reason} onChange={e => setReason(e.target.value)} maxLength={200}/></label>
        </div></Modal>}
  
    </>;
}
function PlanForm({ form, onClose }) {
    const { data, mutate, busy } = useKeuangan();
    const { kind, month, summary, plan, version } = form;
    const [rows, setRows] = useState(() => draftRows(data.finance.categories, plan?.rows, kind, summary.weeks.map(w => w.week.id)));
    const [preview, setPreview] = useState(null), [checking, setChecking] = useState(false), [error, setError] = useState('');
    const actual = Object.fromEntries(summary.categories.map(r => [r.category.id, r.actual ?? 0]));
    const oldReserve = summary.categories.filter(r => r.category.kind === EXPENSE).reduce((s, r) => s + r.remainingReserve, 0);
    const available = data.balance.available;
    const maxFor = id => kind === EXPENSE ? maxBudgetFor(rows, id, actual, oldReserve, available) : 1000000000000;
    const patch = (id, fields) => { setRows(p => p.map(r => r.id === id ? { ...r, ...fields } : r)); setPreview(null); };
    const reserve = rows.reduce((s, r) => s + Math.max(0, (r.checked ? r.amount : 0) - (actual[r.id] || 0)), 0);
    const total = rows.reduce((s, r) => s + (r.checked ? r.amount : 0), 0);
    const payload = { month, kind, mode: plan ? 'update' : 'create', rows: payloadRows(rows) };
    const validate = async () => { setChecking(true); setError(''); setPreview(null); try {
        setPreview(await changeFinance('preview-plan', { ...payload, version }));
    }
    catch (e) {
        setError(errorText(e));
    }
    finally {
        setChecking(false);
    } };
    const save = async () => { try {
        await mutate('plan', payload, version);
        onClose();
    }
    catch (e) {
        setError(errorText(e));
        setPreview(null);
    } };
    const disabled = busy || checking;
    return <Modal isOpen onClose={() => !disabled && onClose()} className="max-w-4xl!" title={`${plan ? 'Edit' : 'Tetapkan'} ${kind === INCOME ? 'target pemasukan' : 'anggaran pengeluaran'}`} footer={<>
        <Button variant="outline" disabled={disabled} onClick={onClose}>Batal</Button>
        <Button variant="secondary" disabled={disabled || !rows.length} onClick={validate}>{checking ? 'Memeriksa...' : 'Periksa rancangan'}</Button>
        <Button disabled={disabled || !preview} onClick={save}>Simpan semua</Button>
      </>}>
    
      <div className="space-y-4">
        <Problem error={error}/>
        <p className="font-semibold">{monthLabel(month)}</p>
        <p className="text-sm text-muted">Centang kategori dan isi nominal. Kategori lain disimpan Rp0.</p>
    
        {kind === EXPENSE && <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <KPI label="Uang kas" value={money(data.balance.cash)}/>
          <KPI label="Cadangan rancangan bulan" value={money(reserve)}/>
          <KPI label="Sisa kas setelah simpan" value={money(available + oldReserve - reserve)}/>
        </div>}
    
        <div className="divide-y divide-line">{rows.map(r => <div key={r.id} className="grid grid-cols-[1fr_minmax(140px,40%)] gap-3 items-center py-3">
            <label className="flex gap-2 items-start text-sm">
              <input type="checkbox" className="mt-1 accent-primary" checked={r.checked} disabled={disabled} onChange={e => patch(r.id, { checked: e.target.checked, amount: moneyInput(r.amount, maxFor(r.id)) })}/>
              <span>
                <b>{r.name}</b>
                <span className="block text-xs text-muted">Realisasi: {money(summary.categories.find(c => c.category.id === r.id)?.actual)}</span>
              </span>
            </label>
            <div>
              <Input type="number" min="0" step="1" max={maxFor(r.id)} disabled={disabled || !r.checked} aria-label={`Anggaran atau target ${r.name}`} value={r.checked ? r.amount : 0} onChange={e => patch(r.id, { amount: moneyInput(e.target.value, maxFor(r.id)) })}/>
              {kind === EXPENSE && <p className="text-[11px] text-muted mt-1">Maks. {money(maxFor(r.id))}</p>}
            </div>
          </div>)}</div>
    
        <Card className="bg-primary-50! border-primary-100">
          <p className="text-xs text-muted">Total {kind === INCOME ? 'target' : 'anggaran'}</p>
          <p className="text-2xl font-bold text-primary">{money(total)}</p>
          {preview && <p className="text-sm text-success mt-2">Server menyetujui rancangan. Uang kas tetap {money(preview.balance.cash)}; kas tersedia {money(preview.balance.available)}.</p>}
        </Card>
      </div>
  
    </Modal>;
}
