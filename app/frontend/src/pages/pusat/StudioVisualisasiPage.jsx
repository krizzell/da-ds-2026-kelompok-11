import { chartMode } from '../../lib/pgPeriods.js'
import { useState } from 'react'
import { Download, Settings2 } from 'lucide-react'
import { PUSAT } from '../../api/finalApi.js'
import { useManagedScope, ScopeFilters } from '../../components/final/Directory.jsx'
import { useQuery, Load, Checklist, Field, Panel, DataTable } from '../../components/final/Shared.jsx'
import { DateFilters } from '../../components/final/DatasetPanel.jsx'
import { ExportSelection } from '../../components/final/StudioData.jsx'
import { Visuals, chartTypes } from '../../components/final/Visuals.jsx'
import { centralDatasetView, dayWIB, money } from '../../lib/finalFinance.js'
export function StudioVisualisasiPage() {
  const directory = useQuery('/keuangan/hierarchy?scope=managed')
  return <Load query={directory}>{(d) => <Studio directory={d} />}</Load>
}
function Studio({ directory }) {
  const scope = useManagedScope(directory),
    today = dayWIB()
  const [filters, setFilters] = useState({
    from: today.slice(0, 4) + '-01-01',
    to: today,
    mode: 'month',
    status: 'accepted',
    categoryMode: 'group',
  })
  const [keys, setKeys] = useState(undefined),
    [type, setType] = useState('line'),
    [exportOpen, setExportOpen] = useState(false)
  const update = (p) => {
    setFilters((f) => ({ ...f, ...p }))
    setKeys(undefined)
  }
  const [resolution, setResolution] = useState('auto')
  const base = { ...filters, ...scope.body, mode: chartMode(filters, resolution) }
  const valid = scope.valid && filters.from && filters.to && filters.from <= filters.to && filters.to <= today
  const master = useQuery(PUSAT + '/dataset', base, valid)
  const effective =
    keys ??
    (scope.selected.length > 1 && master.data
      ? master.data.categories.filter((c) => c.comparable).map((c) => c.key)
      : undefined)
  const request = { ...base, ...(effective === undefined ? {} : { categoryKeys: effective }) }
  const selection = useQuery(PUSAT + '/dataset', request, valid && effective !== undefined)
  const query = effective === undefined ? master : selection,
    view = query.data && centralDatasetView(query.data)
  const categories = master.data?.categories || []
  function focus(key) {
    const c = categories.find((v) => v.key === key)
    if (c && (scope.selected.length === 1 || c.comparable)) {
      const children = categories.filter((v) => v.parentKey === key)
      setKeys(children.length ? children.map((v) => v.key) : [key])
    }
  }
  return (
    <div className="flex flex-col gap-5 w-full font-sans">
      {/* 1. PAGE HEADER */}
      <div className="flex flex-wrap items-center justify-between gap-4 w-full">
        <div>
          <div className="text-xs font-bold text-muted tracking-wider uppercase mb-1 flex items-center gap-1.5">
            <span>HKBP · Studio Analisis & Visualisasi</span>
          </div>
          <h1 className="text-2xl sm:text-3xl font-extrabold text-ink tracking-tight">
            Visualisasi &amp; Komparasi Data
          </h1>
          <p className="text-xs sm:text-sm text-muted mt-0.5">
            Bandingkan bagian Pusat menurut wilayah, kategori dan periode.
          </p>
        </div>

        <button
          disabled={!view}
          onClick={() => setExportOpen(true)}
          className="h-9 px-4 rounded-full bg-primary text-white text-xs font-semibold flex items-center gap-2 hover:bg-primary-700 active:bg-primary-900 shadow-xs cursor-pointer transition-colors"
        >
          <Download className="w-3.5 h-3.5 text-white" />
          <span>Ekspor Hasil</span>
        </button>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-10 gap-5 items-start">
        <aside className="min-w-0 lg:col-span-3">
          <Panel title="Lingkup Wilayah">
            <ScopeFilters scope={scope} onChange={() => update({ categoryMode: 'group' })} />
          </Panel>
        </aside>
        <div className="min-w-0 lg:col-span-7 flex flex-col gap-5">
          <div className="bg-surface rounded-2xl border border-line p-4 sm:p-5 shadow-xs w-full">
            <div className="flex items-center gap-2 mb-3.5 pb-2.5 border-b border-line">
              <Settings2 className="w-4 h-4 text-primary" />
              <h2 className="text-sm font-bold text-ink">Parameter Visualisasi</h2>
            </div>
            <div className="kf-filters">
              <DateFilters
                resolution={resolution}
                setResolution={setResolution}
                filters={filters}
                update={update}
                min="2023-01-01"
                max={today}
              />
              <Field label="Status">
                <select value={filters.status} onChange={(e) => update({ status: e.target.value })}>
                  <option value="accepted">Diterima</option>
                  <option value="pending">Pending</option>
                  <option value="reported">Dilaporkan</option>
                </select>
              </Field>
              <Field label="Kategori">
                <select value={filters.categoryMode} onChange={(e) => update({ categoryMode: e.target.value })}>
                  <option value="group">Kelompok standar</option>
                  {scope.selected.length === 1 && <option value="detail">Kategori / subkategori</option>}
                </select>
              </Field>
              <Field label="Tipe grafik">
                <select value={type} onChange={(e) => setType(e.target.value)}>
                  {chartTypes.map(([id, label]) => (
                    <option key={id} value={id}>
                      {label}
                    </option>
                  ))}
                </select>
              </Field>
            </div>
            <details>
              <summary>Sumber Data &amp; Kategori</summary>
              <Checklist
                label="Kategori"
                items={categories.map((c) => ({
                  id: c.key,
                  name: c.name,
                  parentId: c.parentKey,
                  disabled: scope.selected.length > 1 && !c.comparable,
                  detail: c.availableHuriaIds.length + ' Huria',
                }))}
                selected={effective}
                onChange={setKeys}
              />
              {scope.selected.length > 1 && (
                <DataTable
                  searchable
                  headers={['Huria', 'Kategori eligible', 'Definisi pembanding']}
                  rows={(master.data?.eligibleDetails || []).map((c) => [
                    scope.selected.find((h) => h.id === c.huriaId)?.name,
                    c.name,
                    c.group,
                  ])}
                />
              )}
            </details>
          </div>
          {valid ? (
            <Load query={query}>
              {(d) => (
                <>
                  <Panel title="Total nominal terpilih">
                    <strong className="text-2xl text-primary">{money(d.total.value)}</strong>
                  </Panel>
                  <p className="text-sm text-muted">
                    {d.periods.length} periode ·{' '}
                    {{ week: 'Mingguan', month: 'Bulanan', year: 'Tahunan' }[base.mode]}
                  </p>
                  <Visuals
                    key={JSON.stringify(request)}
                    view={centralDatasetView(d)}
                    central
                    onSelect={focus}
                    controlledType={type}
                  />
                </>
              )}
            </Load>
          ) : (
            <p>Periksa rentang waktu dan wilayah yang dipilih.</p>
          )}
        </div>
      </div>
      {view && exportOpen && (
        <ExportSelection central base={PUSAT} view={view} request={request} onClose={() => setExportOpen(false)} />
      )}
    </div>
  )
}
