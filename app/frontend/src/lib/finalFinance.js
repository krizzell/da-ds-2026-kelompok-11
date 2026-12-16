export const INCOME='PEMASUKAN', EXPENSE='PENGELUARAN'
export const list=v=>Array.isArray(v)?v:[]
export const money=v=>v==null?'\u2014':`Rp${Number(v).toLocaleString('id-ID')}`
export const percent=v=>v==null?'N/A':`${Number(v).toLocaleString('id-ID',{maximumFractionDigits:2})}%`
export const knownSum=values=>{const a=values.filter(v=>v!=null);return a.length?a.reduce((s,v)=>s+v,0):null}
export function dayWIB(now=new Date()) { const p=new Intl.DateTimeFormat('en-CA',{timeZone:'Asia/Jakarta',year:'numeric',month:'2-digit',day:'2-digit'}).formatToParts(now); const v=Object.fromEntries(p.map(x=>[x.type,x.value]));return `${v.year}-${v.month}-${v.day}` }
export function addDays(day,n){const d=new Date(`${day}T00:00:00Z`);d.setUTCDate(d.getUTCDate()+n);return d.toISOString().slice(0,10)}
export function sundays(month){if(!/^\d{4}-\d{2}$/.test(month))return [];const a=[];for(let d=month+'-01';d.startsWith(month);d=addDays(d,1)){if(new Date(d+'T00:00:00Z').getUTCDay()===0)a.push(d)}return a}
export function lastEndedSunday(day){const wd=new Date(day+'T00:00:00Z').getUTCDay();return addDays(day,-(wd||7))}
export function cycleYear(day){return Number(day.slice(0,4))+(day.slice(5,7)==='12'?1:0)}
export function activeAt(c,day){return (c.from<=day&&(!c.until||day<c.until))||list(c.pastPeriods).some(p=>p.from<=day&&(!p.until||day<p.until))}
export function eligibleRows(finance,kind,days,currentWeek,prior=[]){
  const cats=list(finance.categories), out=new Map()
  const facilityAt=day=>list(finance.facilityPeriods).some(p=>p.from<=day&&(!p.until||day<p.until))
  for(const c of cats) if(c.kind===kind && days.some(day=>day>=finance.start&&activeAt(c,day)&&!cats.some(x=>x.parentId===c.id&&[x.from,...list(x.pastPeriods).map(p=>p.from)].some(from=>from<=day))&&(!c.parentId||cats.some(p=>p.id===c.parentId&&activeAt(p,day)))&&(!c.facility||(facilityAt(day)&&facilityAt(currentWeek))))) {
    out.set(c.id,{id:c.id,name:c.name,parentId:c.parentId,parentName:cats.find(p=>p.id===c.parentId)?.name,facility:!!c.facility,checked:false,amount:'0'})
  }
  for(const r of list(prior))out.set(r.categoryId,{id:r.categoryId,name:r.name,parentId:r.parentId,parentName:r.parentName,facility:!!r.facility,checked:!!r.checked,amount:String(r.amount)})
  return [...out.values()].sort((a,b)=>(a.parentName||a.name).localeCompare(b.parentName||b.name,'id')||a.name.localeCompare(b.name,'id'))
}
export function intMoney(s,max=1000000000000){if(!/^\d+$/.test(String(s)))throw new Error('Nominal wajib bilangan rupiah bulat nonnegatif.');const n=Number(s);if(!Number.isSafeInteger(n)||n>max)throw new Error('Nominal melebihi batas yang diizinkan.');return n}
export function inputRows(rows){return rows.filter(r=>r.checked).map(r=>({id:r.id,amount:intMoney(r.amount),checked:true}))}
export function requestID(crypto=globalThis.crypto){return [...crypto.getRandomValues(new Uint8Array(16))].map(x=>x.toString(16).padStart(2,'0')).join('')}
export const STATUS={NOT_APPLICABLE:'Belum berlaku',NOT_REPORTED:'Belum dilaporkan',PENDING:'Menunggu kelengkapan',READY:'Siap divalidasi',ACCEPTED:'Diterima',REOPENED:'Dibuka kembali',TEPAT_WAKTU:'Tepat waktu',TERLAMBAT_SUDAH_LAPOR:'Terlambat, sudah lapor',TERLAMBAT_BELUM_LAPOR:'Terlambat, belum lapor',SEDANG_BERJALAN:'Sedang berjalan',JATUH_TEMPO:'Jatuh tempo',MENUNGGU_LAPORAN:'Menunggu laporan'}
export const statusTone=s=>s==='ACCEPTED'||s==='TEPAT_WAKTU'?'ok':typeof s==='string'&&s.startsWith('TERLAMBAT')?'late':s==='SEDANG_BERJALAN'||s==='JATUH_TEMPO'?'ongoing':'neutral'
export const statusText=s=>STATUS[s]||s||'\u2014'
export const coverageText=c=>`${c?.reported??0}/${c?.expected??0} minggu selesai dilaporkan`
export function localDatasetView(envelope){const d=envelope.dataset;return {total:d.total,periods:list(d.periods).map(p=>({...p.selected,coverage:p.coverage})),categories:list(d.categories).map(c=>({...c,key:c.id,parentKey:c.parentId})),series:list(d.series).map(s=>({key:s.category.id,name:s.category.name,points:s.points})),rows:list(d.series).flatMap(s=>list(s.points).map(p=>({...p,key:s.category.id,name:s.category.name}))),observations:list(d.observations).map(o=>({...o,key:o.seriesId})),selected:list(d.selectedIds),version:envelope.version,today:envelope.today}}
export function centralDatasetView(d){
 const names=new Map(list(d.categories).map(c=>[c.key,c.name])),owners=new Map(list(d.owners).map(o=>[o.huriaId,o])),acc=new Map()
 const rows=list(d.rows).map(r=>{const key=JSON.stringify([r.categoryKey,r.period]),p=acc.get(key)||{period:r.period,value:null,expectedCells:0,observedCells:0,complete:true};if(r.value!=null)p.value=(p.value??0)+r.value;p.expectedCells+=r.expectedCells;p.observedCells+=r.observedCells;p.complete=p.complete&&r.complete;acc.set(key,p);return {...r,key:r.categoryKey,name:names.get(r.categoryKey)||r.categoryKey,owner:owners.get(r.huriaId)?.huriaName||r.huriaId}})
 const series=list(d.selectedKeys).map(key=>({key,name:names.get(key)||key,points:list(d.periods).map(p=>acc.get(JSON.stringify([key,p.period]))||{period:p.period,value:null,expectedCells:0,observedCells:0,complete:false})}))
 return {total:d.total,periods:list(d.periods),categories:list(d.categories),series,rows,owners:list(d.owners),observations:list(d.observations).map(o=>({...o,key:o.categoryKey})),selected:list(d.selectedKeys),snapshotToken:d.snapshotToken}
}
export function kpiChange(k){return k?.percent!=null?`${k.percent>0?'+':''}${percent(k.percent)} vs pembanding`:k?.difference!=null?`${money(k.difference)} selisih; basis nol`:'N/A - pembanding belum sebanding/lengkap'}
