import { useState } from 'react'
import { HURIA } from '../../api/finalApi.js'
import { useFinal } from '../../context/FinalSession.jsx'
import {
  Heading,
  Panel,
  Button,
  Field,
  DataTable,
  Load,
  useQuery,
  useAction,
  ActionResult,
  Notice,
} from '../../components/final/Shared.jsx'
import { activeAt, INCOME, EXPENSE, lastEndedSunday } from '../../lib/finalFinance.js'
export function KelolaKategoriPage() {
  const q = useQuery(HURIA + '/finance')
  return (
    <>
      <Heading
        title="Kelola Kategori"
        detail="Kategori induk dan subkategori, terpisah untuk pemasukan dan pengeluaran."
      />
      <Load query={q}>{(s) => <CategoryEditor key={s.finance.version} state={s} reload={q.reload} />}</Load>
    </>
  )
}
export function CategoryEditor({ state, reload, facility = false }) {
  const { api } = useFinal(),
    a = useAction(),
    f = state.finance
  const [kind, setKind] = useState(INCOME),
    [name, setName] = useState(''),
    [parent, setParent] = useState(''),
    [search, setSearch] = useState(''),
    [edit, setEdit] = useState(null),
    [rename, setRename] = useState('')
  const ended = lastEndedSunday(state.today)
  const [effective, setEffective] = useState(
    state.facilityActive && f.facilityPeriods.at(-1)?.from <= ended && !f.closed.includes(ended.slice(0, 7))
      ? ended
      : state.currentWeek,
  )
  const categories = f.categories.filter((c) => !!c.facility === facility && (facility || c.kind === kind))
  const parents = categories.filter((c) => !c.parentId && activeAt(c, state.currentWeek))
  const visible = categories.filter((c) =>
    `${c.name} ${c.id} ${c.group}`.toLowerCase().includes(search.toLowerCase()),
  )
  async function send(action, body) {
    await a.run(async () => {
      await api(HURIA + '/commands/' + action, { body: { version: f.version, ...body } })
      reload()
    }, 'Perubahan tersimpan')
  }
  return (
    <>
      <Panel title={facility ? 'Kategori penerimaan fasilitas' : 'Tambah kategori'}>
        <Notice>
          {facility
            ? 'Penerimaan fasilitas 100% Huria dan tidak masuk pelaporan Pusat.'
            : 'Kelompok standar ditentukan backend berdasarkan nama/jenis. Nama historis laporan tidak berubah.'}
        </Notice>
        <form
          className="kf-grid"
          onSubmit={(e) => {
            e.preventDefault()
            send(
              facility ? 'facility-category' : 'category',
              facility
                ? { name: name.trim(), week: effective }
                : { kind, name: name.trim(), ...(parent ? { parentId: parent } : {}) },
            )
          }}
        >
          {!facility && (
            <Field label="Jenis">
              <select
                value={kind}
                onChange={(e) => {
                  setKind(e.target.value)
                  setParent('')
                  setEdit(null)
                }}
              >
                <option value={INCOME}>Pemasukan</option>
                <option value={EXPENSE}>Pengeluaran</option>
              </select>
            </Field>
          )}
          {!facility && (
            <Field label="Induk (opsional)">
              <select value={parent} onChange={(e) => setParent(e.target.value)}>
                <option value="">Kategori utama</option>
                {parents.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
            </Field>
          )}
          <Field label="Nama kategori">
            <input
              id="new-category-name"
              required
              maxLength={100}
              value={name}
              onChange={(e) => setName(e.target.value)}
            />
          </Field>
          {facility && state.facilityActive && (
            <Field label="Berlaku mulai Minggu">
              <input
                type="date"
                min={f.facilityPeriods.at(-1).from}
                max={state.currentWeek}
                step="7"
                required
                value={effective}
                onChange={(e) => setEffective(e.target.value)}
              />
            </Field>
          )}
          <Button type="submit" disabled={a.busy || (facility && !state.facilityActive)}>
            Tambah
          </Button>
        </form>
        <ActionResult action={a} />
      </Panel>
      <Panel
        title="Master kategori"
        detail={`Efektif minggu ${state.currentWeek}. Penonaktifan mengikuti aturan backend, histori tetap ada.`}
      >
        <Field label="Cari kategori">
          <input value={search} onChange={(e) => setSearch(e.target.value)} />
        </Field>
        <div className="space-y-2">
          {categories
            .filter((c) => !c.parentId && visible.some((v) => v.id === c.id || v.parentId === c.id))
            .map((c) => (
              <details key={c.id} open className="rounded-xl border border-line bg-surface p-3">
                <summary className="flex flex-wrap justify-between items-center gap-2 cursor-pointer">
                  <b>{c.name}</b>
                  <span className="text-xs text-muted">
                    {c.group} · {activeAt(c, state.currentWeek) ? 'Aktif' : 'Nonaktif'}
                  </span>
                </summary>
                <div className="mt-3 space-y-2">
                  <div className="kf-actions">
                    {c.id !== 'FACILITY' && (
                      <>
                        <Button
                          secondary
                          disabled={a.busy || (facility && !state.facilityActive)}
                          onClick={() => {
                            setEdit(c.id)
                            setRename(c.name)
                          }}
                        >
                          Ubah nama
                        </Button>
                        <Button
                          secondary
                          disabled={a.busy || (facility && !state.facilityActive)}
                          onClick={() => send(c.until ? 'reactivate' : 'disable', { id: c.id })}
                        >
                          {c.until ? 'Aktifkan kembali' : 'Nonaktifkan'}
                        </Button>
                      </>
                    )}
                    {!facility && activeAt(c, state.currentWeek) && (
                      <Button
                        secondary
                        onClick={() => {
                          setParent(c.id)
                          setName('')
                          document.getElementById('new-category-name')?.focus()
                        }}
                      >
                        + Tambah subkategori
                      </Button>
                    )}
                  </div>
                  {categories
                    .filter((x) => x.parentId === c.id)
                    .map((x) => (
                      <div
                        key={x.id}
                        className="ml-4 rounded-lg border-l-2 border-primary-100 bg-canvas p-3 flex flex-wrap justify-between gap-2"
                      >
                        <div>
                          <b>{x.name}</b>
                          <p className="text-xs text-muted">
                            {x.group} · {activeAt(x, state.currentWeek) ? 'Aktif' : 'Nonaktif'}
                          </p>
                        </div>
                        <div className="kf-actions">
                          <Button
                            secondary
                            disabled={a.busy || (facility && !state.facilityActive)}
                            onClick={() => {
                              setEdit(x.id)
                              setRename(x.name)
                            }}
                          >
                            Ubah nama
                          </Button>
                          <Button
                            secondary
                            disabled={a.busy || (facility && !state.facilityActive)}
                            onClick={() => send(x.until ? 'reactivate' : 'disable', { id: x.id })}
                          >
                            {x.until ? 'Aktifkan kembali' : 'Nonaktifkan'}
                          </Button>
                        </div>
                      </div>
                    ))}
                </div>
              </details>
            ))}
        </div>
        {edit && (
          <form
            className="kf-grid"
            onSubmit={(e) => {
              e.preventDefault()
              send('rename', { id: edit, name: rename.trim() })
            }}
          >
            <Field label="Nama baru">
              <input required value={rename} onChange={(e) => setRename(e.target.value)} maxLength={120} />
            </Field>
            {facility && state.facilityActive && (
              <Field label="Berlaku mulai Minggu">
                <input
                  type="date"
                  min={f.facilityPeriods.at(-1).from}
                  max={state.currentWeek}
                  step="7"
                  required
                  value={effective}
                  onChange={(e) => setEffective(e.target.value)}
                />
              </Field>
            )}
            <Button type="submit" disabled={a.busy}>
              Simpan nama
            </Button>
            <Button secondary onClick={() => setEdit(null)}>
              Batal
            </Button>
          </form>
        )}
        <Button secondary disabled={a.busy} onClick={reload}>
          Muat ulang
        </Button>
        <ActionResult action={a} />
      </Panel>
    </>
  )
}
