const API_BASE = '/api'

async function request<T = unknown>(
  method: string,
  path: string,
  body?: unknown
): Promise<T> {
  const token = localStorage.getItem('alaric_token') || ''
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
  }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }
  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  })
  if (!res.ok) {
    const text = await res.text()
    try { document.dispatchEvent(new CustomEvent("alaric-toast", { detail: "API error: "+String(res.status) })) } catch {}
		throw new Error(text || `HTTP ${res.status}`)
  }
  const contentType = res.headers.get('content-type')
  if (contentType?.includes('application/json')) {
    return res.json()
  }
  return { content: await res.text() } as T
}

export const api = {
  get: <T = unknown>(path: string) => request<T>('GET', path),
  post: <T = unknown>(path: string, body?: unknown) => request<T>('POST', path, body),
  postForm: async (path: string, body: Record<string, string>) => {
    const token = localStorage.getItem('alaric_token') || ''
    const fd = new FormData()
    Object.entries(body).forEach(([k, v]) => fd.append(k, v))
    const res = await fetch(`${API_BASE}${path}`, {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: fd,
    })
    return res.json()
  },
}

// SSE stream helper
export function createSSEStream(
  requestId: string,
  onEvent: (event: string, data: unknown) => void,
  onDone: () => void,
  onError: (err: Error) => void
): AbortController {
  const token = localStorage.getItem('alaric_token') || ''
  const controller = new AbortController()

  fetch(`${API_BASE}/stream?request_id=${requestId}`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
    signal: controller.signal,
  })
    .then(async (res) => {
      if (!res.ok) throw new Error(`SSE error: ${res.status}`)
      const reader = res.body?.getReader()
      if (!reader) throw new Error('No reader')
      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) break
        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split('\n')
        buffer = lines.pop() || ''

        let currentEvent = 'message'
        let currentData = ''

        for (const line of lines) {
          if (line.startsWith('event: ')) {
            currentEvent = line.slice(7).trim()
          } else if (line.startsWith('data: ')) {
            currentData += line.slice(6)
          } else if (line === '') {
            try {
              const parsed = currentData ? JSON.parse(currentData) : {}
              onEvent(currentEvent, parsed)
            } catch {
              onEvent(currentEvent, currentData || {})
            }
            currentEvent = 'message'
            currentData = ''
          }
        }
      }
      onDone()
    })
    .catch((err) => {
      if (err.name !== 'AbortError') onError(err)
    })

  return controller
}
