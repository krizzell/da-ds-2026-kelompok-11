import { AlertCircle, Loader2, CalendarDays, ChevronRight } from 'lucide-react';
import { Button, Card, Input, Badge, Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '../../ui';
import { useKeuangan } from '../../../context/KeuanganContext';
import { money, monthLabel, statusLabel, statusVariant, kindLabel, INCOME, EXPENSE, percent } from '../../../lib/keuangan';
export function PageHeading({ eyebrow = 'KEUANGAN HURIA', title, subtitle, actions }) {
    return <div className="flex flex-wrap justify-between items-start gap-4">
      <div>
        <p className="text-[11px] font-bold uppercase tracking-wider text-muted mb-1">{eyebrow}</p>
        <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight text-ink">{title}</h1>
        <p className="text-sm text-muted mt-1 max-w-3xl">{subtitle}</p>
      </div>
      {actions}
    </div>;
}
export function MonthControl() {
    const { data, month, setMonth } = useKeuangan();
    return <label className="flex items-center gap-2 text-sm font-medium text-muted">
      <CalendarDays className="w-4 h-4"/>
      <span className="sr-only">Bulan laporan</span>
      <Input aria-label="Bulan laporan" type="month" min={data.finance.start.slice(0, 7)} max={data.today.slice(0, 7)} value={month} onChange={e => { if (e.target.value >= data.finance.start.slice(0, 7) && e.target.value <= data.today.slice(0, 7))
        setMonth(e.target.value); }}/>
    </label>;
}
export function PeriodHeader({ closed }) {
    const { month } = useKeuangan();
    return <div className="flex flex-wrap items-center justify-between gap-3">
      <div>
        <div className="flex items-center gap-2">
          <h2 className="text-xl font-extrabold text-ink">{monthLabel(month)}</h2>
          {closed !== undefined && <Badge variant={closed ? 'muted' : 'success'}>{closed ? 'Ditutup' : 'Terbuka'}</Badge>}
        </div>
        <p className="text-xs text-muted mt-1">Periode mengikuti tanggal Minggu akhir pekan (WIB).</p>
      </div>
      <MonthControl />
    </div>;
}
export function Loading({ text = 'Memuat data...' }) { return <div className="flex items-center justify-center gap-3 py-20 text-muted">
  <Loader2 className="w-5 h-5 animate-spin text-primary"/>
  {text}
</div>; }
export function Problem({ error, retry }) { return error && <div role="alert" className="bg-danger/10 border border-danger/20 text-danger rounded-xl p-4 text-sm flex gap-3 items-start">
  <AlertCircle className="w-5 h-5 shrink-0"/>
  <div className="flex-1">
    {error}
    {retry && <div className="mt-2"><Button size="sm" variant="outline" onClick={retry}>Coba lagi</Button></div>}
  </div>
</div>; }
export function Empty({ title = 'Belum ada data', children }) { return <div className="py-12 px-5 text-center text-muted">
  <CalendarDays className="w-8 h-8 mx-auto mb-3 opacity-50"/>
  <h3 className="font-bold text-ink">{title}</h3>
  <p className="text-sm mt-1">{children}</p>
</div>; }
export function KPI({ label, value, icon: Icon, primary = false, note }) { return <Card className={`rounded-2xl ${primary ? 'bg-primary! text-white border-primary' : ''}`}>
  <div className="flex items-center justify-between gap-2 mb-3">
    <span className={`text-xs font-semibold ${primary ? 'text-white/80' : 'text-muted'}`}>{label}</span>
    {Icon && <Icon className={`w-5 h-5 ${primary ? 'text-accent' : 'text-primary'}`}/>}
  </div>
  <div className="text-xl xl:text-2xl font-extrabold tracking-tight tabular-nums break-words">{value}</div>
  {note && <p className={`text-xs mt-2 ${primary ? 'text-white/70' : 'text-muted'}`}>{note}</p>}
</Card>; }
export function KindTabs({ value, onChange }) { return <div className="flex flex-wrap gap-2" role="group" aria-label="Jenis keuangan">{[INCOME, EXPENSE].map(k => <Button key={k} variant={k === value ? 'primary' : 'outline'} aria-pressed={k === value} onClick={() => onChange(k)}>{kindLabel(k)}</Button>)}</div>; }
export const Status = ({ value }) => <Badge variant={statusVariant(value)}>{statusLabel(value)}</Badge>;
export function RealizationTable({ categories, kind }) {
    const rows = categories.filter(c => c.category.kind === kind);
    return rows.length ? <Table>
      <TableHeader><TableRow>{['Kategori', kind === INCOME ? 'Target' : 'Anggaran', 'Realisasi', 'Persentase', 'Selisih rencana − realisasi', ...(kind === EXPENSE ? ['Sisa cadangan'] : [])].map(x => <TableHead key={x}>{x}</TableHead>)}</TableRow></TableHeader>
      <TableBody>{rows.map(r => <TableRow key={r.category.id}>
          <TableCell>
            <b>{r.category.name}</b>
            <div className="text-xs text-muted">{r.category.group}</div>
          </TableCell>
          <TableCell className="text-right">{money(r.target)}</TableCell>
          <TableCell className="text-right">{money(r.actual)}</TableCell>
          <TableCell className="text-right">{percent(r.percentage)}</TableCell>
          <TableCell className="text-right">{money(r.difference)}</TableCell>
          {kind === EXPENSE && <TableCell className="text-right">{money(r.remainingReserve)}</TableCell>}
        </TableRow>)}</TableBody>
    </Table> : <Empty>Belum ada kategori pada periode ini.</Empty>;
}
export function BreadcrumbBack({ onClick, label }) { return <Button variant="ghost" size="sm" onClick={onClick}>
  <ChevronRight className="w-4 h-4 rotate-180"/>
  {label}
</Button>; }
