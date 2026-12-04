import { useState, useEffect, useCallback, useMemo } from 'react'
import { getWilayah } from '../api/wilayahApi'
import { Navbar } from '../components/pusat/Navbar'
import { Sidebar } from '../components/pusat/Sidebar'
import { FilterControls } from '../components/FilterControls'
import { DashboardPage } from '../pages/pusat/DashboardPage'
import { StudioVisualisasiPage } from '../pages/pusat/StudioVisualisasiPage'
import { DataTabelPage } from '../pages/pusat/DataTabelPage'
import { KelolaWilayahPage } from '../pages/pusat/KelolaWilayahPage'
import { StorytellingPage } from '../pages/pusat/StorytellingPage'
import { ModelPrediksiPage } from '../pages/pusat/ModelPrediksiPage'
import { MonitoringSetoranPage } from '../pages/pusat/MonitoringSetoranPage'
import { WilayahLevelPage } from '../pages/pusat/WilayahLevelPage'
import { HuriaDetailPage } from '../pages/pusat/HuriaDetailPage'
import { setLiveWilayahTree } from '../api/wilayahExplorerApi'
import { Loader2, AlertCircle } from 'lucide-react'
import { ROLE_PUSAT } from '../auth/roles'
import { localPath, rolePath, tabFor, ROUTES_PUSAT } from '../auth/roleRoutes'

const tabFromPath = (path) => tabFor(ROLE_PUSAT, path)

