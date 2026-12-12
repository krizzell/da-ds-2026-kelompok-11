// Only the already authorized dataset view is projected. Never use private finance
// objects to construct a Pusat workbook. Null remains an empty cell.
import {STYLES} from '../utils/excelExporter.js'
const cols={period:['Periode',r=>r.period],category:['Kategori',r=>r.name],owner:['Huria',r=>r.owner||r.huriaId],week:['Minggu',r=>r.week],group:['Kelompok',r=>r.group],value:['Nominal (Rp)',r=>r.value],observed:['Sel tercatat',r=>r.observedCells],expected:['Sel diharapkan',r=>r.expectedCells],complete:['Kelengkapan',r=>r.complete===true?'Lengkap':r.availability||'Belum lengkap']}
export const exportColumns=central=>Object.entries(cols).filter(([k])=>central||k!=='owner').map(([key,[label]])=>({key,label}))
export const exportGroups=[['periods','Periode'],['rows','Data Tabel'],['observations','Observasi']]
export function sameDatasetPin(before,after,central){return central?!!before.snapshotToken&&before.snapshotToken===after.snapshotToken:Number.isSafeInteger(before.version)&&before.version===after.version&&typeof before.today==='string'&&before.today===after.today}
const safeCell=value=>value==null?null:typeof value==='number'&&Math.abs(value)>=1e15?String(value):value
export function customSheets(view,request,central,groups,columns){
 if(!groups.length||!columns.length||groups.some(g=>!exportGroups.some(([k])=>k===g))||columns.some(c=>!exportColumns(central).some(x=>x.key===c)))throw new Error('Pilihan ekspor tidak valid')
 const info={name:'Informasi & Filter',rows:[['Cakupan',central?'Bagian Pusat':'Huria sendiri'],['Nominal total tercatat',safeCell(view.total.value)],['Sel tercatat',view.total.observedCells],['Sel diharapkan',view.total.expectedCells],['Filter',JSON.stringify(request)],['Versi snapshot',central?view.snapshotToken:String(view.version)],['Tanggal WIB',view.today??null],['Keterangan','Rekap per periode, kategori dan observasi memiliki grain berbeda. Jangan jumlahkan antar sheet. Sel kosong bukan nol.']]}
 const applicable={periods:['period','value','observed','expected','complete'],rows:['owner','category','period','value','observed','expected','complete'],observations:['owner','week','category','group','value']}
 const sheets=exportGroups.filter(([k])=>groups.includes(k)).map(([key,name])=>{
  const chosen=columns.filter(c=>applicable[key].includes(c));if(!chosen.length)throw new Error('Pilih kolom yang berlaku pada sheet '+name)
  return {name,rows:[chosen.map(c=>({value:cols[c][0],style:STYLES.HEADER})),...view[key].map(row=>chosen.map(c=>safeCell(cols[c][1](row))))]}
 })
 return [info,...sheets]
}
