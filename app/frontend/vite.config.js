import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { readFileSync, existsSync } from 'node:fs'

export default defineConfig(({mode}) => {
  const env = loadEnv(mode, process.cwd(), 'HKBP_')
  const backendEnv = new URL('../backend/.env.keuangan.final', import.meta.url)
  const port = existsSync(backendEnv) && readFileSync(backendEnv, 'utf8').match(/^HKBP_BACKEND_PORT=(\d+)\s*$/m)?.[1] || 8083
  const proxy = {'/api': 'http://127.0.0.1:' + port}
  return {
    plugins: [react(), tailwindcss()],
    server: {host: '127.0.0.1', port: Number(env.HKBP_FRONTEND_PORT || 5174), strictPort: true, proxy},
    preview: {host: '127.0.0.1', port: 4173, strictPort: true, proxy}
  }
})