export default function PusatHKBPLayout() {
  const [wilayahData, setWilayahData] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)

  // URL Path Routing State
  const [currentPath, setCurrentPath] = useState(() => {
    return typeof window !== 'undefined' ? localPath(ROLE_PUSAT, window.location.pathname) : '/'
  })

  // Current Active Sidebar Tab
  const [activeTab, setActiveTab] = useState(() =>
    typeof window !== 'undefined' ? tabFromPath(window.location.pathname) : 'dashboard'
  )

  // Sidebar collapse & mobile state
  const [isSidebarCollapsed, setIsSidebarCollapsed] = useState(false)
  const [isMobileSidebarOpen, setIsMobileSidebarOpen] = useState(false)

  // Global Filter State
  const [filters, setFilters] = useState({
    distrik: '',
    resort: '',
    huria: '',
    periodeType: 'Tahun',
    tahun: '2026',
    bulan: '',
    mingguISO: '',
    startDate: '',
    endDate: '',
  })

  // Dengarkan navigasi balik/maju (popstate) browser
  useEffect(() => {
    const handlePopState = () => {
      const path = window.location.pathname
      const next = rolePath(ROLE_PUSAT, path)
      if (path !== next) {
        const search = tabFromPath(next) === 'dashboard' ? '' : window.location.search
        window.history.replaceState(null, '', next + search)
      }
      setCurrentPath(localPath(ROLE_PUSAT, next))
      setActiveTab(tabFromPath(next))
    }
    handlePopState()
    window.addEventListener('popstate', handlePopState)
    return () => window.removeEventListener('popstate', handlePopState)
  }, [])

  // Fungsi navigasi internal SPA tanpa full page reload
  const handleNavigate = useCallback((path) => {
    if (typeof window !== 'undefined') {
      const target = new URL(path, window.location.origin)
      const next = rolePath(ROLE_PUSAT, target.pathname)
      const search = tabFromPath(next) === 'dashboard' ? '' : target.search
      window.history.pushState({}, '', next + search)
      setCurrentPath(localPath(ROLE_PUSAT, next))
      setActiveTab(tabFromPath(next))
    }
  }, [])

  const handleSelectTab = useCallback((tabId) => {
    if (!Object.hasOwn(ROUTES_PUSAT, tabId)) return
    if (tabId === 'perbandingan' && currentPath.startsWith('/wilayah')) return
    handleNavigate(ROUTES_PUSAT[tabId])
  }, [currentPath, handleNavigate])

  // Fetch Wilayah Data
  const fetchData = useCallback(async () => {
    setLoading(true)
    setError(null)
    try {
      const data = await getWilayah()
      setWilayahData(data || [])
      setLiveWilayahTree(data || [])
    } catch (err) {
      setError(err.message || 'Gagal memuat data wilayah HKBP')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchData()
  }, [fetchData])

  // Parser rute wilayah HKBP
  const wilayahRoute = useMemo(() => {
    if (!currentPath.startsWith('/wilayah')) {
      // Jika tab perbandingan aktif tapi path belum di-update, arahkan ke rute awal sesuai role
      if (activeTab === 'perbandingan') {
        return { type: 'distrik-list', id: '' }
      }
      return null
    }

    const huriaMatch = currentPath.match(/^\/wilayah\/huria\/([^/?#]+)/)
    if (huriaMatch) return { type: 'huria', id: huriaMatch[1] }

    const resortMatch = currentPath.match(/^\/wilayah\/resort\/([^/?#]+)/)
    if (resortMatch) return { type: 'resort', id: resortMatch[1] }

    const distrikMatch = currentPath.match(/^\/wilayah\/distrik\/([^/?#]+)/)
    if (distrikMatch) return { type: 'distrik', id: distrikMatch[1] }

    return { type: 'distrik-list', id: '' }
  }, [currentPath, activeTab])

  // Active Tab Title Mapping
  const tabTitles = {
    dashboard: 'Dashboard Pusat HKBP',
    tabel: 'Data tabel',
    studio: 'Visualisasi',
    storytelling: 'Storytelling',
    model: 'Prediksi Pelean (ML)',
    kewajiban: 'Monitoring Kewajiban Setoran',
    perbandingan: 'Wilayah & Huria',
    'kelola-wilayah': 'Kelola Wilayah',
    manajemen: 'Pengaturan',
  }

  return (
    <div className="min-h-screen w-full bg-canvas flex font-sans text-ink">
      {/* Sidebar (Desktop sticky / Mobile drawer) */}
      <Sidebar
        activeTab={activeTab}
        onSelectTab={handleSelectTab}
        isCollapsed={isSidebarCollapsed}
        onToggleCollapse={() => setIsSidebarCollapsed(!isSidebarCollapsed)}
        isMobileOpen={isMobileSidebarOpen}
        onCloseMobile={() => setIsMobileSidebarOpen(false)}
      />

      {/* Main Container Area */}
      <div className="flex-1 flex flex-col min-w-0 w-full min-h-screen">
        {/* Top Navbar */}
        <Navbar
          onRefreshData={fetchData}
          wilayahData={wilayahData}
          activeTabTitle={tabTitles[activeTab] || 'Dashboard'}
          onOpenMobileSidebar={() => setIsMobileSidebarOpen(true)}
        />

        {/* Content Area */}
        <main className="flex-1 p-5 sm:p-7 lg:p-8 overflow-y-auto w-full max-w-full">
          {loading && wilayahData.length === 0 ? (
            <div className="h-96 flex flex-col items-center justify-center gap-3.5 text-muted">
              <Loader2 className="w-8 h-8 animate-spin text-primary" />
              <span className="text-sm font-medium">
                Memuat data operasional & hierarki HKBP...
              </span>
            </div>
          ) : error ? (
            <div className="p-5 rounded-2xl bg-danger/10 border border-danger/20 text-danger flex items-center gap-3.5">
              <AlertCircle className="w-6 h-6 shrink-0" />
              <div>
                <h4 className="text-sm font-bold m-0">Gagal Mengambil Data</h4>
                <p className="text-xs mt-1 mb-0">{error}</p>
                <button
                  onClick={fetchData}
                  className="mt-2 text-xs font-bold underline bg-transparent border-none text-danger cursor-pointer p-0"
                >
                  Coba lagi
                </button>
              </div>
            </div>
          ) : (
            <>
              {/* Filter Controls hanya untuk Data Tabel */}
              {activeTab === 'tabel' && (
                <FilterControls
                  wilayahData={wilayahData}
                  filters={filters}
                  onFilterChange={setFilters}
                  showOrgFilter={true}
                  showTimeFilter={true}
                />
              )}

              {/* Page Views */}
              {activeTab === 'dashboard' && (
                <DashboardPage
                  wilayahData={wilayahData}
                  filters={filters}
                  onNavigateTab={handleSelectTab}
                />
              )}

              {/* RUTE WILAYAH HKBP BERJENJANG */}
              {activeTab === 'perbandingan' && wilayahRoute && (
                <>
                  {wilayahRoute.type === 'huria' ? (
                    <HuriaDetailPage
                      idHuria={wilayahRoute.id}
                      globalFilters={filters}
                      onNavigate={handleNavigate}
                    />
                  ) : wilayahRoute.type === 'resort' ? (
                    <WilayahLevelPage
                      level="huria"
                      idInduk={wilayahRoute.id}
                      globalFilters={filters}
                      onNavigate={handleNavigate}
                    />
                  ) : wilayahRoute.type === 'distrik' ? (
                    <WilayahLevelPage
                      level="resort"
                      idInduk={wilayahRoute.id}
                      globalFilters={filters}
                      onNavigate={handleNavigate}
                    />
                  ) : (
                    <WilayahLevelPage
                      level="distrik"
                      idInduk=""
                      globalFilters={filters}
                      onNavigate={handleNavigate}
                    />
                  )}
                </>
              )}

              {activeTab === 'studio' && (
                <StudioVisualisasiPage
                  wilayahData={wilayahData}
                  filters={filters}
                  onFilterChange={setFilters}
                />
              )}

              {activeTab === 'storytelling' && <StorytellingPage />}

              {activeTab === 'model' && <ModelPrediksiPage />}

              {activeTab === 'kewajiban' && <MonitoringSetoranPage wilayahData={wilayahData} />}

              {activeTab === 'tabel' && (
                <DataTabelPage wilayahData={wilayahData} filters={filters} />
              )}

              {activeTab === 'kelola-wilayah' && (
                <KelolaWilayahPage onDataUpdated={fetchData} />
              )}

            </>
          )}
        </main>
      </div>
    </div>
  )
}
