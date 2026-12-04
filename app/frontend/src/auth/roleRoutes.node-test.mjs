import { test } from 'node:test'
import assert from 'node:assert/strict'
import { ROLE_PUSAT, ROLE_HURIA, normalizeRole, normalizeUser } from './roles.js'
import { rolePath, tabFor, ROUTES_PUSAT, ROUTES_HURIA } from './roleRoutes.js'

test('legacy and canonical roles map to correct workspace; unknown role rejected', () => {
  for (const value of ['SuperAdmin','SUPER_ADMIN','Pusat HKBP','PUSAT_HKBP'])
    assert.equal(normalizeRole(value), ROLE_PUSAT)
  for (const value of ['Admin','Huria','HURIA'])
    assert.equal(normalizeRole(value), ROLE_HURIA)
  assert.equal(normalizeUser({ role: 'unknown' }), null)
  assert.equal(normalizeRole(null), null)
})
test('all independent sidebar routes resolve', () => {
  for (const [role, routes, prefix] of [[ROLE_PUSAT, ROUTES_PUSAT, '/pusat'], [ROLE_HURIA, ROUTES_HURIA, '/huria']]) {
    for (const [tab, route] of Object.entries(routes)) {
      const path = rolePath(role, route)
      assert.equal(path, prefix + (route === '/' ? '' : route))
      assert.equal(tabFor(role, path), tab)
    }
  }
})
test('wrong workspace and forbidden menus fall back to own dashboard', () => {
  assert.equal(rolePath(ROLE_HURIA, '/pusat/kelola-wilayah'), '/huria')
  assert.equal(rolePath(ROLE_HURIA, '/kelola-wilayah'), '/huria')
  assert.equal(rolePath(ROLE_PUSAT, '/huria/manajemen'), '/pusat')
  assert.equal(rolePath(ROLE_PUSAT, '/manajemen'), '/pusat')
})
test('legacy drill-down links and new workspace links preserve identity', () => {
  assert.equal(rolePath(ROLE_PUSAT, '/wilayah/huria/H-1'), '/pusat/wilayah/huria/H-1')
  assert.equal(rolePath(ROLE_HURIA, '/huria/wilayah/resort/R-2'), '/huria/wilayah/resort/R-2')
  assert.equal(tabFor(ROLE_HURIA, '/huria/wilayah/distrik/D-1'), 'perbandingan')
})
