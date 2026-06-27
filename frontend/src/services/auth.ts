export async function fetchWithAuth(input: RequestInfo | URL, init: RequestInit = {}): Promise<Response> {
  const res = await fetch(input, { ...init, credentials: 'same-origin' })
  if (res.status === 401) {
    document.dispatchEvent(new CustomEvent('alaric-auth-logout'))
  }
  return res
}

export async function loginAuthSession(token: string): Promise<boolean> {
	const trimmed = token.trim()
	if (!trimmed) return false
	const res = await fetch('/api/auth/session', {
    method: 'POST',
    headers: { Authorization: `Bearer ${trimmed}` },
    credentials: 'same-origin',
  })
  if (!res.ok) return false
	const data = await res.json().catch(() => null) as { cookie?: boolean } | null
	return data?.cookie === true
}

export async function checkAuthSession(): Promise<boolean> {
	const res = await fetch('/api/auth/session', { credentials: 'same-origin' })
	return res.ok
}

export async function logoutAuthSession(): Promise<void> {
	await fetch('/api/auth/logout', { method: 'POST', credentials: 'same-origin' }).catch(() => {})
}
