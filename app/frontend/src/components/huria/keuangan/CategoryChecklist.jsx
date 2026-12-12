import { useState } from 'react';
import { Search, ChevronDown, ChevronRight } from 'lucide-react';
import { Button, Input, Badge } from '../../ui';
export function CategoryChecklist({ categories, selected, onChange, hierarchical=false }) {
    const [query, setQuery] = useState(''), [folded, setFolded] = useState([]);
    const groups = Object.entries(categories.filter(c => `${c.name} ${c.group}`.toLowerCase().includes(query.toLowerCase())).reduce((a, c) => { (a[c.group] ??= []).push(c); return a; }, Object.create(null)));
    const children=new Map()
    for(const c of categories){if(c.parentId){const a=children.get(c.parentId)||[];a.push(c.id);children.set(c.parentId,a)}}
    const leaves = ids => [...new Set(ids.flatMap(id => hierarchical && children.has(id) ? children.get(id) : [id]))]
    const effective=leaves(selected);
    const toggle = (ids, checked) => onChange(checked ? [...new Set([...effective, ...leaves(ids)])] : effective.filter(id => !leaves(ids).includes(id)));
    return <div className="space-y-3">
      <div className="relative">
        <Search className="absolute left-3 top-2.5 w-4 h-4 text-muted"/>
        <Input className="pl-9" placeholder="Cari kategori..." value={query} onChange={e => setQuery(e.target.value)}/>
      </div>
      <div className="flex flex-wrap gap-2">
        <Button variant="outline" size="sm" onClick={() => onChange(hierarchical?categories.filter(c=>!c.parentId).map(c=>c.id):categories.map(c => c.id))}>Pilih semua</Button>
        <Button variant="ghost" size="sm" onClick={() => onChange([])}>Kosongkan</Button>
      </div>
      <Badge>{effective.length} / {leaves(categories.map(c=>c.id)).length} kategori</Badge>
      <div className="max-h-80 overflow-y-auto divide-y divide-line">
        {groups.map(([group, items]) => { const ids = items.map(c => c.id), all = leaves(ids).every(id => effective.includes(id)), some = leaves(ids).some(id => effective.includes(id)); return <div key={group} className="py-2">
          <div className="flex items-center gap-2">
            <button aria-label={`${folded.includes(group) ? 'Buka' : 'Tutup'} ${group}`} onClick={() => setFolded(p => p.includes(group) ? p.filter(x => x !== group) : [...p, group])}>{folded.includes(group) ? <ChevronRight className="w-4 h-4"/> : <ChevronDown className="w-4 h-4"/>}</button>
            <label className="flex gap-2 items-center text-sm font-semibold">
              <input type="checkbox" className="accent-primary" checked={all} ref={el => { if (el)
        el.indeterminate = some && !all; }} onChange={e => toggle(ids, e.target.checked)}/>
              {group}
            </label>
          </div>
          {!folded.includes(group) && items.map(c => <label key={c.id} className="ml-7 py-1.5 flex items-center gap-2 text-xs">
                <input type="checkbox" className="accent-primary" checked={leaves([c.id]).every(id=>effective.includes(id))} onChange={e => hierarchical && children.has(c.id) && e.target.checked ? onChange([...selected.filter(id=>!children.get(c.id).includes(id)&&id!==c.id),c.id]) : toggle([c.id], e.target.checked)}/>
                {c.parentId?'↳ ':''}{c.name}
                {c.until && <span className="text-muted">(histori)</span>}
              </label>)}
        </div>; })}
        {!groups.length && <p className="text-xs text-muted py-4">Tidak ada kategori.</p>}
      </div>
    </div>;
}
