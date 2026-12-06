import { useState } from 'react';
import { Download } from 'lucide-react';
import { Button, Modal, Input, Select } from '../../ui';
import { useKeuangan } from '../../../context/KeuanganContext';
import { exportFinance, errorText } from '../../../api/keuanganApi';
import { EXPORT_COLUMNS, validRange, INCOME, EXPENSE } from '../../../lib/keuangan';
import { Problem } from './Shared';
import { CategoryChecklist } from './CategoryChecklist';
const tables = { ringkasan: 'Ringkasan & posisi kas', mingguan: 'Rincian transaksi mingguan', anggaran: 'Target dan realisasi anggaran', pelaporan: 'Status pelaporan' };
export function ExportDialog({ request, onClose }) {
    const { data } = useKeuangan();
    const [from, setFrom] = useState(request.from), [to, setTo] = useState(request.to), [kind, setKind] = useState(request.kind), [ids, setIds] = useState(request.categoryIds);
    const [selected, setSelected] = useState(['mingguan', 'anggaran']), [columns, setColumns] = useState(() => Object.fromEntries(Object.entries(EXPORT_COLUMNS).map(([k, v]) => [k, [...v]])));
    const [busy, setBusy] = useState(false), [error, setError] = useState('');
    const cats = data.finance.categories.filter(c => !kind || c.kind === kind);
    const valid = validRange(from, to, data.finance.start.slice(0, 7), data.today.slice(0, 7)) && selected.length > 0 && selected.every(t => columns[t].length > 0) && (!(selected.includes('mingguan') || selected.includes('anggaran')) || ids.length > 0);
    const download = async () => { setBusy(true); setError(''); try {
        await exportFinance({ from, to, kind, categoryIds: ids, tables: selected, columns: Object.fromEntries(selected.map(t => [t, columns[t]])) });
        onClose();
    }
    catch (e) {
        setError(errorText(e));
    }
    finally {
        setBusy(false);
    } };
    return <Modal isOpen title="Custom Export Excel" className="max-w-4xl!" onClose={() => !busy && onClose()} footer={<>
        <Button variant="outline" disabled={busy} onClick={onClose}>Batal</Button>
        <Button disabled={!valid || busy} onClick={download}>
          <Download className="w-4 h-4"/>
          {busy ? 'Menyiapkan Excel...' : 'Unduh Excel'}
        </Button>
      </>}><div className="space-y-4">
        <Problem error={error}/>
        <div className="grid sm:grid-cols-3 gap-3">
          <label className="text-xs font-semibold">Dari bulan<Input type="month" className="mt-1" value={from} onChange={e => setFrom(e.target.value)}/></label>
          <label className="text-xs font-semibold">Sampai bulan<Input type="month" className="mt-1" value={to} onChange={e => setTo(e.target.value)}/></label>
          <label className="text-xs font-semibold">Jenis<Select className="mt-1" value={kind} onChange={e => { const k = e.target.value; setKind(k); setIds(data.finance.categories.filter(c => !k || c.kind === k).map(c => c.id)); }}>
              <option value="">Semua jenis</option>
              <option value={INCOME}>Pemasukan</option>
              <option value={EXPENSE}>Pengeluaran</option>
            </Select></label>
        </div>
        <div className="grid md:grid-cols-[1fr_2fr] gap-4">
          <div className="border border-line rounded-xl p-3">
            <h3 className="font-bold text-sm mb-3">Kategori</h3>
            <CategoryChecklist categories={cats} selected={ids} onChange={setIds}/>
          </div>
          <div className="space-y-3">
            <h3 className="font-bold text-sm">Tabel dan kolom Excel</h3>
            {Object.entries(tables).map(([key, label]) => <div key={key} className="border border-line rounded-xl p-3">
              <label className="flex gap-2 font-semibold text-sm">
                <input type="checkbox" className="accent-primary" checked={selected.includes(key)} onChange={e => setSelected(p => e.target.checked ? [...p, key] : p.filter(x => x !== key))}/>
                {label}
              </label>
              {selected.includes(key) && <div className="grid sm:grid-cols-2 gap-2 mt-3">{EXPORT_COLUMNS[key].map(c => <label key={c} className="flex items-start gap-2 text-xs">
                  <input type="checkbox" className="accent-primary" checked={columns[key].includes(c)} onChange={e => setColumns(p => ({ ...p, [key]: e.target.checked ? [...p[key], c] : p[key].filter(x => x !== c) }))}/>
                  {c}
                </label>)}</div>}
            </div>)}
          </div>
        </div>
        <p className="text-xs text-muted">Ringkasan kas selalu mencakup semua kategori, dan status pelaporan hanya mengikuti jenis. Rincian mingguan dan anggaran mengikuti kategori. Sheet Informasi disertakan oleh server. Nominal tetap numerik; ekspor berupa tabel detail, bukan salinan pivot.</p>
        {!valid && <p className="text-xs text-danger">Pilih rentang valid, minimal satu tabel dan kolom; pilih kategori untuk rincian atau anggaran.</p>}
      </div></Modal>;
}
