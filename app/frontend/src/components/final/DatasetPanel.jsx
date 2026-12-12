import { useState } from 'react'
import { Modal } from '../ui/index.jsx'
import { exportToExcel } from '../../utils/excelExporter.js'
import { customSheets, exportGroups, exportColumns, sameDatasetPin } from '../../lib/finalCustomExport.js'
import { centralDatasetView, localDatasetView } from '../../lib/finalFinance.js'
import { useFinal } from '../../context/FinalSession.jsx'
import { saveDownload } from '../../api/finalApi.js'
import { Button, Panel, DataTable, Metrics, Notice, ActionResult, useAction } from './Shared.jsx'
import { Visuals } from './Visuals.jsx'
import { money } from '../../lib/finalFinance.js'
export { PeriodControls as DateFilters } from './PeriodControls.jsx'

export function DatasetPanel({
  view,
  request,
  base,
  central = false,
  visual = false,
  onSelect,
  onReload,
  allocationRows,
}) {
  const { api } = useFinal(),
    a = useAction(),
    [dialog, setDialog] = useState(false)
  async function download(format) {
    await a.run(async () => {
      const header = central
        ? { 'X-HKBP-Snapshot-Token': view.snapshotToken }
        : { 'X-HKBP-Expected-Version': String(view.version) }
      const file = await api(base + '/export/' + format, { body: request, headers: header, download: true })
      saveDownload(file, 'HKBP-' + format + '.' + format)
    }, 'File ekspor diterima.')
  }
  return (
    <>
      <Metrics
        items={[
          {
            label: 'Total nominal tercatat',
            value: view.total.value,
            detail: view.total.complete ? 'Cakupan lengkap' : 'Cakupan parsial / belum tersedia',
          },
          {
            label: 'Kelengkapan sel',
            text: `${view.total.observedCells}/${view.total.expectedCells}`,
            detail: 'Kategori-minggu',
          },
          { label: 'Periode', text: String(view.periods.length), detail: request.from + ' sampai ' + request.to },
        ]}
      />
      <Panel
        title="Ekspor hasil filter"
        detail={
          central
            ? 'Bagian Pusat saja. Token snapshot memeriksa versi cakupan.'
            : `Versi data ${view.version}. Unduhan menggunakan filter dan versi yang sama.`
        }
      >
        <div className="kf-actions">
          <Button disabled={a.busy} onClick={() => download('csv')}>
            Unduh CSV
          </Button>
          <Button disabled={a.busy} onClick={() => setDialog(true)}>
            Custom Export Excel
          </Button>
          <Button secondary disabled={a.busy} onClick={onReload}>
            Muat ulang dataset
          </Button>
        </div>
        <ActionResult action={a} />
      </Panel>
      {dialog && (
        <CustomExportDialog
          view={view}
          request={request}
          central={central}
          base={base}
          onClose={() => setDialog(false)}
          onFull={() => download('xlsx')}
        />
      )}
      {visual ? (
        <Visuals
          key={JSON.stringify(request)}
          view={view}
          central={central}
          onSelect={onSelect}
          allocationRows={allocationRows}
        />
      ) : (
        <>
          <Panel title="Total per periode">
            <DataTable
              searchable
              headers={['Periode', 'Nominal', 'Observasi', 'Laporan', 'Status']}
              rows={view.periods.map((p) => [
                p.period,
                money(p.value),
                `${p.observedCells}/${p.expectedCells}`,
                `${p.coverage?.reported ?? 0}/${p.coverage?.expected ?? 0}`,
                p.complete ? 'Lengkap' : p.availability || 'Parsial / kosong',
              ])}
            />
          </Panel>
          <Panel
            title="Data Tabel"
            detail="Setiap baris merupakan rekap kategori dan periode (serta Huria untuk Pusat), bukan transaksi individual."
          >
            <DataTable
              searchable
              headers={[
                ...(central ? ['Distrik', 'Ressort', 'Huria'] : []),
                'Kategori',
                'Periode',
                'Nominal',
                'Observasi',
                'Kelengkapan',
              ]}
              rows={view.rows.map((r) => [
                ...(central
                  ? [
                      view.owners.find((o) => o.huriaId === r.huriaId)?.districtName,
                      view.owners.find((o) => o.huriaId === r.huriaId)?.resortName,
                      r.owner,
                    ]
                  : []),
                <button className="kf-link" onClick={() => onSelect(r.key)}>
                  {r.name}
                </button>,
                r.period,
                money(r.value),
                `${r.observedCells}/${r.expectedCells}`,
                r.complete ? 'Lengkap' : r.availability || 'Belum lengkap',
              ])}
            />
            <Notice>
              Sel kosong tidak sama dengan nol. Pilihan induk dan anak dideduplikasi oleh server; jangan
              menjumlahkan subtotal dari grain berbeda.
            </Notice>
          </Panel>
          <Panel title="Observasi kategori-minggu" detail="Nama historis diambil dari snapshot laporan.">
            <DataTable
              searchable
              headers={[...(central ? ['Huria ID'] : []), 'Minggu', 'Kategori', 'Kelompok', 'Nominal']}
              rows={view.observations.map((r) => [
                ...(central ? [r.huriaId] : []),
                r.week,
                `${r.parentName ? r.parentName + ' / ' : ''}${r.name}`,
                r.group,
                money(r.value),
              ])}
            />
          </Panel>
        </>
      )}
    </>
  )
}

