// Final workspace uses same-origin /api exclusively. Vite proxies to 8083.
// Do not read legacy VITE_API_URL or pass tokens to arbitrary URLs.
export const FINAL_STAGE = 'S1B-FINAL'
export const HURIA = '/keuangan/huria'
export const PUSAT = '/keuangan/pusat'
export const qs = (path, values) => `${path}?${new URLSearchParams(Object.entries(values).filter(([,v]) => v !== undefined && v !== '')).toString()}`
export class ApiError extends Error {
  constructor(message, status = 0) { super(message); this.name = 'ApiError'; this.status = status }
}
export function assertHealth(h) {
  if (h?.status !== 'ok' || !/^hkbp_pg003_[a-z0-9_]{1,44}$/.test(h.database) || h.version !== 'PG-003' || h.schema !== 'huria-revisi-pg003-1' || h.stage !== FINAL_STAGE) throw new ApiError('Runtime final tidak cocok. Jalankan go run ./cmd/serve-final pada port 8083.', 503)
  return h
}
export function validIdentity(u) {
  return !!(u && typeof u.email === 'string' && u.email && typeof u.nama === 'string' && u.nama && (u.mustChangePassword === undefined || typeof u.mustChangePassword === 'boolean') && ((u.role === 'HURIA' && typeof u.idHuria === 'string' && u.idHuria) || (u.role === 'PUSAT_HKBP' && (u.idHuria === undefined || u.idHuria === ''))))
}
export async function finalRequest(path, {token, body, method = body === undefined ? 'GET' : 'POST', headers = {}, signal, download = false, fetcher = globalThis.fetch} = {}) {
  if (!/^\/(?:health$|auth\/(?:login|me|logout|password)$|keuangan\/(?:hierarchy(?:\?|$)|huria\/|pusat\/))/.test(path) || path.includes('..') || path.includes('\\') || path.includes('#')) throw new ApiError('Path API tidak valid')
  let r
  try {
    r = await fetcher('/api' + path, { method, cache: 'no-store', credentials: 'same-origin', redirect: 'error', signal, headers: {...headers, ...(body === undefined ? {} : {'Content-Type':'application/json'}), ...(token ? {Authorization:`Bearer ${token}`} : {})}, ...(body === undefined ? {} : {body:JSON.stringify(body)}) })
  } catch(e) { if(e.name === 'AbortError') throw e; throw new ApiError('Backend final tidak dapat dihubungi. Periksa port 8083 dan koneksi.') }
  if (!r.ok) {
    let msg = `Permintaan ditolak (${r.status})`
    try { const j = await r.json(); if(typeof j.error === 'string') msg = j.error } catch { /* no HTML/driver detail */ }
    if (r.status === 409 || r.status === 503) msg += '. Muat ulang dan periksa hasil aktual sebelum mengirim ulang.'
    throw new ApiError(msg, r.status)
  }
  if (download) {
    const mime = r.headers.get('content-type') || ''
    if (!/^(text\/csv|application\/vnd\.openxmlformats-officedocument\.spreadsheetml\.sheet)/i.test(mime)) throw new ApiError('Respons bukan file ekspor')
    return {blob: await r.blob(), disposition:r.headers.get('content-disposition') || ''}
  }
  try { return await r.json() } catch { throw new ApiError('Respons API final tidak valid',502) }
}
// A token is provisional until the same identity has been verified by /me.
// Revoke it best-effort on any failed verification, rather than leave an orphan session.
export async function openFinalSession(email, password, fetcher = globalThis.fetch) {
  let candidate
  try {
    assertHealth(await finalRequest('/health', {fetcher}))
    const data = await finalRequest('/auth/login', {body:{email:email.trim(),password},fetcher})
    if (/^[a-f0-9]{64}$/.test(data?.token || '')) candidate = data.token
    if (!candidate || !validIdentity(data?.user)) throw new ApiError('Identitas sesi final tidak valid')
    const profile = await finalRequest('/auth/me', {token:candidate,fetcher})
    if (!validIdentity(profile?.user) || profile.user.email !== data.user.email || profile.user.role !== data.user.role || (profile.user.idHuria || '') !== (data.user.idHuria || '')) throw new ApiError('Profil final tidak konsisten')
    return {token:candidate,user:profile.user}
  } catch (error) {
    if (candidate) try { await finalRequest('/auth/logout',{method:'POST',token:candidate,fetcher}) } catch { /* server unreachable: TTL remains the fallback */ }
    throw error
  }
}
export function downloadName(disposition, fallback) {
  const m = /filename="?([A-Za-z0-9_.-]+)"?(?:;|$)/i.exec(disposition)
  return m?.[1] || fallback
}
export function saveDownload(file, fallback) {
  const url = URL.createObjectURL(file.blob)
  const a = document.createElement('a'); a.href=url; a.download=downloadName(file.disposition,fallback); document.body.append(a); a.click(); a.remove(); setTimeout(()=>URL.revokeObjectURL(url),1000)
}
