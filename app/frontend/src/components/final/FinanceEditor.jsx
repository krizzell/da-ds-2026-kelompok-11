import { useState } from 'react'
import { HURIA } from '../../api/finalApi.js'
import { useFinal } from '../../context/FinalSession.jsx'
import {
  Button,
  Panel,
  Field,
  Notice,
  DataTable,
  Balance,
  ActionResult,
  useAction,
  RowDetails,
} from './Shared.jsx'
import { eligibleRows, inputRows, requestID, sundays, activeAt } from '../../lib/finalFinance.js'
export function FinanceEditor({ state, period, kind, plan = false, locked = false, reload }) {
  const { api } = useFinal(),
    a = useAction(),
    f = state.finance
  const old = (plan ? f.plans : f.reports).find((r) => (plan ? r.month : r.week) === period && r.kind === kind)
  const [rows, setRows] = useState(() =>
    eligibleRows(f, kind, plan ? sundays(period) : [period], state.currentWeek, old?.rows),
  )
  const [newCats, setNewCats] = useState([]),
    [name, setName] = useState(''),
    [parent, setParent] = useState(''),
    [reason, setReason] = useState(''),
    [preview, setPreview] = useState(null)
  const key = plan ? 'month' : 'week',
    action = plan ? 'plan' : 'report'
  const closed = f.closed.includes(period.slice(0, 7))
  const blocked = locked || closed || (!plan && period >= state.today) || a.busy
  function edit(id, change) {
    setPreview(null)
    setRows((r) => r.map((x) => (x.id === id ? { ...x, ...change } : x)))
  }
  function addCategory() {
    if (!name.trim() || newCats.length >= 20) return
    const id = 'T-' + requestID()
    setNewCats((a) => [...a, { id, name: name.trim(), ...(parent ? { parentId: parent } : {}) }])
    setRows((a) => [
      ...a,
      {
        id,
        name: name.trim(),
        parentId: parent,
        parentName: f.categories.find((c) => c.id === parent)?.name,
        checked: true,
        amount: '0',
        inline: true,
      },
    ])
    setName('')
    setPreview(null)
  }
  function removeInline(id) {
    setNewCats((a) => a.filter((c) => c.id !== id))
    setRows((a) => a.filter((r) => r.id !== id))
    setPreview(null)
  }
  async function simulate() {
    setPreview(null)
    await a.run(async () => {
      const body = {
        version: f.version,
        [key]: period,
        kind,
        mode: old ? 'update' : 'create',
        rows: inputRows(rows),
        ...(newCats.length ? { newCategories: newCats } : {}),
      }
      const v = await api(HURIA + '/commands/preview-' + action, { body })
      if (!v.preview || v.finance.version !== f.version) throw new Error('Preview belum terkonfirmasi')
      setPreview({ body, result: v })
    }, 'Preview berhasil, belum disimpan')
  }
  async function save() {
    if (!preview) return
    const body = preview.body
    setPreview(null)
    await a.run(async () => {
      const v = await api(HURIA + '/commands/' + action, { body })
      reload(v)
    }, 'Tersimpan')
  }
  async function cancel() {
    setPreview(null)
    await a.run(async () => {
      const v = await api(HURIA + '/commands/cancel-' + action, {
        body: { version: f.version, [key]: period, kind, reason: reason.trim() },
      })
      reload(v)
    }, 'Dibatalkan')
  }
  const current = preview?.result?.finance?.[plan ? 'plans' : 'reports']?.find(
    (r) => r[key] === period && r.kind === kind,
  )
  const budgetWarnings = []
  if (!plan && kind === 'PENGELUARAN' && preview) {
    const month = period.slice(0, 7),
      finance = preview.result.finance
    const budget = finance.plans.find((p) => p.month === month && p.kind === kind)
    if (budget) {
      const totals = new Map()
      for (const r of finance.reports.filter((r) => r.kind === kind && r.week.startsWith(month)))
        for (const line of r.rows) totals.set(line.categoryId, (totals.get(line.categoryId) || 0) + line.amount)
      for (const row of current?.rows || []) {
        const allowed = budget.rows.find((x) => x.categoryId === row.categoryId)?.amount || 0
        if (row.amount > 0 && (totals.get(row.categoryId) || 0) > allowed) budgetWarnings.push(row.name)
      }
    }
  }
  return (
    <Panel
      title={`${old ? 'Koreksi' : 'Pencatatan'} ${plan ? 'anggaran' : kind.toLowerCase()}`}
      detail={`${period} - Versi ${f.version}. Checklist hanya kategori leaf, kategori tidak dicentang dianggap nol.`}
    >
      <Notice>
        {closed
          ? 'Bulan sudah ditutup. Buka kembali bulan lokal bila diizinkan.'
          : locked
            ? 'Status penerimaan belum terverifikasi atau pemasukan terkunci Pusat.'
            : !plan && period >= state.today
              ? 'Minggu belum berakhir.'
              : ''}
      </Notice>
      {kind === 'PEMASUKAN' && !plan && (
        <Notice>
          {rows.some((r) => r.facility)
            ? 'Fasilitas Gereja masuk 100% ke kas Huria. Centang subkategori dan isi nominal.'
            : 'Fasilitas belum tersedia untuk ' +
              period +
              '. Buka Fasilitas Gereja dan periksa tanggal mulai modul serta subkategori. Pilih minggu laporan atau tanggal yang lebih awal.'}
        </Notice>
      )}
      <div className="space-y-3">
        {[
          ...new Set(
            [...rows].sort((a, b) => Number(!!b.facility) - Number(!!a.facility)).map((r) => r.parentId || r.id),
          ),
        ].map((group) => (
          <details key={group} open className="rounded-xl border border-line p-3">
            <summary className="font-semibold text-sm">
              {rows.find((r) => (r.parentId || r.id) === group)?.parentName ||
                rows.find((r) => r.id === group)?.name}
            </summary>
            {rows.some((r) => r.parentId === group) && (
              <div className="kf-actions">
                <label>
                  <input
                    type="checkbox"
                    disabled={blocked}
                    checked={rows.filter((r) => r.parentId === group).every((r) => r.checked)}
                    onChange={(e) => {
                      const checked = e.target.checked
                      setPreview(null)
                      setRows((list) =>
                        list.map((r) =>
                          r.parentId === group ? { ...r, checked, amount: checked ? r.amount : '0' } : r,
                        ),
                      )
                    }}
                  />{' '}
                  Pilih semua anak
                </label>
                <span>
                  Subtotal{' '}
                  {new Intl.NumberFormat('id-ID', {
                    style: 'currency',
                    currency: 'IDR',
                    maximumFractionDigits: 0,
                  }).format(
                    rows
                      .filter((r) => r.parentId === group && r.checked)
                      .reduce((total, r) => total + (Number(r.amount) || 0), 0),
                  )}
                </span>
              </div>
            )}
            <div className="mt-3 space-y-2">
              {rows
                .filter((r) => (r.parentId || r.id) === group)
                .map((r) => (
                  <div
                    key={r.id}
                    className="grid sm:grid-cols-[minmax(0,1fr)_180px_auto] gap-2 items-center rounded-lg bg-canvas p-2"
                  >
                    <label className="kf-check">
                      <input
                        aria-label={'Pilih ' + r.name}
                        type="checkbox"
                        disabled={blocked}
                        checked={r.checked}
                        onChange={(e) =>
                          edit(r.id, { checked: e.target.checked, ...(!e.target.checked ? { amount: '0' } : {}) })
                        }
                      />
                      <span>
                        {r.name}
                        {r.facility ? ' · Fasilitas' : ''}
                      </span>
                    </label>
                    <input
                      aria-label={'Nominal ' + r.name}
                      inputMode="numeric"
                      value={r.amount}
                      disabled={blocked || !r.checked}
                      onChange={(e) => edit(r.id, { amount: e.target.value })}
                    />
                    {r.inline ? (
                      <Button secondary disabled={blocked} onClick={() => removeInline(r.id)}>
                        Hapus
                      </Button>
                    ) : (
                      <span />
                    )}
                  </div>
                ))}
            </div>
          </details>
        ))}
      </div>
      {!plan && !blocked && (
        <details>
          <summary>Tambah kategori langsung dalam laporan</summary>
          <div className="kf-grid">
            <Field label="Induk (opsional)">
              <select value={parent} onChange={(e) => setParent(e.target.value)}>
                <option value="">Kategori baru langsung</option>
                {f.categories
                  .filter(
                    (c) =>
                      c.kind === kind &&
                      !c.facility &&
                      !c.parentId &&
                      activeAt(c, period) &&
                      f.categories.some(
                        (x) =>
                          x.parentId === c.id &&
                          [x.from, ...(x.pastPeriods || []).map((p) => p.from)].some((from) => from <= period),
                      ),
                  )
                  .map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
              </select>
            </Field>
            <Field label="Nama">
              <input maxLength={120} value={name} onChange={(e) => setName(e.target.value)} />
            </Field>
            <Button secondary disabled={!name.trim() || newCats.length >= 20} onClick={addCategory}>
              Tambahkan ke form
            </Button>
          </div>
          <small>Backend menyimpan kategori dan laporan secara atomik setelah validasi.</small>
        </details>
      )}
      <div className="kf-actions">
        <Button disabled={blocked} onClick={simulate}>
          Preview dan validasi
        </Button>
        <Button disabled={blocked || !preview} onClick={save}>
          Simpan {plan ? 'anggaran' : 'laporan'}
        </Button>
        <Button secondary disabled={a.busy} onClick={() => reload()}>
          Muat ulang state
        </Button>
      </div>
      <ActionResult action={a} />
      {preview && (
        <Panel title="Hasil preview dari server">
          <Notice>
            Belum ada penulisan data. Ubah input untuk membatalkan preview; simpan hanya jika sudah benar.
          </Notice>
          {budgetWarnings.length > 0 && (
            <Notice>Realisasi bulan ini melebihi anggaran untuk {budgetWarnings.join(', ')}.</Notice>
          )}
          <RowDetails rows={current?.rows} kind={kind} />
          <Balance balance={preview.result.balance} />
        </Panel>
      )}
      {old && !blocked && (
        <details>
          <summary>Batalkan {plan ? 'anggaran' : 'laporan'}</summary>
          <Field label="Alasan pembatalan">
            <textarea maxLength={500} value={reason} onChange={(e) => setReason(e.target.value)} />
          </Field>
          <Button disabled={!reason.trim() || a.busy} onClick={cancel}>
            Konfirmasi pembatalan
          </Button>
        </details>
      )}
    </Panel>
  )
}
