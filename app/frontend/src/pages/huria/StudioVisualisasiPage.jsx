import { DataTable } from '../../components/final/Shared.jsx'
import { useState } from 'react'
import { ChartNoAxesCombined, FileSpreadsheet, SlidersHorizontal } from 'lucide-react'
import {
  Button,
  Card,
  Select,
  Badge,
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from '../../components/ui'
import {
  SvgLineChart,
  ComparisonGroupedBarChart,
  SvgHorizontalBarChart,
  SvgDonutChart,
  SvgStackedBarChart,
  SvgHistogramChart,
  SvgBoxPlotChart,
  SvgAreaChart,
  SvgTreemapChart,
  SvgHeatmapChart,
} from '../../components/charts/InteractiveCharts'
import { getAvailableChartTypeIds } from '../../lib/chartRecommendations'
import { KindTabs, Loading, Problem, Empty } from '../../components/final/Presentation'
import {
  WithFinance,
  useLocalDataset,
  CategoryFilter,
  SeriesControls,
  ExportSelection,
} from '../../components/final/StudioData.jsx'
import { Flow, Trend } from '../../components/final/Visuals.jsx'
import { chartMatrix, money, sumKnown, dateLabel } from '../../lib/keuangan'
import { useFinal } from '../../context/FinalSession.jsx'
const types = [
  ['line', 'Line Chart'],
  ['bar', 'Bar Chart'],
  ['horizontal-bar', 'Horizontal Bar Chart'],
  ['pie', 'Donut Chart'],
  ['stacked-bar', 'Stacked Bar Chart'],
  ['histogram', 'Histogram'],
  ['box-plot', 'Box Plot'],
  ['area', 'Area Chart'],
  ['treemap', 'Treemap'],
  ['heatmap', 'Heatmap'],
  ['sankey', 'Sankey Diagram'],
  ['multiples', 'Small Multiples'],
]
const descriptions = {
  line: 'Tren waktu; garis terputus ketika observasi belum tersedia.',
  bar: 'Perbandingan kategori pada setiap periode.',
  'horizontal-bar': 'Perbandingan total kategori terpilih.',
  pie: 'Komposisi total kategori dari nominal yang tercatat.',
  'stacked-bar': 'Komposisi kategori dalam periode lengkap.',
  histogram: 'Distribusi frekuensi observasi mingguan, bukan total tahunan.',
  'box-plot': 'Median, kuartil, dan kandidat outlier dari observasi mingguan.',
  area: 'Tren komposisi bertumpuk pada periode lengkap.',
  treemap: 'Kontribusi total kategori berdasarkan luas.',
  heatmap: 'Intensitas nominal per kategori dan periode; sel kosong berarti tidak tersedia.',
}
export function StudioVisualisasiPage() {
  return <WithFinance>{(state) => <Studio state={state} />}</WithFinance>
}
function Studio({ state }) {
  const { user } = useFinal(),
    q = useLocalDataset(state, 'week', true)
  const [type, setType] = useState('line'),
    [exportOpen, setExportOpen] = useState(false),
    [detail, setDetail] = useState('')
  const { series, loading, error, retry, view } = q
  const distribution = ['histogram', 'box-plot'].includes(type)
  const observations = view?.observations || []
  const detailed = observations.filter((o) => !detail || o.period === detail)
  const allRows = state.finance.reports
    .filter((r) => r.kind === 'PEMASUKAN')
    .flatMap((r) => r.rows.map((x) => ({ ...x, week: r.week })))
  const { data, definitions } = chartMatrix(series)
  const stats = series.map((s, i) => ({
    id: s.id,
    label: s.name,
    color: definitions[i].color,
    value: sumKnown(s.points.map((p) => p.value)),
    reported: s.points.reduce((a, p) => a + p.reported, 0),
    expected: s.points.reduce((a, p) => a + p.expected, 0),
  }))
  const known = stats.filter((x) => x.value != null)
  const available = getAvailableChartTypeIds({ chartData: data, series: definitions, isTimeSeries: true })
  const missing = data.some((r) => definitions.some((s) => r[s.key] == null))
  const partial = stats.some((s) => s.reported < s.expected)
  const chartData = data.map((r) => ({ ...r, label: r.label.length === 10 ? dateLabel(r.label) : r.label }))
  const complete = chartData.filter((r) => definitions.every((s) => r[s.key] != null))
  // Avoid implying missing periods are zero or connecting through them in stacked area.
  const tooMany =
    definitions.length > 20 &&
    ![
      'line',
      'bar',
      'horizontal-bar',
      'histogram',
      'box-plot',
      'heatmap',
      'treemap',
      'multiples',
      'pie',
      'sankey',
    ].includes(type)
  const canDraw =
    !tooMany &&
    known.length > 0 &&
    (type !== 'area' || (!missing && chartData.length > 1)) &&
    (type !== 'stacked-bar' || complete.length > 0)
  const total = sumKnown(known.map((x) => x.value))
  function renderChart() {
    const props = { data: chartData, series: definitions, height: 300 }
    switch (type) {
      case 'line':
        return chartData.length === 1 || missing ? (
          <Trend
            points={data.map((r, i) => ({
              period: series[0].points[i].period,
              values: definitions.map((d) => r[d.key] ?? null),
            }))}
            names={series.map((s) => s.name)}
            onPeriod={setDetail}
          />
        ) : (
          <SvgLineChart {...props} />
        )
      case 'bar':
        return <ComparisonGroupedBarChart {...props} />
      case 'horizontal-bar':
        return <SvgHorizontalBarChart data={known} />
      case 'pie':
        return <SvgDonutChart data={known.filter((r) => r.value > 0)} />
      case 'stacked-bar':
        return <SvgStackedBarChart {...props} data={complete} />
      case 'histogram':
        return <SvgHistogramChart data={observations.map((o) => ({ label: o.week, value: o.value }))} />
      case 'box-plot':
        return (
          <SvgBoxPlotChart
            series={definitions}
            data={observations.map((o) => {
              const i = series.findIndex((s) => s.id === o.key)
              return { label: o.week, ['s' + i]: o.value, __observations: { ['s' + i]: 1 } }
            })}
          />
        )
      case 'sankey':
        return (
          <Flow
            view={view}
            central={false}
            onSelect={(id) => q.setSelection([id])}
            allocationRows={
              q.kind === 'PEMASUKAN' && q.basis === 'gross' && view.version === state.finance.version
                ? allRows
                : null
            }
          />
        )
      case 'multiples': {
        const scaleMax = Math.max(1, ...series.flatMap((s) => s.points.map((p) => p.value ?? 0)))
        return (
          <div className="grid sm:grid-cols-2 gap-4">
            {series.map((s) => (
              <div key={s.id}>
                <button className="kf-link" onClick={() => q.setSelection([s.id])}>
                  {s.name}
                </button>
                <Trend
                  compact
                  scaleMax={scaleMax}
                  names={[s.name]}
                  points={s.points.map((p) => ({ period: p.period, values: [p.value] }))}
                  onPeriod={setDetail}
                />
              </div>
            ))}
          </div>
        )
      }

      case 'area':
        return <SvgAreaChart {...props} />
      case 'treemap':
        return <SvgTreemapChart data={known.filter((r) => r.value > 0)} height={300} />
      case 'heatmap':
        return <SvgHeatmapChart {...props} />
      default:
        return null
    }
  }
  return (
    <>
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <p className="text-[11px] font-bold tracking-wider uppercase text-muted">
            HKBP · Studio Analisis & Visualisasi
          </p>
          <h1 className="text-2xl sm:text-3xl font-extrabold tracking-tight">Visualisasi Data {user.namaHuria}</h1>
          <p className="text-sm text-muted mt-1">
            Eksplorasi pola, komposisi dan distribusi keuangan berdasarkan kategori.
          </p>
        </div>
        <Button disabled={!view} onClick={() => setExportOpen(true)}>
          <FileSpreadsheet className="w-4 h-4" />
          Ekspor Hasil
        </Button>
      </div>

      <div className="grid grid-cols-1 xl:grid-cols-[300px_minmax(0,1fr)] gap-5 items-start">
        <Card className="rounded-2xl space-y-4">
          <div className="flex items-center gap-3">
            <div className="p-2 rounded-lg bg-primary-50 text-primary">
              <ChartNoAxesCombined className="w-5 h-5" />
            </div>
            <div>
              <h2 className="font-bold">Sumber Data & Kategori</h2>
              <p className="text-xs text-muted">Kelompok standar dan kategori lokal</p>
            </div>
          </div>
          <KindTabs value={q.kind} onChange={q.changeKind} />
          <CategoryFilter q={q} />
        </Card>

        <div className="min-w-0 flex flex-col gap-5">
          <Card className="rounded-2xl space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h2 className="flex items-center gap-2 font-bold">
                <SlidersHorizontal className="w-4 h-4 text-primary" />
                Parameter Visualisasi
              </h2>
              <Badge>{user.namaHuria}</Badge>
            </div>
            <SeriesControls
              q={{
                ...q,
                update: (p) => {
                  setDetail('')
                  q.update(p)
                },
              }}
              extra={
                <label className="text-xs font-semibold text-muted">
                  Tipe grafik
                  <Select className="mt-1" value={type} onChange={(e) => setType(e.target.value)}>
                    {types.map(([id, label]) => (
                      <option key={id} value={id}>
                        {label}
                      </option>
                    ))}
                  </Select>
                </label>
              }
            />
            <div className="p-3 bg-primary-50 border border-primary-100 rounded-xl text-sm text-primary">
              {descriptions[type] ||
                (type === 'sankey'
                  ? 'Alokasi dari rincian pemasukan tersimpan.'
                  : 'Perbandingan kategori pada periode dan skala nominal yang sama.')}
              {distribution && ' Distribusi dihitung dari nominal kategori-minggu tersimpan.'}
            </div>
          </Card>

          <Card className="rounded-2xl space-y-4">
            <div className="flex flex-wrap justify-between gap-3 items-center">
              <div>
                <p className="text-xs text-muted">Total nominal terpilih</p>
                <h2 className="text-2xl font-extrabold text-primary">{loading ? 'Memuat...' : money(total)}</h2>
              </div>
              <Badge>
                {data.length} periode · {{ week: 'Mingguan', month: 'Bulanan', year: 'Tahunan' }[q.request.mode]}
              </Badge>
              <Badge>{types.find((t) => t[0] === type)?.[1]}</Badge>
            </div>
            <Problem error={error} retry={retry} />
            {loading ? (
              <Loading />
            ) : (
              !error &&
              (canDraw ? (
                <div className="overflow-x-auto">
                  <div
                    style={{
                      minWidth: chartData.length > 35 ? `${Math.min(3000, chartData.length * 24)}px` : undefined,
                    }}
                  >
                    {renderChart()}
                  </div>
                </div>
              ) : (
                <Empty title="Grafik belum dapat ditampilkan">
                  {tooMany
                    ? 'Pilih maksimal 20 kategori untuk grafik agar tetap terbaca.'
                    : !known.length
                      ? 'Belum ada nilai tercatat untuk pilihan ini.'
                      : type === 'area'
                        ? 'Area Chart membutuhkan seri waktu lengkap tanpa nilai kosong. Gunakan Line Chart untuk data berlubang.'
                        : 'Pilih lebih banyak periode atau ubah jenis grafik.'}
                </Empty>
              ))
            )}
            {partial && (
              <div className="text-xs text-warning">
                Sebagian observasi belum tersedia. Total hanya berdasarkan laporan tercatat; tidak mengisi data
                hilang dengan nol.{type === 'stacked-bar' && ' Periode tidak lengkap tidak ditampilkan.'}
              </div>
            )}
            <p className="text-xs text-muted">
              {(type === 'line' && canDraw) || available.includes(type)
                ? 'Grafik sesuai karakteristik data terpilih.'
                : 'Periksa jumlah observasi dan jenis grafik.'}{' '}
              Rentang tahun parsial tidak sama dengan satu tahun penuh.
            </p>
          </Card>
        </div>
      </div>

      <Card className="rounded-2xl">
        <h2 className="font-bold text-lg mb-3">Ringkasan analisis kategori</h2>
        <Table>
          <TableHeader>
            <TableRow>
              {[
                'Kategori',
                'Total tercatat',
                'Observasi tersedia',
                'Rata-rata per periode tersedia',
                'Kontribusi tercatat',
              ].map((h) => (
                <TableHead key={h}>{h}</TableHead>
              ))}
            </TableRow>
          </TableHeader>
          <TableBody>
            {stats.map((r, i) => {
              const count = series[i].points.filter((p) => p.value != null).length
              return (
                <TableRow key={r.id}>
                  <TableCell className="font-semibold">
                    <button
                      className="kf-link"
                      onClick={() => {
                        const children = q.categories.filter((c) => c.parentId === r.id)
                        q.setSelection(children.length ? children.map((c) => c.id) : [r.id])
                        setDetail('')
                      }}
                    >
                      {r.label}
                    </button>
                  </TableCell>
                  <TableCell className="text-right">{money(r.value)}</TableCell>
                  <TableCell>
                    {r.reported} / {r.expected}
                  </TableCell>
                  <TableCell className="text-right">{money(count ? Math.round(r.value / count) : null)}</TableCell>
                  <TableCell>
                    {total > 0 && r.value != null ? ((r.value / total) * 100).toFixed(1) + '%' : '—'}
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      </Card>

      <Card className="rounded-2xl">
        <h2 className="font-bold">Rincian kategori per minggu</h2>
        <label className="kf-field">
          Periode rincian
          <Select value={detail} onChange={(e) => setDetail(e.target.value)}>
            <option value="">Semua periode</option>
            {(view?.periods || []).map((p) => (
              <option key={p.period}>{p.period}</option>
            ))}
          </Select>
        </label>
        <DataTable
          searchable
          headers={['Minggu', 'Kategori', 'Nominal']}
          rows={detailed.map((o) => [o.week, o.name, money(o.value)])}
        />
      </Card>
      {exportOpen && view && (
        <ExportSelection view={view} request={q.request} onClose={() => setExportOpen(false)} />
      )}
    </>
  )
}
