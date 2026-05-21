import { useCallback } from 'react'
import { useChatStore } from '../../../store/chatStore'
import { useSessionStore } from '../../../store/sessionStore'
import { api } from '../../../services/api'
import { createSSEStream, pollEvents } from '../../../services/sse'
import { runShellCommandMessage } from './shellCommand'
import { createStreamEventHandler } from './streamEvents'

export function useComposerSubmit() {
  const { input, running, setInput, setRunning, addMessage, setCurReq, setStreaming, setTurnCount } = useChatStore()

  const doSend = useCallback(async () => {
    const text = input.trim()
    if (!text || running) return

    if (await runShellCommandMessage(text, { setInput, setRunning, addMessage })) return

    setInput('')
    setRunning(true)
    setStreaming(true)
    addMessage({ id: '', role: 'user', content: text })
    document.dispatchEvent(new CustomEvent('alaric-toast-undo', { detail: text.slice(0, 50) }))
    addMessage({ id: '', role: 'assistant', content: '', isStreaming: true })

    try {
      const sid = useSessionStore.getState().currentSessionId || ''
      const data: Record<string, unknown> = await api.post('/start', { session_id: sid, message: text })
      const requestId = data.request_id as string
      const sessionId = data.session_id as string
      setCurReq(requestId)

      if (sessionId) {
        useSessionStore.setState((s) => ({
          currentSessionId: sessionId,
          sessions: s.sessions.some((x) => x.id === sessionId)
            ? s.sessions
            : [...s.sessions, { id: sessionId, title: text.slice(0, 30), messageCount: 1, createdAt: new Date().toISOString(), updatedAt: new Date().toISOString() }],
        }))
      }

      const { handleEvent, finalizeOnClose } = createStreamEventHandler({ addMessage, setStreaming, setRunning, setCurReq, setTurnCount })
      const controller = createSSEStream(
        requestId,
        (event: string, data: unknown) => handleEvent(event, (data as Record<string, unknown>) || {}),
        finalizeOnClose,
        () => {
          document.dispatchEvent(new CustomEvent('alaric-toast', { detail: 'SSE 连接失败，已切换到轮询模式' }))
          pollEvents(requestId, handleEvent)
        }
      )
      ;(window as unknown as Record<string, unknown>).__sseController = controller
    } catch (err) {
      const msgs = useChatStore.getState().messages
      const last = msgs[msgs.length - 1]
      if (last?.isStreaming && last?.role === 'assistant') {
        useChatStore.setState({ messages: msgs.slice(0, -1) })
      }
      addMessage({ id: '', role: 'error', content: `请求失败: ${err}`, isError: true })
      setRunning(false)
      setStreaming(false)
      setCurReq(null)
    }
  }, [input, running, addMessage, setInput, setRunning, setStreaming, setCurReq, setTurnCount])

  const abort = useCallback(async () => {
    const { curReq } = useChatStore.getState()
    const ctrl = (window as unknown as Record<string, unknown>).__sseController as AbortController | undefined
    if (ctrl) ctrl.abort()
    if (curReq) {
      await api.post('/abort', { request_id: curReq }).catch(() => {})
    }
    setRunning(false)
    setStreaming(false)
    setCurReq(null)
  }, [setRunning, setStreaming, setCurReq])

  return { doSend, abort }
}
