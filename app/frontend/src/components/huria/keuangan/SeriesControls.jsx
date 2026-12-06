import { useState, useEffect } from 'react';
import { useKeuangan } from '../../../context/KeuanganContext';
import { getSeries, errorText } from '../../../api/keuanganApi';
import { Input, Select } from '../../ui';
import { INCOME, EXPENSE, validRange } from '../../../lib/keuangan';
export function useSeriesRequest(initialMode = 'week') {
    const { data, month } = useKeuangan();
    const [kind, setKind] = useState(INCOME), [basis, setBasis] = useState('local'), [mode, setMode] = useState(initialMode);
    const [from, setFrom] = useState(month), [to, setTo] = useState(month);
    const [selection, setSelection] = useState(null);
    const categories = data.finance.categories.filter(c => c.kind === kind);
    const ids = selection === null ? categories.map(c => c.id) : selection.filter(id => categories.some(c => c.id === id));
    const changeKind = v => { setKind(v); setBasis(v === EXPENSE ? 'gross' : 'local'); setSelection(null); };
    const changeMode = v => { setMode(v); if (v === 'year') {
        const start = from.slice(0, 4) + '-01', end = from.slice(0, 4) + '-12';
        setFrom(start < data.finance.start.slice(0, 7) ? data.finance.start.slice(0, 7) : start);
        setTo(end > data.today.slice(0, 7) ? data.today.slice(0, 7) : end);
    } };
    const rangeOk = validRange(from, to, data.finance.start.slice(0, 7), data.today.slice(0, 7));
    const request = { from, to, kind, basis, mode, categoryIds: ids };
    return { kind, changeKind, basis, setBasis, mode, setMode: changeMode, from, setFrom, to, setTo, categories, ids, setSelection, rangeOk, request };
}
export function useSeriesData(request, rangeOk) {
    const { data } = useKeuangan();
    const [state, setState] = useState({ key: '', value: null, error: '' }), [retry, setRetry] = useState(0);
    const key = JSON.stringify([request, data.finance.version, retry, rangeOk]);
    useEffect(() => { let live = true; if (rangeOk)
        getSeries(request).then(value => { if (live)
            setState({ key, value, error: '' }); }).catch(e => { if (live)
            setState({ key, value: null, error: errorText(e) }); }); return () => { live = false; }; }, [key]);
    return { series: state.key === key ? state.value?.series || [] : [], error: !rangeOk ? 'Rentang periode tidak valid.' : state.key === key ? state.error : '', loading: rangeOk && state.key !== key, retry: () => setRetry(n => n + 1) };
}
export function SeriesControls({ q, extra }) {
    const { data } = useKeuangan(), min = data.finance.start.slice(0, 7), max = data.today.slice(0, 7);
    return <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
      <label className="text-xs font-semibold text-muted">Mode periode<Select className="mt-1" value={q.mode} onChange={e => q.setMode(e.target.value)}>
          <option value="week">Mingguan</option>
          <option value="month">Bulanan</option>
          <option value="year">Tahunan</option>
        </Select></label>
      <label className="text-xs font-semibold text-muted">Dari bulan<Input className="mt-1" type="month" min={min} max={max} value={q.from} onChange={e => q.setFrom(e.target.value)}/></label>
      <label className="text-xs font-semibold text-muted">Sampai bulan<Input className="mt-1" type="month" min={min} max={max} value={q.to} onChange={e => q.setTo(e.target.value)}/></label>
      {q.kind === INCOME && <label className="text-xs font-semibold text-muted">Dasar nominal<Select className="mt-1" value={q.basis} onChange={e => q.setBasis(e.target.value)}>
          <option value="gross">Total pemasukan (100%)</option>
          <option value="local">Bagian Huria (45%)</option>
          <option value="central">Alokasi Pusat (55%)</option>
        </Select></label>}
      {extra}
    </div>;
}
