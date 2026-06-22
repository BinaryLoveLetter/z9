import { api } from './api'
import { fetchWithAuth } from './auth'
import { withTraceHeader } from '../utils/trace'
import { t } from '../i18n'

type StreamEnvelope = { event?: string; data?: unknown }

export interface PollEventsHandle {
  stop: () => void
}

export interface StreamLifecycleHandle {
  abort: () => void
  setPoll: (handle: PollEventsHandle) => void
}

export function createStreamLifecycleHandle(controller: AbortController): StreamLifecycleHandle {
  let pollHandle: PollEventsHandle | null = null
  return {
    abort: () => {
      controller.abort()
      pollHandle?.stop()
      pollHandle = null
    },
    setPoll: (handle) => {
      pollHandle?.stop()
      pollHandle = handle
    },
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return !!value && typeof value === 'object' && !Array.isArray(value)
}

export function normalizeStreamPayload(event: string, payload: unknown): { event: string; payload: Record<string, unknown> } {
  if (isRecord(payload) && 'data' in payload) {
    const envelope = payload as StreamEnvelope
    const normalizedEvent = typeof envelope.event === 'string' && envelope.event ? envelope.event : event
    const data = envelope.data
    if (isRecord(data)) return { event: normalizedEvent, payload: data }
    if (typeof data === 'string') {
      if (normalizedEvent === 'delta') return { event: normalizedEvent, payload: { delta: data, text: data } }
      if (normalizedEvent === 'thinking') return { event: normalizedEvent, payload: { thinking: data, text: data } }
      if (normalizedEvent === 'error') return { event: normalizedEvent, payload: { message: data } }
      if (normalizedEvent === 'content_done' || normalizedEvent === 'done') return { event: normalizedEvent, payload: { content: data, text: data } }
      return { event: normalizedEvent, payload: { data } }
    }
    return { event: normalizedEvent, payload: data == null ? {} : { data } }
  }
  if (isRecord(payload)) return { event, payload }
  return { event, payload: payload == null ? {} : { data: payload } }
}

// SSE stream helper creates an EventSource-like stream from fetch.
export function createSSEStream(
  requestId: string,
  onEvent: (event: string, data: unknown) => void,
  onDone: () => void,
  onError: (err: Error, eventsReceived: number) => void
): AbortController {
  const controller = new AbortController()
  let eventsReceived = 0

  fetchWithAuth(`/api/stream?request_id=${requestId}`, {
    headers: withTraceHeader(),
    signal: controller.signal,
  })
    .then(async (res) => {
      if (!res.ok) {
        const text = await res.text()
        let errMsg = `SSE error: ${res.status}`
        try {
          const data = JSON.parse(text)
          if (data && typeof data === 'object' && typeof data.error === 'string' && data.error) {
            errMsg = data.error
          }
        } catch { /* 非 JSON 格式 */ }
        throw new Error(errMsg)
      }
      const reader = res.body?.getReader()
      if (!reader) throw new Error('No reader')
      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) break
        buffer += decoder.decode(value, { stream: true })
        const lines = buffer.split(/\r?\n/)
        buffer = lines.pop() || ''

        let currentEvent = 'message'
        let currentData = ''

        for (const line of lines) {
          if (line.startsWith('event: ')) { currentEvent = line.slice(7).trim() }
          else if (line.startsWith('data: ')) { currentData += line.slice(6) }
          else if (line === '') {
            let evtName: string
            try {
              const normalized = normalizeStreamPayload(currentEvent, currentData ? JSON.parse(currentData) : {})
              evtName = normalized.event
              onEvent(normalized.event, normalized.payload)
            } catch {
              const normalized = normalizeStreamPayload(currentEvent, currentData || {})
              evtName = normalized.event
              onEvent(normalized.event, normalized.payload)
            }
            if (evtName !== 'done') eventsReceived++
            currentEvent = 'message'
            currentData = ''
          }
        }
      }
      onDone()
    })
    .catch((err) => {
      if (err.name !== 'AbortError') onError(err, eventsReceived)
    })

  return controller
}

// Polling fallback retries with exponential backoff.
export function pollEvents(
  requestId: string,
  handler: (event: string, payload: Record<string, unknown>) => void,
  after = 0,
  retryCount = 0
): PollEventsHandle {
  const MAX_RETRIES = 3
  let stopped = false
  let currentRetry = retryCount
  let intervalTimer: ReturnType<typeof setInterval> | null = null
  let retryTimer: ReturnType<typeof setTimeout> | null = null

  const startPollLoop = () => {
    intervalTimer = setInterval(async () => {
      if (stopped) return
      try {
        const data = await api.get<{ events?: Array<{ event: string; data?: unknown }>; done?: boolean }>(
          `/poll?request_id=${requestId}&after=${after}`
        )
        if (stopped) return
        if (data.events) {
          for (const ev of data.events) {
            const normalized = normalizeStreamPayload(ev.event, ev)
            handler(normalized.event, normalized.payload)
          }
          after += data.events.length
        }
        if (data.done) {
          stopped = true
          if (intervalTimer) clearInterval(intervalTimer)
          handler('done', {})
        }
      } catch {
        if (intervalTimer) clearInterval(intervalTimer)
        if (stopped) return
        if (currentRetry < MAX_RETRIES) {
          const delay = Math.min(1000 * Math.pow(2, currentRetry), 8000)
          currentRetry += 1
          document.dispatchEvent(new CustomEvent('alaric-toast', {
            detail: `${t('sse.reconnectRetry', { seconds: delay / 1000 })} (${currentRetry}/${MAX_RETRIES})`
          }))
          retryTimer = setTimeout(() => {
            if (!stopped) startPollLoop()
          }, delay)
        } else {
          stopped = true
          const message = t('sse.reconnectFailed')
          document.dispatchEvent(new CustomEvent('alaric-toast', { detail: message }))
          handler('error', { message })
        }
      }
    }, Math.min(300 + currentRetry * 200, 1000))
  }

  startPollLoop()
  return {
    stop: () => {
      stopped = true
      if (intervalTimer) clearInterval(intervalTimer)
      if (retryTimer) clearTimeout(retryTimer)
    },
  }
}

// Desktop notification helper.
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
