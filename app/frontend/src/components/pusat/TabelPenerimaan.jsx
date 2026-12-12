import {useMemo, useState} from 'react'
import {ArrowUpDown, Download, FileSpreadsheet, Search} from 'lucide-react'
import {Pagination} from '../ui'
import {HkCheckbox} from '../FilterControls'
import {CustomExportDialog} from '../final/DatasetPanel'
import {ActionResult, useAction} from '../final/Shared'
import {useFinal} from '../../context/FinalSession'
import {PUSAT, saveDownload} from '../../api/finalApi'
import {exportToCSV} from '../../utils/formatters'
import {money} from '../../lib/finalFinance'

const toolbar = 'h-9 px-3 sm:px-3.5 rounded-full border border-line bg-surface text-ink text-xs font-semibold flex items-center gap-1.5 hover:bg-primary-50 hover:text-primary transition-colors cursor-pointer'
const definitions = {
  rows: ['Rekap per kategori', ['Distrik', 'Ressort', 'Huria', 'Kategori', 'Periode', 'Nominal', 'Cakupan']],
  periods: ['Total per periode', ['Periode', 'Nominal', 'Sel tercatat', 'Sel diharapkan']],
  observations: ['Observasi kategori-minggu', ['Distrik', 'Ressort', 'Huria', 'Kategori', 'Minggu', 'Nominal']],
}
function tableRows(view, grain) {
  if (grain === 'periods') return view.periods.map(p => [p.period, p.value, p.observedCells, p.expectedCells])
  const owners = new Map(view.owners.map(o => [o.huriaId, o]))
  return view[grain].map(r => {
    const o = owners.get(r.huriaId)
    const fields = [o?.districtName, o?.resortName, o?.huriaName || r.huriaId]
    if (grain === 'observations') return [...fields, [r.parentName, r.name].filter(Boolean).join(' / '), r.week, r.value]
    return [...fields, r.name, r.period, r.value, r.observedCells + '/' + r.expectedCells]
  })
}
function safeText(value) {
  return typeof value === 'string' && /^\s*[=+@-]/.test(value) ? "'" + value : value
}

