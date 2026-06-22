import { useSessionStore } from '../../../store/sessionStore'
import { api } from '../../../services/api'
import { createSSEStream, createStreamLifecycleHandle, pollEvents, type StreamLifecycleHandle } from '../../../services/sse'
import { t } from '../../../i18n'

// 模块级 stream handle 管理，替代 window.__alaricStreamHandle 全局单例。
// 解决两个问题：
// 1. /start pending 期间的 abort 竞态：curReq 还没设置，无法定位新请求；
//    用 token 机制标记 pending 期间的 abort，待 /start 返回后补发 /abort。
// 2. composer 与 GitHub review task 共用全局变量导致的互相覆盖：
//    统一用模块级 currentHandle 管理，互斥场景下不会冲突。
let currentHandle: StreamLifecycleHandle | undefined
let currentRunToken = 0
let abortedToken = 0

/**
 * 中止当前进行中的 SSE 流。
 * 若 /start 仍在 pending，会标记当前 token 为已中止，
 * 待 /start 返回后由 runComposerRequest / startTask 补发 /abort。
 */
export function abortCurrentStream() {
  abortedToken = currentRunToken
  currentHandle?.abort()
}

/**
 * 开始一个新的流运行，返回唯一的 token。
 * 供 runComposerRequest 和 useGitHubReviewTasks.startTask 在调用 /start 前使用。
 */
export function beginStreamRun(): number {
  return ++currentRunToken
}

/** 检查指定 token 的运行是否已被中止。 */
export function isStreamRunAborted(token: number): boolean {
  return abortedToken === token
}

/** 设置当前 stream handle（流建立成功后调用）。 */
export function setCurrentStreamHandle(handle: StreamLifecycleHandle | undefined) {
  currentHandle = handle
}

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
  const myToken = beginStreamRun()
  const sid = useSessionStore.getState().currentSessionId || ''
  const data: Record<string, unknown> = await api.post('/start', { session_id: sid, message, images })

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
        : [...s.sessions, { id: sessionId, title: message.slice(0, 30), modelId: '', messageCount: 1, createdAt: new Date().toISOString(), updatedAt: new Date().toISOString() }],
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
