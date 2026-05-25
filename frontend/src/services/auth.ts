import { clearLegacyAuthToken, readAuthToken, syncAuthCookie } from '../utils/storage'

export async function ensureAuthCookie(): Promise<void> {
  await syncAuthCookie()
}

export async function fetchWithAuth(input: RequestInfo | URL, init: RequestInit = {}): Promise<Response> {
  const first = await fetch(input, { ...init, credentials: 'same-origin' })
  if (first.status !== 401) return first

  const token = readAuthToken()
  if (!token) return first

  await syncAuthCookie()
  const headers = new Headers(init.headers)
  headers.set('Authorization', `Bearer ${token}`)
  return fetch(input, { ...init, headers, credentials: 'same-origin' })
}

export async function logoutAuthSession(): Promise<void> {
  clearLegacyAuthToken()
  await fetch('/api/auth/logout', { method: 'POST', credentials: 'same-origin' }).catch(() => {})
}
