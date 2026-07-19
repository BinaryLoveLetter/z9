import { useSessionStore } from '../../../store/sessionStore'
import { api } from '../../../services/api'
import { createSSEStream, createStreamLifecycleHandle, pollEvents, type StreamLifecycleHandle } from '../../../services/sse'
import { t } from '../../../i18n'
import { beginStreamRun, isStreamRunAborted, setCurrentStreamHandle } from '../../../services/streamRegistry'

interface RunComposerRequestOptions {
  message: string
  images?: Array<{ url: string; detail?: 'low' | 'high' | 'auto'; name?: string }>
  onEvent: (event: string, payload: Record<string, unknown>) => void
  onDone: () => void
  onRequestStart: (requestId: string) => void
}

interface RunResumeRequestOptions {
  sessionId: string
  runId: string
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
  const myToken = beginStreamRun()
  const sid = useSessionStore.getState().currentSessionId || ''
  const data: Record<string, unknown> = await api.post('/start', { session_id: sid, message, images })
  await attachRunStream({ data, myToken, title: message, onEvent, onDone, onRequestStart })
}

export async function runResumeRequest({
  sessionId,
  runId,
  onEvent,
  onDone,
  onRequestStart,
}: RunResumeRequestOptions) {
  const myToken = beginStreamRun()
  const data: Record<string, unknown> = await api.post('/session/resume', {
    session_id: sessionId,
    run_id: runId,
    confirm: true,
    mode: 'continue',
  })
  await attachRunStream({ data, myToken, title: t('composer.resumeTitle', { run: runId }), onEvent, onDone, onRequestStart })
}

async function attachRunStream({
  data,
  myToken,
  title,
  onEvent,
  onDone,
  onRequestStart,
}: {
  data: Record<string, unknown>
  myToken: number
  title: string
  onEvent: (event: string, payload: Record<string, unknown>) => void
  onDone: () => void
  onRequestStart: (requestId: string) => void
}) {
  // /start 返回后检查是否在 pending 期间被 abort
  if (isStreamRunAborted(myToken)) {
    const requestId = data.request_id as string
    if (requestId) {
      await api.post('/abort', { request_id: requestId }).catch(() => {})
    }
    return
  }

  const requestId = data.request_id as string
  const sessionId = data.session_id as string
  if (!requestId) throw new Error(t('composer.taskStartFailed'))
  onRequestStart(requestId)

  if (sessionId) {
    useSessionStore.setState((s) => ({
      sessions: s.sessions.some((x) => x.id === sessionId)
        ? s.sessions
        : [...s.sessions, {
          id: sessionId,
          title: title.slice(0, 30),
          modelId: '',
          workingDir: '',
          pinned: false,
          archived: false,
          messageCount: 1,
          lastOpenedAt: new Date().toISOString(),
          createdAt: new Date().toISOString(),
          updatedAt: new Date().toISOString(),
        }],
    }))
    useSessionStore.getState().rememberCurrentSession(sessionId)
  }

  const lifecycleRef: { current?: StreamLifecycleHandle } = {}
  const controller = createSSEStream(
    requestId,
    (event: string, data: unknown) => onEvent(event, (data as Record<string, unknown>) || {}),
    onDone,
    () => {
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('composer.sseFallback') }))
      lifecycleRef.current?.setPoll(pollEvents(requestId, onEvent))
    },
  )
  const streamHandle = createStreamLifecycleHandle(controller)
  lifecycleRef.current = streamHandle
  setCurrentStreamHandle(streamHandle)
}