export default function TabelPenerimaan({view, request}) {
  const {api} = useFinal()
  const action = useAction()
  const [grain, setGrain] = useState('rows')
  const [term, setTerm] = useState(''), [min, setMin] = useState(''), [max, setMax] = useState('')
  const [sort, setSort] = useState({index: 0, direction: 1}), [page, setPage] = useState(1)
  const [selection, setSelection] = useState(new Set()), [dialog, setDialog] = useState(false)
  const [label, headers] = definitions[grain], amountIndex = headers.indexOf('Nominal')
  const invalidRange = min !== '' && max !== '' && Number(max) < Number(min)
  const filtered = useMemo(() => {
    const query = term.trim().toLocaleLowerCase('id')
    return tableRows(view, grain).map((cells, id) => ({id, cells})).filter(({cells}) => {
      const n = cells[amountIndex]
      return (!query || cells.some(c => String(c ?? '').toLocaleLowerCase('id').includes(query)))
        && (!min || (n != null && n >= Number(min))) && (!max || (n != null && n <= Number(max)))
    }).sort((a, b) => {
      const x = a.cells[sort.index], y = b.cells[sort.index]
      if (x == null || y == null) return Number(x == null) - Number(y == null)
      return sort.direction * (typeof x === 'number' && typeof y === 'number' ? x-y : String(x).localeCompare(String(y),'id',{numeric:true}))
    })
  }, [view, grain, term, min, max, sort, amountIndex])
  const pages = Math.max(1, Math.ceil(filtered.length / 20)), current = Math.min(page,pages)
  const paged = filtered.slice((current-1)*20, current*20)
  const picked = filtered.filter(r => selection.has(r.id))
  const toggle = (ids, add) => setSelection(prev => {
    const next = new Set(prev)
    for (const id of ids) { if (add) next.add(id); else next.delete(id) }
    return next
  })
  const checkedPage = paged.length > 0 && paged.every(r => selection.has(r.id))
  function resetRows() {setTerm(''); setMin(''); setMax(''); setPage(1); setSelection(new Set())}
  async function exportVisible() {
    await action.run(async () => {
      const fresh = await api(PUSAT + '/dataset', {body:request})
      if (fresh.snapshotToken !== view.snapshotToken) throw new Error('Data berubah. Muat ulang tabel sebelum mengekspor.')
      const rows = picked.length ? picked : filtered
      exportToCSV(rows.map(({cells}) => Object.fromEntries(headers.map((h,i) => [h,safeText(cells[i])]))), 'Penerimaan-Pusat-'+grain+'.csv')
    })
  }
  async function fullWorkbook() {
    await action.run(async () => {
      const file = await api(PUSAT+'/export/xlsx',{body:request,headers:{'X-HKBP-Snapshot-Token':view.snapshotToken},download:true})
      saveDownload(file,'Penerimaan-Pusat.xlsx')
    })
  }
  return <div className="relative bg-surface rounded-2xl border border-line shadow-xs w-full">
    <div className="p-4 sm:p-5 border-b border-line flex flex-col gap-3 rounded-t-2xl">
      <div className="flex flex-wrap items-start justify-between gap-3 min-w-0">
        <div className="min-w-0 flex-1 pr-2">
          <div className="text-[11px] font-mono text-muted mb-0.5 truncate">Bagian Pusat HKBP</div>
          <div className="flex items-center gap-2 min-w-0 flex-wrap">
            <h2 className="text-base sm:text-lg font-bold text-ink whitespace-nowrap shrink-0">{label}</h2>
            <span className="text-[11px] font-semibold text-primary bg-primary-50 px-2.5 py-0.5 rounded-full border border-primary-100">{filtered.length} baris dalam cakupan</span>
          </div>
        </div>
        <div className="flex items-center gap-2 sm:gap-2.5 shrink-0 flex-wrap">
          <div className="relative">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-3.5 h-3.5 text-muted/60 pointer-events-none"/>
            <input value={term} onChange={e=>{setTerm(e.target.value);setPage(1)}} placeholder="Cari baris..." aria-label="Cari baris"
              className="h-9 w-32 sm:w-36 md:w-44 pl-8 pr-3 rounded-full border border-line bg-canvas text-ink text-xs outline-none focus:bg-surface focus:border-primary-500 focus:ring-2 focus:ring-primary-400/30 transition-all"/>
          </div>
          <button className={toolbar} disabled={!filtered.length || action.busy} onClick={exportVisible}><Download size={15}/>{picked.length ? 'CSV pilihan ('+picked.length+')' : 'Ekspor CSV'}</button>
          <button className={toolbar} onClick={()=>setDialog(true)}><FileSpreadsheet size={15}/>Custom Export Excel</button>
        </div>
      </div>
      <div className="kf-filters">
        <label className="kf-field">Tabel<select value={grain} onChange={e=>{setGrain(e.target.value);setSort({index:0,direction:1});resetRows()}}>{Object.entries(definitions).map(([key,[name]])=><option key={key} value={key}>{name}</option>)}</select></label>
        <label className="kf-field">Minimum (Rp)<input type="number" min="0" value={min} onChange={e=>{setMin(e.target.value);setPage(1)}}/></label>
        <label className="kf-field">Maksimum (Rp)<input type="number" min="0" value={max} onChange={e=>{setMax(e.target.value);setPage(1)}}/></label>
        <button className="kf-link" onClick={resetRows}>Reset tabel</button>
      </div>
      {invalidRange && <p role="alert">Maksimum harus sama dengan atau lebih besar dari minimum.</p>}
      <ActionResult action={action}/>
    </div>
    <div className="overflow-x-auto"><table className="w-full border-collapse text-xs"><thead className="bg-canvas"><tr>
      <th className="p-3 text-left"><HkCheckbox checked={checkedPage} aria-label="Pilih halaman" onChange={()=>toggle(paged.map(r=>r.id),!checkedPage)}/></th>
      {headers.map((name,i)=><th key={name} className="p-3 whitespace-nowrap text-left"><button className="inline-flex items-center gap-1" onClick={()=>setSort({index:i,direction:sort.index===i?-sort.direction:1})}>{name}<ArrowUpDown size={12}/></button></th>)}</tr></thead>
      <tbody className="divide-y divide-line">{paged.length ? paged.map(({cells,id})=><tr key={id} className={'h-12 transition-colors '+(selection.has(id)?'bg-primary-50/70':'hover:bg-primary-50/50')}>
        <td className="p-3 sticky left-0 bg-surface"><HkCheckbox checked={selection.has(id)} aria-label={'Pilih baris '+(id+1)} onChange={()=>toggle([id],!selection.has(id))}/></td>
        {cells.map((v,i)=><td key={i} className={i===amountIndex?'p-3 text-right font-bold text-primary bg-primary-50/30 whitespace-nowrap':'p-3 whitespace-nowrap text-ink'}>{i===amountIndex?money(v):v??'—'}</td>)}</tr>)
        :<tr><td colSpan={headers.length+1} className="py-12 text-center text-muted">Tidak ada data yang sesuai dengan pencarian atau filter aktif</td></tr>}</tbody></table></div>
    <Pagination className="px-4" currentPage={current} totalPages={pages} onPageChange={setPage}/>
    {dialog && <CustomExportDialog central view={view} request={request} base={PUSAT} onClose={()=>setDialog(false)} onFull={fullWorkbook} extra={<p className="text-xs text-muted">Workbook mengikuti cakupan wilayah, periode dan kategori. Gunakan CSV pilihan untuk baris yang dicentang atau disaring pada tabel.</p>}/>}
  </div>
}
