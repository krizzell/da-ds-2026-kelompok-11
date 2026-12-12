import {useState} from 'react'
import {Building2,Church,ChevronRight,ArrowLeft} from 'lucide-react'
import {Card,Button,Input} from '../ui/index.jsx'
import {DataTable,Load,useQuery,Panel} from './Shared.jsx'
import {money} from '../../lib/finalFinance.js'
import {PUSAT,qs} from '../../api/finalApi.js'
export function parseManaged(directory,path) {
 const [,menu,level,id,period]=path.split('/')
 const h=level==='huria'&&directory.huria.find(x=>x.id===id)
 const r=(h||level==='ressort')&&directory.resorts.find(x=>x.id===(h?h.parent:id))
 const d=(r||level==='distrik')&&directory.districts.find(x=>x.id===(r?r.parent:id))
 return {menu,h,r,d,period,invalid:!!level&&(!d||level==='huria'&&!h||level==='ressort'&&!r)}
}
export function ManagedPaths({directory,path,onNavigate,children,action}) {
 const [search,setSearch]=useState(''),ctx=parseManaged(directory,path),{menu,h,r,d,period,invalid}=ctx
 const root='/'+menu
 const nodes=r?directory.huria.filter(x=>x.parent===r.id):d?directory.resorts.filter(x=>x.parent===d.id):directory.districts
 const labeled=[[root,'Distrik'],...(d?[[root+'/distrik/'+d.id,d.name]]:[]),...(r?[[root+'/ressort/'+r.id,r.name]]:[]),...(h?[[root+'/huria/'+h.id,h.name]]:[])]
 return <>{invalid?<Panel title="Wilayah tidak ditemukan"><Button onClick={()=>onNavigate(root)}>Ke daftar distrik</Button></Panel>:<>
 <nav className="flex flex-wrap gap-2 items-center" aria-label="Jalur wilayah">{labeled.map(([url,label],i)=><span className="inline-flex gap-1 items-center" key={url}>{i>0&&<ChevronRight size={15}/>}<Button size="sm" variant="ghost" onClick={()=>onNavigate(url)}>{label}</Button></span>)}{period&&<span>{period}</span>}</nav>
 {h?children(ctx):<><Panel title={r?'Pilih Huria':d?'Pilih ressort':'Pilih distrik'}><Input placeholder="Cari wilayah..." value={search} onChange={e=>setSearch(e.target.value)}/><div className="grid sm:grid-cols-2 xl:grid-cols-3 gap-4">
 {nodes.filter(n=>(n.id+' '+n.name).toLowerCase().includes(search.toLowerCase())).map(n=><Card key={n.id}><button className="flex items-center gap-3 w-full text-left font-semibold hover:text-primary" onClick={()=>onNavigate(root+'/'+(r?'huria':d?'ressort':'distrik')+'/'+n.id)}>{r?<Church/>:<Building2/>}{n.name}<ChevronRight className="ml-auto" size={17}/></button></Card>)}</div></Panel>{action?.(ctx)}</>}</>}</>
}
export function Decisions({owner,reference,target=false}){
 const [before,setBefore]=useState(''),[revision,setRevision]=useState(null)
 const detail=useQuery(qs(PUSAT+'/decision-revision',{huriaId:owner,version:revision}),undefined,revision!==null)
 const q=useQuery(qs(PUSAT+'/decision-history',{huriaId:owner,beforeVersion:before}))
 return <Panel title="Histori keputusan"><Load query={q}>{v=><><DataTable headers={['Versi','Keputusan','Periode','Waktu','Pelaksana','Alasan','Detail']} rows={v.events.filter(e=>e.reference===String(reference)&&(target?e.action==='central-target':e.action!=='central-target')).map(e=>[e.version,e.action,e.reference,e.at,e.actor,e.reason||'—',<Button size="sm" variant="outline" onClick={()=>setRevision(e.version)}>Lihat revisi</Button>])}/>{v.nextBeforeVersion&&<Button onClick={()=>setBefore(v.nextBeforeVersion)}>Lebih lama</Button>}{before&&<Button onClick={()=>setBefore('')}>Terbaru</Button>}</>}</Load>{revision!==null&&<Load query={detail}>{v=><div><b>Revisi {v.sequence} · {v.status}</b><p>Nominal keputusan tersimpan {money(v.amount)}</p>{target&&<p>Basis A {money(v.basisA)} · B {money(v.basisB)} · Rekomendasi {money(v.suggested)}</p>}<p>{v.reason}</p></div>}</Load>}</Panel>
}
