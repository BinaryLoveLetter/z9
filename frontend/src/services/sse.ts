import { api } from './api'
import { readAuthToken } from '../utils/storage'

// SSE stream helper — creates an EventSource-like stream from fetch
export function createSSEStream(
  requestId: string,
  onEvent: (event: string, data: unknown) => void,
  onDone: () => void,
  onError: (err: Error) => void
): AbortController {
  const token = readAuthToken()
  const controller = new AbortController()

  fetch(`/api/stream?request_id=${requestId}`, {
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
          if (line.startsWith('event: ')) { currentEvent = line.slice(7).trim() }
          else if (line.startsWith('data: ')) { currentData += line.slice(6) }
          else if (line === '') {
            try { onEvent(currentEvent, currentData ? JSON.parse(currentData) : {}) }
            catch { onEvent(currentEvent, currentData || {}) }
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

// Polling fallback — retries with exponential backoff
export function pollEvents(
  requestId: string,
  handler: (event: string, payload: Record<string, unknown>) => void,
  after = 0,
  retryCount = 0
) {
  const MAX_RETRIES = 3
  const timer = setInterval(async () => {
    try {
      const data = await api.get<{ events?: Array<{ event: string; data?: unknown }>; done?: boolean }>(
        `/poll?request_id=${requestId}&after=${after}`
      )
      if (data.events) {
        for (const ev of data.events) { handler(ev.event, (ev.data as Record<string, unknown>) || {}) }
        after += data.events.length
      }
      if (data.done) { clearInterval(timer); handler('done', {}) }
    } catch {
      clearInterval(timer)
      if (retryCount < MAX_RETRIES) {
        const delay = Math.min(1000 * Math.pow(2, retryCount), 8000)
        document.dispatchEvent(new CustomEvent('alaric-toast', {
          detail: `连接中断，${delay / 1000}s 后自动重试 (${retryCount + 1}/${MAX_RETRIES})`
        }))
        setTimeout(() => { pollEvents(requestId, handler, after, retryCount + 1) }, delay)
      } else {
        document.dispatchEvent(new CustomEvent('alaric-toast', { detail: '连接失败，请检查网络后重试' }))
      }
    }
  }, Math.min(300 + retryCount * 200, 1000))
  return timer
}

// Desktop notification helper
export function showDesktopNotification(title: string, body: string) {
  if (!('Notification' in window)) return
  if (Notification.permission === 'granted') {
    new Notification(title, { body, icon: '/favicon.svg' })
  } else if (Notification.permission !== 'denied') {
    Notification.requestPermission().then((p) => {
      if (p === 'granted') new Notification(title, { body, icon: '/favicon.svg' })
    })
  }
}
