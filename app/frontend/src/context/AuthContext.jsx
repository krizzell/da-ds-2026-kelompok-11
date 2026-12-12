import { createContext, useContext, useState, useEffect } from 'react'
import { loginApi, getMeApi, logoutApi } from '../api/authApi'
import { normalizeUser, ROLE_PUSAT, ROLE_HURIA } from '../auth/roles'

const AuthContext = createContext(null)

function cachedUser() {
  try {
    if (!localStorage.getItem('hkbp_token')) return null
    return normalizeUser(JSON.parse(localStorage.getItem('hkbp_user') || 'null'))
  } catch {
    return null
  }
}

export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(cachedUser)
  const [token, setToken] = useState(() => localStorage.getItem('hkbp_token') || null)
  const [checkingSession, setCheckingSession] = useState(() => !!localStorage.getItem('hkbp_token'))
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)

  useEffect(() => {
    if (!token) return
    let cancelled = false
    getMeApi()
      .then((data) => {
        if (cancelled) return
        const current = normalizeUser(data?.user)
        if (!current) throw new Error('Role akun tidak dikenal')
        setUser(current)
        localStorage.setItem('hkbp_user', JSON.stringify(current))
      })
      .catch(() => {
        if (cancelled) return
        setUser(null)
        setToken(null)
        localStorage.removeItem('hkbp_user')
        localStorage.removeItem('hkbp_token')
      })
      .finally(() => { if (!cancelled) setCheckingSession(false) })
    return () => { cancelled = true }
  }, [token])

  const login = async (email, password) => {
    setLoading(true)
    setError(null)
    try {
      const data = await loginApi(email, password)
      const current = normalizeUser(data?.user)
      if (!current || !data?.token) throw new Error('Role atau token akun tidak valid')
      localStorage.setItem('hkbp_user', JSON.stringify(current))
      localStorage.setItem('hkbp_token', data.token)
      setCheckingSession(false)
      setUser(current)
      setToken(data.token)
      return current
    } catch (err) {
      const msg = err.response?.data?.error || err.message || 'Email atau password salah'
      setError(msg)
      throw new Error(msg)
    } finally {
      setLoading(false)
    }
  }

  const logout = async () => {
    try { await logoutApi() } catch { /* Clear local session even if server is unreachable. */ }
    setUser(null)
    setToken(null)
    setCheckingSession(false)
    setError(null)
    localStorage.removeItem('hkbp_user')
    localStorage.removeItem('hkbp_token')
  }

  const isPusat = user?.role === ROLE_PUSAT
  const isHuria = user?.role === ROLE_HURIA
  const value = {
    user, token, loading, error, login, logout, checkingSession,
    isAuthenticated: !!token && (isPusat || isHuria),
    isPusat, isHuria,
    huriaScope: {
      idHuria: user?.idHuria || '',
      namaHuria: user?.namaHuria || '',
      namaResort: user?.namaResort || '',
      namaDistrik: user?.namaDistrik || '',
    },
  }
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export const useAuth = () => {
  const context = useContext(AuthContext)
  if (!context) throw new Error('useAuth must be used within an AuthProvider')
  return context
}