export function CustomExportDialog({ view, request, central, base, onClose, onFull, extra }) {
  const { api } = useFinal(),
    a = useAction()
  const [groups, setGroups] = useState(exportGroups.map((x) => x[0])),
    [columns, setColumns] = useState(exportColumns(central).map((x) => x.key))
  const toggle = (set, key) => set((v) => (v.includes(key) ? v.filter((x) => x !== key) : [...v, key]))
  async function custom() {
    await a.run(async () => {
      const fresh = await api(base + '/dataset', { body: request }),
        next = central ? centralDatasetView(fresh) : localDatasetView(fresh)
      if (!sameDatasetPin(view, next, central))
        throw new Error('Snapshot berubah. Tutup dialog dan muat ulang dataset.')
      const sheets = customSheets(next, request, central, groups, columns)
      exportToExcel({ filename: 'HKBP_Custom_Export.xlsx', sheets })
    }, 'Workbook custom dibuat dari snapshot yang sama.')
  }
  return (
    <Modal
      isOpen
      title="Custom Export Excel"
      onClose={a.busy ? () => {} : onClose}
      footer={
        <>
          <Button secondary disabled={a.busy} onClick={onClose}>
            Tutup
          </Button>
          <Button
            secondary
            disabled={a.busy}
            onClick={() => {
              onFull()
            }}
          >
            Workbook lengkap
          </Button>
          <Button disabled={a.busy || !groups.length || !columns.length} onClick={custom}>
            Ekspor pilihan
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        {extra}
        <p className="text-sm text-muted">
          Pilih sheet dan kolom. Informasi filter disertakan otomatis. Nominal berasal dari dataset yang telah
          divalidasi ulang, bukan perhitungan browser.
        </p>
        <div className="space-y-2">
          <b>Sheet</b>
          {exportGroups.map(([key, label]) => (
            <label className="kf-check" key={key}>
              <input type="checkbox" checked={groups.includes(key)} onChange={() => toggle(setGroups, key)} />
              {label}
            </label>
          ))}
        </div>
        <div className="space-y-2">
          <b>Kolom</b>
          {exportColumns(central).map(({ key, label }) => (
            <label className="kf-check" key={key}>
              <input type="checkbox" checked={columns.includes(key)} onChange={() => toggle(setColumns, key)} />
              {label}
            </label>
          ))}
        </div>
        <ActionResult action={a} />
      </div>
    </Modal>
  )
}
