import { ROLE_PUSAT, ROLE_HURIA } from './roles.js'

export const ROUTES_PUSAT = Object.freeze({
  dashboard: '/', tabel: '/tabel', studio: '/studio-visualisasi',
  storytelling: '/storytelling', model: '/model-prediksi',
  kewajiban: '/monitoring-setoran', perbandingan: '/wilayah',
  'kelola-wilayah': '/kelola-wilayah',
})
export const ROUTES_HURIA = Object.freeze({
  dashboard: '/', tabel: '/tabel', studio: '/studio-visualisasi',
  storytelling: '/storytelling', model: '/model-prediksi',
  kewajiban: '/monitoring-setoran', perbandingan: '/wilayah',
  manajemen: '/manajemen',
})

function config(role) {
  if (role === ROLE_PUSAT) return { prefix: '/pusat', routes: ROUTES_PUSAT }
  if (role === ROLE_HURIA) return { prefix: '/huria', routes: ROUTES_HURIA }
  throw new Error('Role tidak dikenal')
}
const within = (path, base) => path === base || path.startsWith(base + '/')

// A foreign role's URL always returns to the authenticated role dashboard.
export function localPath(role, pathname = '/') {
  const { prefix } = config(role)
  if (within(pathname, prefix)) return pathname.slice(prefix.length) || '/'
  if (within(pathname, '/pusat') || within(pathname, '/huria')) return '/'
  return pathname
}

export function tabFor(role, path) {
  const { routes } = config(role)
  const p = localPath(role, path)
  if (within(p, '/wilayah')) return 'perbandingan'
  if (within(p, '/visualisasi') || within(p, '/studio') || within(p, '/studio-visualisasi')) return 'studio'
  if (within(p, '/model-prediksi')) return 'model'
  if (within(p, '/monitoring-setoran')) return 'kewajiban'
  if (within(p, '/tabel')) return 'tabel'
  if (within(p, '/storytelling')) return 'storytelling'
  if (within(p, '/kelola-wilayah') || within(p, '/kelola')) return routes['kelola-wilayah'] ? 'kelola-wilayah' : 'dashboard'
  if (within(p, '/manajemen') || within(p, '/pengaturan')) return routes.manajemen ? 'manajemen' : 'dashboard'
  return 'dashboard'
}
export function rolePath(role, path) {
  const { prefix, routes } = config(role)
  const local = localPath(role, path)
  const tab = tabFor(role, path)
  // Preserve wilayah drill-down; canonicalize old aliases and forbidden routes.
  const canonical = tab === 'perbandingan' && /^\/wilayah\/(distrik|resort|huria)\/[^/]+\/?$/.test(local)
    ? local : routes[tab]
  return prefix + (canonical === '/' ? '' : canonical)
}
