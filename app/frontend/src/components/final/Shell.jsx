import { useCallback, useEffect, useState } from 'react'
import { useFinal } from '../../context/FinalSession.jsx'
import { HURIA, PUSAT, qs } from '../../api/finalApi.js'
import { dayWIB, sundays, addDays, INCOME, EXPENSE } from '../../lib/finalFinance.js'
import { FinalBoundary, useQuery } from './Shared.jsx'
import { finalRoute, finalPath, finalLocation, finalNavigate } from '../../auth/finalRoutes.js'
import { Sidebar as HuriaSidebar } from '../huria/Sidebar.jsx'
import { Navbar as HuriaNavbar } from '../huria/Navbar.jsx'
import { Sidebar as PusatSidebar } from '../pusat/Sidebar.jsx'
import { Navbar as PusatNavbar } from '../pusat/Navbar.jsx'
const toOldTab = (id) => (id === 'studio-visualisasi' ? 'studio' : id === 'wilayah' ? 'perbandingan' : id)
const fromOldTab = (id) => (id === 'studio' ? 'studio-visualisasi' : id === 'perbandingan' ? 'wilayah' : id)
function previousMonth(day) {
  const [y, m] = day.split('-').map(Number)
  return new Date(Date.UTC(y, m - 2, 1)).toISOString().slice(0, 7)
}
export function Shell({ role, menus }) {
  const { pending: requestCount } = useFinal(),
    local = role === 'HURIA',
    prefix = finalPath(role, 'dashboard')
  const [path, setPath] = useState(() => finalLocation(role, location.pathname)),
    [collapsed, setCollapsed] = useState(false),
    [mobile, setMobile] = useState(false),
    [rev, setRev] = useState(0),
    [reminder, setReminder] = useState(null)
  const navigate = useCallback(
    (target, context = null) => {
      const next = finalNavigate(role, target)
      if (location.pathname !== next) history.pushState({}, '', next)
      setPath(next)
      setReminder(context)
      setMobile(false)
      window.scrollTo(0, 0)
    },
    [role],
  )
  useEffect(() => {
    const sync = () => {
      const next = finalLocation(role, location.pathname)
      if (location.pathname !== next) history.replaceState({}, '', next)
      setPath(next)
      setReminder(null)
    }
    sync()
    window.addEventListener('popstate', sync)
    return () => window.removeEventListener('popstate', sync)
  }, [role])
  const tab = finalRoute(role, path),
    Page = menus.find((m) => m[0] === tab)?.[2] || menus[0][2],
    title = menus.find((m) => m[0] === tab)?.[1] || 'Dashboard'
  const finance = useQuery(HURIA + '/finance', undefined, local),
    events = useQuery(qs(HURIA + '/history', { limit: 50 }), undefined, local)
  const directory = useQuery('/keuangan/hierarchy?scope=managed', undefined, !local),
    previous = previousMonth(dayWIB()),
    pending = useQuery(qs(PUSAT + '/reporting', { month: previous, limit: 50 }), undefined, !local)
  // Only query the logged-in role. Poll read-only notifications while the workspace is open.
  useEffect(() => {
    const timer = setInterval(() => {
      if (local) {
        finance.reload()
        events.reload()
      } else {
        directory.reload()
        pending.reload()
      }
    }, 60000)
    return () => clearInterval(timer)
  }, [local])
  const state = finance.data,
    reminders = []
  if (local && state) {
    for (const month of [previousMonth(state.today), state.today.slice(0, 7)])
      for (const week of sundays(month))
        if (week >= state.finance.start && week < state.today)
          for (const kind of [INCOME, EXPENSE])
            if (!state.finance.reports.some((r) => r.week === week && r.kind === kind)) {
              const deadline = addDays(week, 3)
              reminders.push({
                week: { id: week, month, deadline },
                kind,
                status:
                  state.today > deadline
                    ? 'TERLAMBAT_BELUM_LAPOR'
                    : state.today === deadline
                      ? 'JATUH_TEMPO'
                      : 'MENUNGGU_LAPORAN',
              })
            }
  }
  const notifications = (events.data?.events || []).filter((e) =>
    ['PENERIMAAN_DITERIMA', 'PENERIMAAN_DIBUKA_KEMBALI'].includes(e.action),
  )
  async function refresh() {
    finance.reload()
    events.reload()
    directory.reload()
    pending.reload()
    setRev((v) => v + 1)
  }
  const sidebarProps = {
    activeTab: toOldTab(tab),
    onSelectTab: (id) => navigate(finalPath(role, fromOldTab(id))),
    isCollapsed: collapsed,
    onToggleCollapse: () => setCollapsed((v) => !v),
    isMobileOpen: mobile,
    onCloseMobile: () => setMobile(false),
  }
  const navProps = { activeTabTitle: title, onRefreshData: refresh, onOpenMobileSidebar: () => setMobile(true) }
  return (
    <div className="min-h-screen w-full bg-canvas flex font-sans text-ink">
      {local ? <HuriaSidebar {...sidebarProps} /> : <PusatSidebar {...sidebarProps} />}
      <div className="flex-1 flex flex-col min-w-0 w-full min-h-screen">
        {local ? (
          <HuriaNavbar
            {...navProps}
            reminders={reminders}
            notifications={notifications}
            notificationError={finance.error || events.error}
            onReminder={(r) =>
              navigate(r.kind === EXPENSE ? '/keuangan/pengeluaran' : '/keuangan/pemasukan', {
                month: r.week?.month || r.reference,
                week: r.week?.id,
                kind: r.kind,
              })
            }
          />
        ) : (
          <PusatNavbar
            {...navProps}
            managedCount={directory.data?.huria?.length || 0}
            reminders={(pending.data?.rows || [])
              .filter((r) => r.report.canApprove)
              .map((r) => ({ id: r.huria.huriaId, name: r.huria.huriaName, month: r.report.month }))}
            onReminder={(r) => navigate('/pelaporan/huria/' + r.id + '/' + r.month)}
          />
        )}
        <main className="flex-1 p-5 sm:p-7 lg:p-8 w-full max-w-full">
          <div className="kf-content pb-12">
            <div role="status" aria-live="polite" className="sticky top-0 z-20 min-h-6 pointer-events-none">{requestCount > 0 && <span className="inline-flex items-center gap-2 rounded-lg bg-white border px-3 py-1 text-xs text-primary shadow-sm"><span aria-hidden="true" className="w-3 h-3 rounded-full border-2 border-current border-r-transparent animate-spin"/>Sedang memuat atau memproses data...</span>}</div>
            <FinalBoundary key={`${path}:${rev}`}>
              <Page
                key={`${path}:${rev}`}
                path={path.slice(prefix.length) || '/'}
                onNavigate={navigate}
                reminder={reminder}
              />
            </FinalBoundary>
            {['dashboard', 'studio-visualisasi', 'tabel'].includes(tab) && (
              <p className="mt-5 text-xs text-muted leading-relaxed">
                Skenario awal PG-003 · Pemasukan Balige memakai bruto warta pada 126 minggu. Pelengkap Balige,
                seluruh data Simaremare Jae dan pengeluaran kedua Huria adalah simulasi. Data baru mengikuti
                laporan yang disimpan.
              </p>
            )}
          </div>
        </main>
      </div>
    </div>
  )
}
