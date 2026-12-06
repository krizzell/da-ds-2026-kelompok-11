import { useState } from 'react';
import { Plus, Search, Pencil, Ban, Tags } from 'lucide-react';
import { useKeuangan } from '../../context/KeuanganContext';
import { Button, Input, Select, Card, Modal, Badge, Table, TableHeader, TableBody, TableRow, TableHead, TableCell, Pagination } from '../../components/ui';
import { PageHeading, KindTabs, Problem, Empty, KPI } from '../../components/huria/keuangan/Shared';
import { INCOME, EXPENSE, activeAt, dateLabel, kindLabel } from '../../lib/keuangan';
import { errorText } from '../../api/keuanganApi';
export function KelolaKategoriPage() {
    const { data, mutate, busy } = useKeuangan();
    const [kind, setKind] = useState(INCOME), [query, setQuery] = useState(''), [status, setStatus] = useState('all'), [page, setPage] = useState(1);
    const [form, setForm] = useState(null), [name, setName] = useState(''), [error, setError] = useState('');
    const categories = data.finance.categories || [];
    const active = c => activeAt(c, data.currentWeek);
    const filtered = categories.filter(c => c.kind === kind && `${c.name} ${c.group}`.toLowerCase().includes(query.toLowerCase()) && (status === 'all' || (status === 'active' ? active(c) : !active(c)))).sort((a, b) => a.name.localeCompare(b.name, 'id'));
    const pages = Math.max(1, Math.ceil(filtered.length / 15)), current = Math.min(page, pages);
    const open = (action, c) => { setError(''); setName(c?.name || ''); setForm({ action, c, version: data.finance.version }); };
    const save = async () => { setError(''); try {
        await mutate(form.action, form.action === 'category' ? { kind, name: name.trim() } : form.action === 'rename' ? { id: form.c.id, name: name.trim() } : { id: form.c.id }, form.version);
        setForm(null);
    }
    catch (e) {
        setError(errorText(e));
    } };
    return <>
    
      <PageHeading title="Kelola Kategori" subtitle="Atur kategori lokal Huria. Sistem mengelompokkan nama kategori secara otomatis; histori laporan tetap tersimpan." actions={<Button onClick={() => open('category')}><Plus className="w-4 h-4"/>Tambah Kategori</Button>}/>
    
      <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <KPI label="Kategori pemasukan aktif" value={categories.filter(c => c.kind === INCOME && active(c)).length} icon={Tags}/>
        <KPI label="Kategori pengeluaran aktif" value={categories.filter(c => c.kind === EXPENSE && active(c)).length} icon={Tags}/>
        <KPI label="Belum terkelompok (aktif)" value={categories.filter(c => c.group === 'Belum terkelompok' && active(c)).length} icon={Tags}/>
      </div>
    
      <Card className="rounded-2xl space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <KindTabs value={kind} onChange={v => { setKind(v); setPage(1); }}/>
          <div className="flex flex-wrap items-center gap-2">
            <div className="relative">
              <Search className="w-4 h-4 absolute top-2.5 left-3 text-muted"/>
              <Input className="pl-9" placeholder="Cari kategori atau kelompok" value={query} onChange={e => { setQuery(e.target.value); setPage(1); }}/>
            </div>
            <Select className="w-auto" aria-label="Status kategori" value={status} onChange={e => { setStatus(e.target.value); setPage(1); }}>
              <option value="all">Semua status</option>
              <option value="active">Aktif</option>
              <option value="inactive">Tidak aktif</option>
            </Select>
          </div>
        </div>
    
        {filtered.length ? <Table>
          <TableHeader><TableRow>{['Nama kategori', 'Kelompok sistem', 'Berlaku sejak', 'Status', 'Tindakan'].map(x => <TableHead key={x}>{x}</TableHead>)}</TableRow></TableHeader>
          <TableBody>{filtered.slice((current - 1) * 15, current * 15).map(c => <TableRow key={c.id}>
              <TableCell className="font-semibold">{c.name}</TableCell>
              <TableCell>{c.group}</TableCell>
              <TableCell>{dateLabel(c.from)}</TableCell>
              <TableCell>
                <Badge variant={active(c) ? 'success' : 'muted'}>{active(c) ? 'Aktif' : 'Tidak aktif'}</Badge>
                {c.until && <p className="text-xs text-muted">Berakhir {dateLabel(c.until)}</p>}
              </TableCell>
              <TableCell><div className="flex gap-1">
                  <Button variant="outline" size="sm" onClick={() => open('rename', c)}><Pencil className="w-3.5 h-3.5"/>Edit</Button>
                  {!c.until && <Button variant="ghost" size="sm" onClick={() => open('disable', c)}><Ban className="w-3.5 h-3.5"/>Nonaktifkan</Button>}
                </div></TableCell>
            </TableRow>)}</TableBody>
        </Table> : <Empty>Tidak ada kategori sesuai filter.</Empty>}
    
        <Pagination currentPage={current} totalPages={pages} onPageChange={setPage}/>
      </Card>
    
      {form && <Modal isOpen onClose={() => !busy && setForm(null)} title={form.action === 'category' ? `Tambah kategori ${kindLabel(kind).toLowerCase()}` : form.action === 'rename' ? 'Edit kategori' : 'Nonaktifkan kategori'} footer={<>
          <Button variant="outline" disabled={busy} onClick={() => setForm(null)}>Batal</Button>
          <Button disabled={busy || (form.action !== 'disable' && !name.trim())} variant={form.action === 'disable' ? 'danger' : 'primary'} onClick={save}>{busy ? 'Menyimpan...' : 'Simpan'}</Button>
        </>}><div className="space-y-4">
          <Problem error={error}/>
          {form.action === 'disable' ? <p className="text-sm">Nonaktifkan <b>{form.c.name}</b> mulai minggu berikutnya? Laporan dan anggaran sebelumnya tidak dihapus.</p> : <>
            <label className="text-sm font-semibold block">Nama kategori<Input className="mt-2" value={name} maxLength={120} onChange={e => setName(e.target.value)}/></label>
            <p className="text-xs text-muted">Kelompok ditentukan oleh backend setelah disimpan. Nama yang belum dikenali akan masuk “Belum terkelompok”.</p>
          </>}
        </div></Modal>}
  
    </>;
}
