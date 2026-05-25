const AUTH_TOKEN_KEY = 'alaric_token'

export function readString(key: string, fallback = ''): string {
  try {
    return localStorage.getItem(key) ?? fallback
  } catch {
    return fallback
  }
}

export function writeString(key: string, value: string): void {
  try {
    localStorage.setItem(key, value)
  } catch {
    // Ignore storage quota or privacy-mode failures.
  }
}

export function readJSON<T>(key: string, fallback: T): T {
  try {
    const raw = localStorage.getItem(key)
    return raw ? parseJSON<T>(raw, fallback) : fallback
  } catch {
    return fallback
  }
}

export function readJSONArray<T>(key: string): T[] {
  const value = readJSON<unknown>(key, [])
  return Array.isArray(value) ? value as T[] : []
}

export function writeJSON<T>(key: string, value: T): void {
  try {
    localStorage.setItem(key, JSON.stringify(value))
  } catch {
    // Ignore storage quota or privacy-mode failures.
  }
}

export function readAuthToken(): string {
  try {
    const current = sessionStorage.getItem(AUTH_TOKEN_KEY)
    if (current) return current
    const legacy = localStorage.getItem(AUTH_TOKEN_KEY)
    if (legacy) {
      sessionStorage.setItem(AUTH_TOKEN_KEY, legacy)
      localStorage.removeItem(AUTH_TOKEN_KEY)
      return legacy
    }
  } catch {
    return ''
  }
  return ''
}

export async function syncAuthCookie(): Promise<void> {
  const token = readAuthToken()
  if (!token) return
  try {
    const res = await fetch('/api/auth/session', {
      method: 'POST',
      headers: { Authorization: `Bearer ${token}` },
      credentials: 'same-origin',
    })
    if (!res.ok) return
    const data = await res.json().catch(() => null) as { cookie?: boolean } | null
    if (data?.cookie === true) clearLegacyAuthToken()
  } catch {
    // Header auth remains available as a compatibility fallback.
  }
}

export function clearLegacyAuthToken(): void {
  try {
    sessionStorage.removeItem(AUTH_TOKEN_KEY)
    localStorage.removeItem(AUTH_TOKEN_KEY)
  } catch {
    // Ignore storage access errors.
  }
}

export function parseJSON<T>(raw: string, fallback: T): T {
  try {
    return JSON.parse(raw) as T
  } catch {
    return fallback
  }
}
