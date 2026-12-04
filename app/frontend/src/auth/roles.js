// Canonical role codes; aliases are only for compatibility with legacy accounts.
export const ROLE_PUSAT = 'PUSAT_HKBP'
export const ROLE_HURIA = 'HURIA'

export function normalizeRole(value) {
  switch (String(value ?? '').trim().toUpperCase()) {
    case 'PUSAT_HKBP':
    case 'PUSAT HKBP':
    case 'SUPERADMIN':
    case 'SUPER_ADMIN':
      return ROLE_PUSAT
    case 'HURIA':
    case 'ADMIN':
      return ROLE_HURIA
    default:
      return null
  }
}

export function normalizeUser(user) {
  const role = normalizeRole(user?.role)
  return role ? { ...user, role } : null
}
