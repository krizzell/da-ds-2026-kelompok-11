import { useState } from 'react'
import { PUSAT, qs } from '../../api/finalApi.js'
import { Panel, Field, Button, Metrics, Load, useQuery } from './Shared.jsx'
export function Forecast({ owners }) {
  const [selected, setSelected] = useState(''),
    [run, setRun] = useState('')
  const owner = owners.some((o) => o.huriaId === selected) ? selected : owners[0]?.huriaId || ''
  const q = useQuery(qs(PUSAT + '/forecast', { huriaId: owner }), undefined, !!owner && run === owner)
  return (
    <Panel
      title="Prediksi bagian Pusat bulan berikutnya"
      detail="Eksperimen pada dua Huria. Model memprediksi nominal yang dilaporkan dari tiga bulan lengkap terakhir."
    >
      <div className="kf-actions">
        <Field label="Huria">
          <select
            value={owner}
            onChange={(e) => {
              setSelected(e.target.value)
              setRun('')
            }}
          >
            {owners.map((o) => (
              <option key={o.huriaId} value={o.huriaId}>
                {o.huriaName}
              </option>
            ))}
          </select>
        </Field>
        <Button
          disabled={!owner}
          onClick={() => {
            setRun(owner)
            q.reload()
          }}
        >
          Hitung prediksi
        </Button>
      </div>
      {!!run && run === owner && (
        <Load query={q}>
          {(d) => (
            <Metrics
              items={[
                { label: 'Estimasi ' + d.month, value: d.amount, detail: d.model + ' · data hingga ' + d.through },
              ]}
            />
          )}
        </Load>
      )}
    </Panel>
  )
}
