import { PeriodControls } from './PeriodControls.jsx'
import { chartMode } from '../../lib/pgPeriods.js'
import { CategoryChecklist } from '../huria/keuangan/CategoryChecklist.jsx'
import { useState } from 'react'
import { HURIA, saveDownload } from '../../api/finalApi.js'
import { useFinal } from '../../context/FinalSession.jsx'
import { useQuery, Load, Checklist, Field, useAction, ActionResult } from './Shared.jsx'
import { localDatasetView, INCOME } from '../../lib/finalFinance.js'
import { DateFilters, CustomExportDialog } from './DatasetPanel.jsx'
import { Button, Select, Input } from '../ui/index.jsx'

export function WithFinance({ children }) {
  const query = useQuery(HURIA + '/finance')
  return <Load query={query}>{children}</Load>
}
export function useLocalDataset(state, mode = 'week', studio = false) {
  const min = state.finance.start.slice(0, 7) + '-01',
    max = state.today
  const latest =
    state.finance.reports
      .map((r) => r.week)
      .sort()
      .at(-1) || max
  const defaults = { kind: INCOME, basis: 'gross', from: latest.slice(0, 7) + '-01', to: latest, mode }
  const [filters, setFilters] = useState(defaults)
  const [selection, setSelection] = useState(undefined)
  const [resolution, setResolution] = useState('auto')
  const apiFilters = studio ? { ...filters, mode: chartMode(filters, resolution) } : filters
  const valid = filters.from >= min && filters.from <= filters.to && filters.to <= max
  const request = { ...apiFilters, ...(selection === undefined ? {} : { categoryIds: selection }) }
  const master = useQuery(HURIA + '/dataset', apiFilters, valid)
  const filtered = useQuery(HURIA + '/dataset', request, valid && selection !== undefined)
  const query = selection === undefined ? master : filtered
  const view = query.data && localDatasetView(query.data)
  function update(patch) {
    setFilters((f) => ({ ...f, ...patch }))
    if (patch.kind || patch.from || patch.to) setSelection(undefined)
  }
  return {
    ...filters,
    min,
    max,
    resolution,
    setResolution: studio ? setResolution : undefined,
    rangeOk: valid,
    request,
    view,
    query,
    categories: master.data?.dataset.categories || [],
    ids: selection ?? master.data?.dataset.selectedIds ?? [],
    setSelection,
    selection,
    update,
    changeKind: (kind) => update({ kind, basis: 'gross' }),
    reset: () => {
      setFilters(defaults)
      setSelection(undefined)
    },
    series: (query.data?.dataset.series || []).map((s) => ({
      ...s.category,
      points: s.points.map((p) => ({ ...p, reported: p.observedCells, expected: p.expectedCells })),
    })),
    error: valid ? query.error || master.error : 'Rentang tanggal tidak valid.',
    loading: query.loading,
    retry: () => {
      master.reload()
      filtered.reload()
    },
  }
}
export function CategoryFilter({ q }) {
  return <CategoryChecklist hierarchical categories={q.categories} selected={q.ids} onChange={q.setSelection} />
}
export function SeriesControls({ q, extra }) {
  return (
    <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
      <PeriodControls
        filters={q}
        update={q.update}
        min={q.min}
        max={q.max}
        resolution={q.resolution}
        setResolution={q.setResolution}
      />
      {q.kind === INCOME && (
        <Field label="Dasar nominal">
          <Select value={q.basis} onChange={(e) => q.update({ basis: e.target.value })}>
            <option value="gross">Total pemasukan</option>
            <option value="local">Bagian Huria</option>
            <option value="central">Alokasi Pusat</option>
          </Select>
        </Field>
      )}
      {extra}
    </div>
  )
}
export function ExportSelection({ view, request, base = HURIA, central = false, onClose }) {
  const { api } = useFinal(),
    action = useAction()
  async function download(format) {
    await action.run(async () => {
      const headers = central
        ? { 'X-HKBP-Snapshot-Token': view.snapshotToken }
        : { 'X-HKBP-Expected-Version': String(view.version) }
      const file = await api(base + '/export/' + format, { body: request, headers, download: true })
      saveDownload(file, 'HKBP.' + format)
    })
  }
  return (
    <CustomExportDialog
      view={view}
      request={request}
      base={base}
      central={central}
      onClose={onClose}
      onFull={() => download('xlsx')}
      extra={
        <>
          <Button variant="outline" onClick={() => download('csv')} disabled={action.busy}>
            Unduh CSV
          </Button>
          <ActionResult action={action} />
        </>
      }
    />
  )
}
