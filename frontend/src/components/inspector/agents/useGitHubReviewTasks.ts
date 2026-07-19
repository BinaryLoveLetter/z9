import { useCallback, useEffect, useState } from 'react'
import { api } from '../../../services/api'
import { createSSEStream, createStreamLifecycleHandle, pollEvents, type StreamLifecycleHandle } from '../../../services/sse'
import { useChatStore } from '../../../store/chatStore'
import { useSessionStore } from '../../../store/sessionStore'
import { useTranslation } from '../../../i18n'
import { createStreamEventHandler } from '../../chat/composer/streamEvents'
import { template } from '../../../utils/template'
import { beginStreamRun, isStreamRunAborted, setCurrentStreamHandle } from '../../../services/streamRegistry'

export interface GitHubReviewTask {
  id: string
  title: string
  prompt: string
  path?: string
  line?: number
  comment: string
  author?: string
  url?: string
  source: string
}

interface GitHubReviewComments {
  state: string
  message: string
  pr_number?: number
  pr_url?: string
  total: number
  tasks: GitHubReviewTask[]
}

interface GitHubReviewCommentsResponse {
  review_comments?: GitHubReviewComments
}

interface StartCommentTaskResponse {
  ok?: boolean
  request_id?: string
  session_id?: string
  run_id?: string
  remote_write?: boolean
}

function commentPreview(task: GitHubReviewTask, label: string) {
  const location = task.path ? `${task.path}${task.line ? `:${task.line}` : ''}` : 'PR review'
  const author = task.author ? ` @${task.author}` : ''
  return template(label, { author, location, comment: task.comment })
}

export function useGitHubReviewTasks() {
  const { t } = useTranslation()
  const [comments, setComments] = useState<GitHubReviewComments | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [startingId, setStartingId] = useState('')
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const running = useChatStore((s) => s.running)

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await api.get<GitHubReviewCommentsResponse>('/github/comments')
      setComments(data.review_comments || null)
    } catch (err) {
      setError(err instanceof Error ? err.message : t('agents.loadCommentsFailed'))
    } finally {
      setLoading(false)
    }
  }, [t])

  useEffect(() => {
    const timer = setTimeout(() => { void load() }, 0)
    return () => clearTimeout(timer)
  }, [load])

  const startTask = useCallback(async (task: GitHubReviewTask) => {
    if (useChatStore.getState().running) {
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('agents.taskRunning') }))
      return
    }
    setStartingId(task.id)
    const chat = useChatStore.getState()
    chat.setRunning(true)
    chat.setStreaming(true)
    chat.addMessage({ id: '', role: 'user', content: commentPreview(task, t('agents.commentPreview')) })
    chat.addMessage({ id: '', role: 'assistant', content: '', isStreaming: true })
    try {
      const myToken = beginStreamRun()
      const resp = await api.post<StartCommentTaskResponse>('/github/comment/start', {
        session_id: sid,
        task,
      })
      const requestId = String(resp.request_id || '')
      if (isStreamRunAborted(myToken)) {
        if (requestId) {
          await api.post('/abort', { request_id: requestId }).catch(() => {})
        }
        useChatStore.getState().setRunning(false)
        useChatStore.getState().setStreaming(false)
        return
      }
      const sessionId = String(resp.session_id || '')
      if (!requestId) throw new Error(t('agents.missingRequestId'))
      if (sessionId) {
        useSessionStore.setState((state) => ({
          sessions: state.sessions.some((item) => item.id === sessionId)
            ? state.sessions
            : [...state.sessions, {
                id: sessionId,
                title: task.title.slice(0, 30) || t('agents.reviewCommentTask'),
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
      const nextChat = useChatStore.getState()
      const { handleEvent, finalizeOnClose } = createStreamEventHandler({
        addMessage: nextChat.addMessage,
        setStreaming: nextChat.setStreaming,
        setRunning: nextChat.setRunning,
        setCurReq: nextChat.setCurReq,
        setTurnCount: nextChat.setTurnCount,
      })
      nextChat.setCurReq(requestId)
      const lifecycleRef: { current?: StreamLifecycleHandle } = {}
      const controller = createSSEStream(
        requestId,
        (event, data) => handleEvent(event, (data as Record<string, unknown>) || {}),
        finalizeOnClose,
        (_err, eventsReceived) => {
          document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('agents.sseFallback') }))
          lifecycleRef.current?.setPoll(pollEvents(requestId, handleEvent, eventsReceived))
        },
      )
      const streamHandle = createStreamLifecycleHandle(controller)
      lifecycleRef.current = streamHandle
      setCurrentStreamHandle(streamHandle)
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('agents.startedLocalTask') }))
    } catch (err) {
      const msgs = useChatStore.getState().messages
      const last = msgs[msgs.length - 1]
      if (last?.isStreaming && last.role === 'assistant') {
        useChatStore.setState({ messages: msgs.slice(0, -1) })
      }
      useChatStore.getState().addMessage({
        id: '',
        role: 'error',
        content: err instanceof Error ? err.message : t('agents.taskStartFailed'),
        isError: true,
      })
      useChatStore.getState().setRunning(false)
      useChatStore.getState().setStreaming(false)
      useChatStore.getState().setCurReq(null)
    } finally {
      setStartingId('')
    }
  }, [sid, t])

  return {
    comments,
    loading,
    error,
    startingId,
    running,
    load,
    startTask,
  }
}

