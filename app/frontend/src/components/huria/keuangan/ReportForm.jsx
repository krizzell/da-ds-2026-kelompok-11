import { useState } from 'react';
import { Plus, Trash2 } from 'lucide-react';
import { Button, Input, Modal, Badge, Card } from '../../ui';
import { useKeuangan } from '../../../context/KeuanganContext';
import { changeFinance, errorText } from '../../../api/keuanganApi';
import { draftRows, payloadRows, money, moneyInput, dateLabel, kindLabel, INCOME, EXPENSE } from '../../../lib/keuangan';
import { Problem } from './Shared';
export function ReportForm({ week, kind, report, readOnly, onClose }) {
    const { data, mutate, busy } = useKeuangan();
    const [version] = useState(data.finance.version);
    const [rows, setRows] = useState(() => readOnly ? (report?.rows || []).map(r => ({ id: r.categoryId, name: r.name, group: r.group, checked: r.checked, amount: r.amount })) : draftRows(data.finance.categories, report?.rows, kind, [week.id]));
    const [newCategories, setNewCategories] = useState([]), [name, setName] = useState(''), [error, setError] = useState(''), [preview, setPreview] = useState(null), [checking, setChecking] = useState(false);
    const patch = (id, fields) => { setRows(p => p.map(r => r.id === id ? { ...r, ...fields } : r)); setPreview(null); };
    const add = () => {
        const n = name.trim();
        if (!n)
            return;
        if (rows.some(r => r.name.toLowerCase() === n.toLowerCase()) || newCategories.length >= 20) {
            setError('Nama kategori ganda atau batas 20 kategori tambahan tercapai.');
            return;
        }
        const id = `tmp-${crypto.randomUUID()}`;
        setNewCategories(p => [...p, { id, name: n }]);
        setRows(p => [...p, { id, name: n, group: 'Ditentukan saat simpan', checked: true, amount: 0 }]);
        setName('');
        setError('');
        setPreview(null);
    };
    const payload = { week: week.id, kind, mode: report ? 'update' : 'create', rows: payloadRows(rows), newCategories };
    const validate = async () => { setChecking(true); setError(''); setPreview(null); try {
        setPreview(await changeFinance('preview-report', { ...payload, version }));
    }
    catch (e) {
        setError(errorText(e));
    }
    finally {
        setChecking(false);
    } };
    const save = async () => { setError(''); try {
        await mutate('report', payload, version);
        onClose();
    }
    catch (e) {
        setError(errorText(e));
        setPreview(null);
    } };
    const result = preview?.finance.reports.find(r => r.week === week.id && r.kind === kind);
    const total = rows.reduce((s, r) => s + (r.checked ? r.amount : 0), 0);
    const locked = readOnly || busy || checking;
    const plan = data.finance.plans.find(p => p.month === week.month && p.kind === EXPENSE);
    const over = kind === EXPENSE && preview ? rows.filter(row => {
        const planned = plan?.rows.find(r => r.categoryId === row.id)?.amount ?? 0;
        const used = preview.finance.reports.filter(r => r.kind === EXPENSE && r.week.startsWith(week.month)).flatMap(r => r.rows).filter(r => r.categoryId === row.id).reduce((s, r) => s + r.amount, 0);
        return row.checked && used > planned;
    }) : [];
    return <Modal isOpen onClose={() => !busy && !checking && onClose()} className="max-w-4xl!" title={`${readOnly ? 'Rincian' : report ? 'Edit' : 'Input'} laporan ${kindLabel(kind).toLowerCase()}`} footer={<>
        <Button variant="outline" disabled={busy || checking} onClick={onClose}>{readOnly ? 'Tutup' : 'Batal'}</Button>
        {!readOnly && <>
          <Button variant="secondary" disabled={locked || !rows.length} onClick={validate}>{checking ? 'Memeriksa...' : 'Periksa & hitung'}</Button>
          <Button disabled={locked || !preview} onClick={save}>{busy ? 'Menyimpan...' : 'Simpan seluruh laporan'}</Button>
        </>}
      </>}>
    
      <div className="space-y-4">
        <Problem error={error}/>
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 rounded-xl bg-canvas p-4 text-sm">
          <div>
            <p className="text-xs text-muted">Periode</p>
            <b>{dateLabel(week.start)} – {dateLabel(week.id)}</b>
          </div>
          <div>
            <p className="text-xs text-muted">Tenggat pencatatan</p>
            <b>{dateLabel(week.deadline)}</b>
          </div>
          <div>
            <p className="text-xs text-muted">Tanggal simpan pertama</p>
            <b>{report?.firstSaved ? new Date(report.firstSaved).toLocaleString('id-ID', { timeZone: 'Asia/Jakarta' }) : 'Otomatis oleh server'}</b>
          </div>
        </div>
    
        {readOnly ? <p className="text-xs text-muted">Mode baca. Gunakan Edit pada bulan terbuka untuk memperbaiki laporan.</p> : <p className="text-sm text-muted">Centang kategori yang akan diisi. Semua kategori berlaku disimpan sekali; kategori tidak dicentang bernilai Rp0.</p>}
    
        <div className="flex items-center justify-between">
          <b>Daftar kategori</b>
          <Badge>{rows.filter(r => r.checked).length} / {rows.length} dipilih</Badge>
        </div>
    
        {!readOnly && <div className="flex gap-2">
          <Button size="sm" variant="outline" disabled={locked} onClick={() => { setRows(p => p.map(r => ({ ...r, checked: true }))); setPreview(null); }}>Pilih semua</Button>
          <Button size="sm" variant="outline" disabled={locked} onClick={() => { setRows(p => p.map(r => ({ ...r, checked: false }))); setPreview(null); }}>Kosongkan</Button>
        </div>}
    
        <div className="divide-y divide-line border-y border-line">{rows.map(r => <div key={r.id} className="grid grid-cols-[1fr_minmax(120px,35%)] gap-3 items-center py-3">
            <label className="flex items-start gap-2 text-sm">
              <input className="mt-1 accent-primary" type="checkbox" checked={r.checked} disabled={locked} onChange={e => patch(r.id, { checked: e.target.checked })}/>
              <span>
                <b>{r.name}</b>
                <span className="block text-xs text-muted">{r.group}</span>
              </span>
            </label>
            <div className="flex items-center gap-2">
              <span className="text-xs text-muted">Rp</span>
              <Input aria-label={`Nominal ${r.name}`} type="number" min="0" step="1" disabled={locked || !r.checked} value={r.checked ? r.amount : 0} onChange={e => patch(r.id, { amount: moneyInput(e.target.value) })}/>
              {!readOnly && newCategories.some(c => c.id === r.id) && <Button size="icon" variant="ghost" aria-label={`Hapus ${r.name}`} disabled={locked} onClick={() => { setRows(p => p.filter(x => x.id !== r.id)); setNewCategories(p => p.filter(x => x.id !== r.id)); setPreview(null); }}><Trash2 className="w-4 h-4"/></Button>}
            </div>
          </div>)}</div>
    
        {!readOnly && <div className="rounded-xl border border-dashed border-line p-4">
          <label className="text-sm font-semibold block mb-2">Tambah kategori baru</label>
          <div className="flex gap-2">
            <Input value={name} disabled={locked} placeholder="Nama kategori lokal" onChange={e => setName(e.target.value)}/>
            <Button variant="outline" disabled={locked || !name.trim()} onClick={add}><Plus className="w-4 h-4"/>Tambah</Button>
          </div>
          <p className="text-xs text-muted mt-2">Kategori baru terdaftar di Kelola Kategori setelah laporan berhasil disimpan.</p>
        </div>}
    
        <Card className="bg-primary-50! border-primary-100">
          <p className="text-xs text-muted">Total {kindLabel(kind).toLowerCase()}</p>
          <p className="text-2xl font-extrabold text-primary">{money(total)}</p>
          {kind === INCOME && (result || readOnly) && <div className="grid grid-cols-2 gap-3 mt-3">
            <div>
              <p className="text-xs">Bagian Huria 45%</p>
              <b>{money((result || report)?.rows.reduce((s, r) => s + r.local, 0))}</b>
            </div>
            <div>
              <p className="text-xs">Alokasi Pusat 55%</p>
              <b>{money((result || report)?.rows.reduce((s, r) => s + r.central, 0))}</b>
            </div>
          </div>}
          {over.length > 0 && <p className="text-xs text-warning mt-3">Realisasi melebihi anggaran: {over.map(r => r.name).join(", ")}. Server sudah memeriksa kecukupan kas.</p>}
          {preview && <div className="mt-3 text-sm text-success">Validasi server berhasil · Uang kas setelah simpan {money(preview.balance.cash)} · Kas tersedia {money(preview.balance.available)}</div>}
        </Card>
    
      </div>
    </Modal>;
}
