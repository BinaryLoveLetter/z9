import { useSessionStore } from '../../../store/sessionStore'
import { api } from '../../../services/api'
import { createSSEStream, pollEvents } from '../../../services/sse'

interface RunComposerRequestOptions {
  message: string
  images?: Array<{ url: string; detail?: 'low' | 'high' | 'auto'; name?: string }>
  onEvent: (event: string, payload: Record<string, unknown>) => void
  onDone: () => void
  onRequestStart: (requestId: string) => void
}

export async function runComposerRequest({
  message,
  images,
  onEvent,
  onDone,
  onRequestStart,
}: RunComposerRequestOptions) {
  const sid = useSessionStore.getState().currentSessionId || ''
  const data: Record<string, unknown> = await api.post('/start', { session_id: sid, message, images })
  const requestId = data.request_id as string
  const sessionId = data.session_id as string
  if (!requestId) throw new Error('任务启动失败：缺少 request_id')
  onRequestStart(requestId)

  if (sessionId) {
    useSessionStore.setState((s) => ({
      sessions: s.sessions.some((x) => x.id === sessionId)
        ? s.sessions
        : [...s.sessions, { id: sessionId, title: message.slice(0, 30), modelId: '', messageCount: 1, createdAt: new Date().toISOString(), updatedAt: new Date().toISOString() }],
    }))
    useSessionStore.getState().rememberCurrentSession(sessionId)
  }

  const controller = createSSEStream(
    requestId,
    (event: string, data: unknown) => onEvent(event, (data as Record<string, unknown>) || {}),
    onDone,
    () => {
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: 'SSE 连接失败，已切换到轮询模式' }))
      pollEvents(requestId, onEvent)
    },
  )
  ;(window as unknown as Record<string, unknown>).__sseController = controller
}
