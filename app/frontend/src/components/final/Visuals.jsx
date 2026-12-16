import { useState, useMemo, useId } from 'react'
import { Button, Panel, Field, DataTable, Empty, Notice } from './Shared.jsx'
import { money, knownSum, list, percent } from '../../lib/finalFinance.js'
import {
  SvgDonutChart,
  SvgTreemapChart,
  SvgHistogramChart,
  SvgBoxPlotChart,
  SvgLineChart,
  ComparisonGroupedBarChart,
  SvgStackedBarChart,
  SvgAreaChart,
  SvgHorizontalBarChart,
  SvgHeatmapChart,
} from '../charts/InteractiveCharts.jsx'
import { SankeyChart } from '../charts/AdvancedCharts.jsx'
const palette = Array.from({ length: 6 }, (_, i) => `var(--color-chart-${i + 1})`)
const color = (i) => palette[i % palette.length]
export function Trend({
  points,
  names,
  onPeriod,
  area = false,
  bar = false,
  stack = false,
  compact = false,
  scaleMax = 0,
  fit = false,
  combinedStatus = false,
  perOwnerStatus = false,
}) {
  const [hover, setHover] = useState(null)
  const [pinned, setPinned] = useState(null)
  const gradientId = useId()
  if (!points.length || !points.some((p) => p.values.some((v) => v != null)))
    return <Empty>Belum ada nominal tercatat untuk grafik.</Empty>
  const w = fit ? 680 : Math.max(compact ? 260 : 680, points.length * (compact ? 16 : 29)),
    h = compact ? 164 : 248,
    left = 62,
    right = 18,
    top = 20,
    bottom = 48,
    ph = h - top - bottom,
    pw = w - left - right
  // A combined status trend represents the total reported amount, not just receipts.
  const ownerColor = i => perOwnerStatus ? `hsl(${(i * 137.508 + 220) % 360} 65% 40%)` : color(i)
  const totals = points.map((p) => knownSum(p.values))
  const statusColor = (p) => p.values[1] != null && p.values[1] !== 0
    ? (p.values[0] != null && p.values[0] !== 0 ? '#a16207' : color(1))
    : p.values[0] != null ? color(0) : color(1)
  const max = Math.max(
      1,
      scaleMax,
      ...points.map((p) => ((stack || combinedStatus) ? knownSum(p.values) || 0 : Math.max(0, ...p.values.filter((v) => v != null)))),
    ),
    step = pw / Math.max(1, points.length),
    x = (i) => left + (i + 0.5) * step,
    y = (v) => top + ph - (ph * v) / max
  const active = hover && points[hover.index]?.period === hover.period ? points[hover.index] : null
  const entries = active ? names.map((name,j) => ({name,j,value:active.values[j],status:active.statuses?.[j]})).filter(e=>e.value!=null) : []
  const selected = pinned && points.find(p=>p.period===pinned)
  const locate = (e,i,p) => {
    const svg=e.currentTarget.ownerSVGElement, box=svg.getBoundingClientRect(), parent=svg.parentElement.getBoundingClientRect()
    setHover({index:i,period:p.period,left:box.left-parent.left+box.width*x(i)/w,top:box.top-parent.top+box.height*top/h})
  }
  return (
    <div className="kf-chart" style={{ position: 'relative', minWidth: 0 }}>
      <div className="kf-actions">
        {(combinedStatus ? [...names, "Sebagian pending"] : names).map((n, i) => (
          <span key={i} style={{ fontSize: 12 }}>
            <span style={{ display: 'inline-block', width: 9, height: 9, marginRight: 5, background: combinedStatus && i === 2 ? "#a16207" : ownerColor(i) }} />
            {n}
          </span>
        ))}
      </div>
      <svg
        onPointerLeave={() => setHover(null)}
        role="img"
        aria-label="Grafik nominal tercatat"
        viewBox={`0 0 ${w} ${h}`}
        style={{ minWidth: fit ? 0 : Math.min(w, 3600), maxWidth: fit ? '100%' : undefined }}
      >
        <defs>{names.map((_, j) => <linearGradient key={j} id={`${gradientId}-${j}`} x1="0" y1="0" x2="0%" y2="100%"><stop offset="0%" stopColor={color(j)} stopOpacity=".23"/><stop offset="100%" stopColor={color(j)} stopOpacity=".02"/></linearGradient>)}</defs>
        {[0, 0.25, 0.5, 0.75, 1].map((t) => (
          <g key={t}>
            <line x1={left} x2={w - right} y1={y(t * max)} y2={y(t * max)} stroke="#dce3ed" strokeDasharray="4 4" />
            <text x={left - 6} y={y(t * max) + 3} textAnchor="end" fill="#65768b" fontSize="9">
              {Math.round(t * max).toLocaleString('id-ID', { notation: 'compact' })}
            </text>
          </g>
        ))}
        {bar || stack
          ? points.map((p, i) => {
              let base = 0
              return (
                <g key={p.period}>
                  {p.values.map((v, j) => {
                    if (v == null) return null
                    const height = (v / max) * ph,
                      bw = Math.max(1, Math.min(45, (step * 0.8) / (stack ? 1 : names.length))),
                      xx = stack ? x(i) - bw / 2 : x(i) - (names.length * bw) / 2 + j * bw,
                      yy = stack ? y(base + v) : y(v)
                    if (stack) base += v
                    return (
                      <rect
                        key={j}
                        x={xx}
                        y={yy}
                        width={bw}
                        height={Math.max(v === 0 ? 1 : height, 1)}
                        fill={color(j)} stroke={color(j)} rx="2" opacity={active && hover.index !== i ? .55 : 1}
                      >
                        <title>{`${p.period} · ${names[j]}: ${money(v)}`}</title>
                      </rect>
                    )
                  })}
                </g>
              )
            })
          : combinedStatus ? (
            <g>
              {points.map((p, i) => {
                const v = totals[i]
                if (v == null || i === 0 || totals[i - 1] == null) return null
                return <line key={p.period} x1={x(i - 1)} y1={y(totals[i - 1])} x2={x(i)} y2={y(v)} stroke={statusColor(p)} strokeWidth="2.2" />
              })}
              {points.map((p, i) => totals[i] == null ? null : (
                <circle key={p.period} cx={x(i)} cy={y(totals[i])} r="3.5" fill={statusColor(p)}>
                  <title>{`${p.period} · Total dilaporkan: ${money(totals[i])} · Diterima: ${money(p.values[0])} · Pending: ${money(p.values[1])}`}</title>
                </circle>
              ))}
            </g>
          ) : perOwnerStatus ? names.map((name,j) => <g key={j}>
            {points.map((p,i) => {
              const v = p.values[j], prev = points[i-1]?.values[j]
              if (v == null || prev == null) return null
              const [a,b] = p.statuses[j]
              return <line key={p.period} x1={x(i-1)} y1={y(prev)} x2={x(i)} y2={y(v)} stroke={ownerColor(j)} strokeWidth="2.2" strokeDasharray={b != null && b !== 0 ? (a != null && a !== 0 ? '2 3' : '7 4') : undefined} />
            })}
            {points.map((p,i) => p.values[j] == null ? null : <circle key={p.period} cx={x(i)} cy={y(p.values[j])} r="3" fill={ownerColor(j)}><title>{`${name} · ${p.period} · Total: ${money(p.values[j])} · Diterima: ${money(p.statuses[j][0])} · Pending: ${money(p.statuses[j][1])}`}</title></circle>)}
          </g>) : names.map((name, j) => {
              let paths = [],
                cur = []
              points.forEach((p, i) => {
                const v = p.values[j]
                if (v == null) {
                  if (cur.length) paths.push(cur)
                  cur = []
                } else cur.push([x(i), y(v), p.period, v])
              })
              if (cur.length) paths.push(cur)
              return (
                <g key={j}>
                  {paths.map((seg, k) => (
                    <g key={k}>
                      {area && seg.length > 1 && (
                        <path
                          d={`M${seg[0][0]},${y(0)} ${seg.map((p) => `L${p[0]},${p[1]}`).join(' ')} L${seg.at(-1)[0]},${y(0)} Z`}
                          fill={`url(#${gradientId}-${j})`}
                        />
                      )}
                      <path
                        d={seg.map((p, i) => `${i ? 'L' : 'M'}${p[0]},${p[1]}`).join(' ')}
                        fill="none"
                        stroke={color(j)}
                        strokeWidth="2.2"
                      />
                      {seg.map((p) => (
                        <circle key={p[0]} cx={p[0]} cy={p[1]} r="3.5" fill={color(j)}>
                          <title>{`${name} · ${p[2]}: ${money(p[3])}`}</title>
                        </circle>
                      ))}
                    </g>
                  ))}
                </g>
              )
            })}
        {active && <g pointerEvents="none">
          <line x1={x(hover.index)} x2={x(hover.index)} y1={top} y2={y(0)} stroke="#64748b" strokeDasharray="4 4" />
          {!bar && !stack && !combinedStatus && active.values.map((value,j) => value == null ? null : <circle key={j} cx={x(hover.index)} cy={y(value)} r="4.5" fill="white" stroke={ownerColor(j)} strokeWidth="2" />)}
        </g>}
        {points.map((p,i) => <rect key={`hover-${p.period}`} x={x(i)-step/2} y={top} width={step} height={ph} fill="transparent" tabIndex={0} aria-label={`${p.period}: ${p.values.map((v,j) => `${names[j]} ${money(v)}`).join("; ")}`} onFocus={e => locate(e,i,p)} onBlur={() => setHover(null)} onPointerEnter={e => locate(e,i,p)} onPointerMove={e => locate(e,i,p)} onClick={() => {if(perOwnerStatus)setPinned(p.period); onPeriod?.(p.period)}} onKeyDown={e=>{if(perOwnerStatus && (e.key==='Enter'||e.key===' ')){e.preventDefault();setPinned(p.period)}}} />)}
        {points.map((p, i) => (
          <g
            key={p.period}
            onClick={() => onPeriod?.(p.period)}
            style={{ cursor: onPeriod ? 'pointer' : 'default' }}
          >
            <rect x={x(i) - step / 2} y={h - bottom} width={step} height={bottom} fill="transparent" />
            {(!fit || i % Math.ceil(points.length / 8) === 0 || (i === points.length - 1 && (i % Math.ceil(points.length / 8)) >= Math.ceil(points.length / 8) / 2)) && <text
              x={x(i)}
              y={h - bottom + 12}
              textAnchor="end"
              transform={`rotate(-35 ${x(i)} ${h - bottom + 12})`}
              fill="#52647a"
              fontSize="10"
            >
              {p.period}
            </text>}
            <title>
              {p.period}: {p.values.map((v, j) => `${names[j]} ${money(v)}`).join(' · ')}
            </title>
          </g>
        ))}
      </svg>
      {active && <div role="status" className="rounded-xl shadow-lg text-xs text-white p-3" style={{position:'absolute',top:Math.max(0,hover.top-12),left:`clamp(8px, ${hover.left+12}px, calc(100% - min(340px, calc(100% - 16px)) - 8px))`,background:'#0f172a',width:'min(340px, calc(100% - 16px))',pointerEvents:'none',zIndex:10}}>
        <div className="flex justify-between gap-2 border-b border-white/20 pb-2 mb-2"><b>{active.period}</b><span>{entries.length} seri</span></div>
        {entries.slice(0,perOwnerStatus?4:entries.length).map(({name,j,value,status})=><div key={j} className="mb-2"><div className="flex justify-between gap-3 items-start"><span style={{overflowWrap:'anywhere'}}><span style={{color:ownerColor(j)}}>● </span>{name}</span><b className="shrink-0" style={{color:'#bef264'}}>{money(value)}</b></div>{perOwnerStatus && status && <div className="text-white/75 pl-3 mt-1">{status[0]!=null && status[1]!=null ? `Diterima ${money(status[0])} · Pending ${money(status[1])}` : status[1]!=null ? 'Pending' : 'Diterima'}</div>}</div>)}
        {perOwnerStatus && entries.length>4 && <div className="text-white/80">+{entries.length-4} seri lainnya{perOwnerStatus?' · Klik titik untuk detail':''}</div>}
      </div>}
      {perOwnerStatus && selected && <div className="border border-line rounded-xl p-3 mt-3"><div className="flex justify-between items-center gap-2"><b>Detail {selected.period}</b><Button secondary onClick={()=>setPinned(null)}>Tutup</Button></div><DataTable headers={['Huria','Total dilaporkan','Diterima','Pending']} rows={names.map((name,j)=>[name,selected.values[j],selected.statuses?.[j]?.[0],selected.statuses?.[j]?.[1]]).filter(r=>r[1]!=null).map(r=>[r[0],...r.slice(1).map(money)])}/></div>}
    </div>
  )
}
export function CategorySummary({ series, onSelect }) {
  const stats = series
    .map((s) => ({ ...s, value: knownSum(list(s.points).map((p) => p.value)) }))
    .filter((s) => s.value != null)
    .sort((a, b) => b.value - a.value)
  const max = Math.max(1, ...stats.map((s) => s.value))
  return (
    <Panel title="Kontribusi kategori tercatat">
      {stats.length ? (
        <>
          {stats.slice(0, 12).map((s) => (
            <div key={s.key}>
              <div className="kf-actions" style={{ justifyContent: 'space-between' }}>
                {onSelect ? (
                  <button className="kf-link" onClick={() => onSelect(s.key)}>
                    {s.name}
                  </button>
                ) : (
                  <b>{s.name}</b>
                )}
                <span>{money(s.value)}</span>
              </div>
              <div style={{ height: 8, background: '#e8edf5', borderRadius: 4 }}>
                <div
                  style={{ width: `${(100 * s.value) / max}%`, height: 8, background: '#2563a5', borderRadius: 4 }}
                />
              </div>
            </div>
          ))}
          {stats.length > 12 && <p className="kf-muted">12 kategori teratas; seluruh kategori ada di tabel.</p>}
        </>
      ) : (
        <Empty>Belum ada observasi untuk menghitung kontribusi.</Empty>
      )}
    </Panel>
  )
}
export const chartTypes = [
  ['line', 'Line chart'],
  ['bar', 'Bar chart'],
  ['horizontal', 'Horizontal bar'],
  ['donut', 'Donut'],
  ['stack', 'Stacked bar'],
  ['histogram', 'Histogram'],
  ['box', 'Box plot'],
  ['area', 'Area chart'],
  ['treemap', 'Treemap'],
  ['heatmap', 'Heatmap'],
  ['sankey', 'Sankey'],
  ['multiples', 'Small multiples'],
]
export function Flow({ view, central, onSelect, allocationRows }) {
  if (!central && !allocationRows)
    return <Empty>Pilih pemasukan bruto dan muat ulang snapshot untuk melihat pembagian tersimpan.</Empty>
  const alloc = new Map((allocationRows || []).map((r) => [r.week + '/' + r.categoryId, r]))
  const nodes = new Map(),
    links = new Map(),
    owners = new Map(list(view.owners).map((o) => [o.huriaId, o]))
  function node(id, label, level, selectable = false, key = '') {
    nodes.set(id, { id, label, level, selectable, key })
    return id
  }
  function edge(source, target, value) {
    const key = source + '>' + target
    links.set(key, { source, target, value: (links.get(key)?.value || 0) + value })
  }
  for (const o of view.observations) {
    if (o.value <= 0) continue
    const c = view.categories.find((x) => x.key === o.key)
    if (!c) continue
    const owner = owners.get(o.huriaId)
    let a, b, d
    if (central) {
      a = node('cat:' + o.key, c.name, 0, true, o.key)
      b = node('huria:' + o.huriaId, owner?.huriaName || o.huriaId, 1)
      d = node('central', 'Penerimaan Pusat', 2)
    } else {
      a = node('group:' + o.group, o.group || 'Belum terkelompok', 0)
      b = node('cat:' + o.key, c.name, 1, true, o.key)
      const stored = alloc.get(o.week + '/' + o.categoryId)
      if (!stored || stored.amount !== o.value || stored.local + stored.central !== o.value)
        return <Empty>Snapshot alokasi tidak cocok; muat ulang.</Empty>
      edge(a, b, o.value)
      if (stored.local > 0) edge(b, node('local', 'Bagian Huria', 2), stored.local)
      if (stored.central > 0) edge(b, node('central', 'Bagian Pusat', 2), stored.central)
      continue
    }
    edge(a, b, o.value)
    edge(b, d, o.value)
  }
  if (nodes.size > 65) return <Empty>Persempit kategori/wilayah untuk diagram aliran (maksimal 65 node).</Empty>
  return (
    <SankeyChart
      nodes={[...nodes.values()]}
      links={[...links.values()]}
      labels={
        central ? ['Kategori', 'Huria', 'Penerimaan Pusat'] : ['Kelompok standar', 'Kategori', 'Alokasi tersimpan']
      }
      onNodeClick={(n) => n.key && onSelect(n.key)}
    />
  )
}
function Heatmap({ points, series, onSelect, onPeriod }) {
  const max = Math.max(1, ...points.flatMap((p) => p.values.filter((v) => v != null)))
  return (
    <div className="kf-table-wrap">
      <table>
        <thead>
          <tr>
            <th>Kategori</th>
            {points.map((p) => (
              <th key={p.period}>
                <button className="kf-link" onClick={() => onPeriod(p.period)}>
                  {p.period}
                </button>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {series.map((s, i) => (
            <tr key={s.key}>
              <td>
                <button className="kf-link" onClick={() => onSelect(s.key)}>
                  {s.name}
                </button>
              </td>
              {points.map((p) => {
                const v = p.values[i]
                return (
                  <td
                    key={p.period}
                    title={money(v)}
                    style={{
                      background: v == null ? '#f3f5f8' : `rgba(37,99,165,${0.08 + (0.75 * v) / max})`,
                      color: v != null && v / max > 0.65 ? 'white' : undefined,
                    }}
                  >
                    {money(v)}
                  </td>
                )
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
export function Visuals({ view, central = false, onSelect, allocationRows, controlledType }) {
  const [localType, setType] = useState('line'),
    [period, setPeriod] = useState('')
  const type = controlledType || localType
  const series = view.series,
    periods = view.periods.map((p) => p.period)
  const points = useMemo(() => {
    const maps = series.map((s) => new Map(list(s.points).map((p) => [p.period, p.value])))
    return periods.map((period) => ({ period, values: maps.map((m) => m.get(period) ?? null) }))
  }, [view])
  const stats = series
    .map((s, i) => ({ key: s.key, label: s.name, color: color(i), value: knownSum(s.points.map((p) => p.value)) }))
    .filter((s) => s.value != null)
  const known = stats.length > 0,
    tooMany = !['line', 'bar'].includes(type) && (series.length > 20 || periods.length > 120)
  const complete = points.every((p) => p.values.every((v) => v != null))
  const chartSeries = series.map((s, i) => ({ key: 's' + i, label: s.name, color: color(i) }))
  const chartData = points.map((p) => ({
    label: p.period,
    ...Object.fromEntries(p.values.map((v, i) => ['s' + i, v])),
    __observations: Object.fromEntries(p.values.map((v, i) => ['s' + i, v == null ? 0 : 1])),
  }))
  const selection = view.rows.filter((r) => !period || r.period === period)
  const distribution = view.observations
  let chart
  if (!known) chart = <Empty>Belum ada data tercatat; grafik tidak mengisi nilai kosong dengan nol.</Empty>
  else if (tooMany)
    chart = (
      <Empty>Pilih maksimal 20 kategori dan 120 periode untuk grafik. Data tabel dan ekspor tetap tersedia.</Empty>
    )
  else
    switch (type) {
      case 'line':
      case 'bar':
      case 'stack':
      case 'area':
        chart =
          type === 'stack' && !complete ? (
            <Empty>
              Stacked bar membutuhkan setiap kategori pada periode yang tersedia. Gunakan line/bar untuk data
              berlubang.
            </Empty>
          ) : complete && periods.length > 1 && periods.length <= 120 ? (
            type === 'line' ? (
              <SvgLineChart data={chartData} series={chartSeries} />
            ) : type === 'bar' ? (
              <ComparisonGroupedBarChart data={chartData} series={chartSeries} />
            ) : type === 'stack' ? (
              <SvgStackedBarChart data={chartData} series={chartSeries} />
            ) : (
              <SvgAreaChart data={chartData} series={chartSeries} />
            )
          ) : (
            <Trend
              points={points}
              names={series.map((s) => s.name)}
              onPeriod={setPeriod}
              bar={type === 'bar'}
              area={type === 'area'}
            />
          )
        break
      case 'horizontal':
        chart = <SvgHorizontalBarChart data={stats.map((s) => ({ label: s.label, value: s.value, key: s.key }))} />
        break
      case 'donut':
      case 'treemap': {
        const data = stats.filter((x) => x.value > 0)
        chart = data.length ? (
          type === 'donut' ? (
            <SvgDonutChart data={data} />
          ) : (
            <SvgTreemapChart data={data} height={300} />
          )
        ) : (
          <Empty>Nominal tercatat seluruhnya nol; tidak ada proporsi positif.</Empty>
        )
        break
      }
      case 'histogram':
        chart = distribution.length ? (
          <SvgHistogramChart data={distribution.map((o) => ({ label: o.week, value: o.value }))} />
        ) : (
          <Empty />
        )
        break
      case 'box': {
        const ds = series.map((s, i) => ({ key: `s${i}`, label: s.name, color: color(i) })),
          ids = new Map(series.map((s, i) => [s.key, i]))
        const data = distribution.map((o) => {
          const k = `s${ids.get(o.key)}`
          return { label: o.week, [k]: o.value, __observations: { [k]: 1 } }
        })
        chart = data.length ? <SvgBoxPlotChart data={data} series={ds} /> : <Empty />
        break
      }
      case 'heatmap':
        chart = complete ? (
          <SvgHeatmapChart data={chartData} series={chartSeries} />
        ) : (
          <Heatmap points={points} series={series} onSelect={onSelect} onPeriod={setPeriod} />
        )
        break
      case 'sankey':
        chart = <Flow view={view} central={central} onSelect={onSelect} allocationRows={allocationRows} />
        break
      case 'multiples':
        chart = (
          <div className="kf-grid">
            {series.map((s, i) => (
              <Panel key={s.key}>
                <button className="kf-link" onClick={() => onSelect(s.key)}>
                  {s.name}
                </button>
                <Trend
                  names={[s.name]}
                  points={points.map((p) => ({ period: p.period, values: [p.values[i]] }))}
                  compact
                  scaleMax={Math.max(1, ...points.flatMap((p) => p.values.map((v) => v ?? 0)))}
                  onPeriod={setPeriod}
                />
              </Panel>
            ))}
          </div>
        )
        break
      default:
        chart = <Empty />
    }
  const total = view.total.value,
    top = [...stats].sort((a, b) => b.value - a.value)[0],
    values = distribution.map((o) => o.value).sort((a, b) => a - b),
    median = values.length
      ? values.length % 2
        ? values[(values.length - 1) / 2]
        : (values[values.length / 2 - 1] + values[values.length / 2]) / 2
      : null
  return (
    <>
      <Panel
        title="Studio Visualisasi"
        detail="12 tipe grafik; nilai berasal dari observasi tersimpan. Gunakan pilihan periode dan fokus kategori untuk mengeksplorasi."
      >
        <div className="kf-chart-toolbar">
          {!controlledType && (
            <Field label="Tipe grafik">
              <select value={type} onChange={(e) => setType(e.target.value)}>
                {chartTypes.map(([k, l]) => (
                  <option key={k} value={k}>
                    {l}
                  </option>
                ))}
              </select>
            </Field>
          )}
          <Field label="Drill-down periode">
            <select value={periods.includes(period) ? period : ''} onChange={(e) => setPeriod(e.target.value)}>
              <option value="">Semua periode</option>
              {periods.map((p) => (
                <option key={p}>{p}</option>
              ))}
            </select>
          </Field>
        </div>
        {chart}
        <Notice>
          {view.total.complete
            ? 'Cakupan sel terpilih lengkap.'
            : 'Cakupan tidak lengkap atau tidak berlaku. Nominal parsial tidak menunjukkan total yang seharusnya.'}
        </Notice>
        <div className="kf-check-list">
          {series.map((s) => (
            <Button secondary key={s.key} onClick={() => onSelect(s.key)}>
              Fokus: {s.name}
            </Button>
          ))}
        </div>
        <p className="kf-muted">
          Fokus kategori memperbarui filter server dan ekspor. Drill-down periode di bawah ini hanya mempersempit
          tabel detail.
        </p>
      </Panel>
      <Panel title="Detail hasil visualisasi">
        <DataTable
          headers={[...(central ? ['Huria'] : []), 'Kategori', 'Periode', 'Nominal', 'Cakupan']}
          rows={selection.map((r) => [
            ...(central ? [r.owner] : []),
            r.name,
            r.period,
            money(r.value),
            `${r.observedCells}/${r.expectedCells}`,
          ])}
        />
      </Panel>
      <Panel title="Temuan analitik dari filter aktual">
        <p>
          Total tercatat: {money(total)}. {view.total.observedCells}/{view.total.expectedCells} sel kategori-minggu
          tersedia.
        </p>
        <p>
          {top
            ? `Kontribusi terbesar yang tercatat: ${top.label}, ${money(top.value)}${total > 0 ? ' (' + percent((100 * top.value) / total) + ')' : ''}.`
            : 'Belum ada kategori dengan observasi tercatat.'}
        </p>
        <p>
          Observasi kategori-minggu: {values.length}. Median: {money(median)}.{' '}
          {values.length
            ? `Rentang tercatat ${money(values[0])} sampai ${money(values.at(-1))}.`
            : 'Distribusi belum dapat dinilai.'}
        </p>
        <p>Temuan deskriptif, bukan prediksi maupun bukti kausalitas.</p>
      </Panel>
    </>
  )
}
