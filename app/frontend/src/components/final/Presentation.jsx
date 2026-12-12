import { AlertCircle, Loader2, CalendarDays } from 'lucide-react'
import { Button, Card } from '../ui/index.jsx'
import {kindLabel, INCOME, EXPENSE} from '../../lib/keuangan.js'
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
export function KindTabs({ value, onChange }) { return <div className="flex flex-wrap gap-2" role="group" aria-label="Jenis keuangan">{[INCOME, EXPENSE].map(k => <Button type="button" key={k} variant={k === value ? 'primary' : 'outline'} aria-pressed={k === value} onClick={() => onChange(k)}>{kindLabel(k)}</Button>)}</div>; }
