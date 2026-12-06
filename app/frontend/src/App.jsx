import { AuthProvider, useAuth } from './context/AuthContext'
import { LoginPage } from './pages/LoginPage'
import PusatTransisiLayout from './layouts/PusatTransisiLayout'
import HuriaLayout from './layouts/HuriaLayout'
import { Loader2 } from 'lucide-react'

function Workspace() {
  const { checkingSession, isAuthenticated, isPusat, isHuria, user, logout } = useAuth()
  if (checkingSession) {
    return <div className="min-h-screen flex items-center justify-center gap-3 text-muted">
      <Loader2 className="w-6 h-6 animate-spin" /> Memeriksa sesi pengguna...
    </div>
  }
  if (!isAuthenticated) return <LoginPage />
  if (isPusat) return <PusatTransisiLayout key={`pusat:${user.email}`} />
  if (isHuria && user?.idHuria) return <HuriaLayout key={`huria:${user.email}:${user.idHuria}`} />
  return <main className="min-h-screen flex flex-col items-center justify-center gap-4">
    <p>Akun tidak memiliki role atau identitas Huria yang valid. Hubungi Pusat HKBP.</p>
    <button className="bg-primary text-white rounded-lg px-4 py-2" onClick={logout}>Keluar</button>
  </main>
}
export default function App() {
  return <AuthProvider><Workspace /></AuthProvider>
}
