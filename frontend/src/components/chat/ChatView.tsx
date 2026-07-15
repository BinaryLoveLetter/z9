import { useRef, useEffect, useState } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useTranslation } from '../../i18n'
import { useSessionStore } from '../../store/sessionStore'
import { useSettingsStore } from '../../store/settingsStore'
import MessageList from './MessageList'
import InputArea from './InputArea'
import TaskLauncher from './TaskLauncher'
import SessionTabs from './SessionTabs'
import ModePreferenceBar from './ModePreferenceBar'
import { ChevronDown } from 'lucide-react'
import { api } from '../../services/api'
import { restoreSessionMessages, type SessionPayload } from './sessionRestore'

export default function ChatView() {
  const { t } = useTranslation()
  const messageCount = useChatStore((s) => s.messages.length)
  const scrollSignature = useChatStore((s) => {
    const last = s.messages[s.messages.length - 1]
    if (!last) return ''
    return `${last.id}:${last.content.length}:${last.thinking?.length || 0}:${last.isStreaming ? 1 : 0}`
  })
  const running = useChatStore((s) => s.running)
  const bottomRef = useRef<HTMLDivElement>(null)
  const containerRef = useRef<HTMLDivElement>(null)
  const scrollFrameRef = useRef<number | null>(null)
  const previousMessageCountRef = useRef(0)
  const [showScrollBtn, setShowScrollBtn] = useState(false)
  const currentSessionId = useSessionStore((s) => s.currentSessionId)
  const workMode = useSettingsStore((s) => s.workMode)
  const openLocalProject = async () => {
    try {
      const d = await api.post<{ path?: string }>('/status', { action: 'pick_folder' })
      if (d.path) location.reload()
    } catch (err) {
      console.warn('[ChatView] pick_folder 失败', err)
    }
  }

  // Load historical messages when switching sessions
  useEffect(() => {
    if (!currentSessionId) return
    api.get<SessionPayload>(`/session?id=${currentSessionId}`)
      .then((data) => {
        const messages = restoreSessionMessages(data)
        if (messages.length > 0) useChatStore.setState({ messages })
      })
      .catch(() => undefined)
  }, [currentSessionId])

  // Auto-scroll to bottom on new messages, but avoid smooth scrolling every stream chunk.
  useEffect(() => {
    const el = containerRef.current
    const bottom = bottomRef.current
    if (!el || !bottom) return

    const countChanged = previousMessageCountRef.current !== messageCount
    previousMessageCountRef.current = messageCount
    const dist = el.scrollHeight - el.scrollTop - el.clientHeight
    if (!countChanged && dist > 160) return

    if (scrollFrameRef.current !== null) cancelAnimationFrame(scrollFrameRef.current)
    scrollFrameRef.current = requestAnimationFrame(() => {
      bottom.scrollIntoView({ behavior: running || !countChanged ? 'auto' : 'smooth' })
      scrollFrameRef.current = null
    })
  }, [messageCount, running, scrollSignature])

  useEffect(() => () => {
    if (scrollFrameRef.current !== null) cancelAnimationFrame(scrollFrameRef.current)
  }, [])

  // Track scroll position to show/hide "scroll to bottom" button
  useEffect(() => {
    const el = containerRef.current
    if (!el) return
    const check = () => {
      const dist = el.scrollHeight - el.scrollTop - el.clientHeight
      setShowScrollBtn(dist > 120)
    }
    el.addEventListener('scroll', check, { passive: true })
    check()
    return () => el.removeEventListener('scroll', check)
  }, [])

  const scrollToBottom = () => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }

  return (
    <main className={`chat-view flex-1 flex flex-col min-w-0 relative ${workMode === 'daily' ? 'collaboration-chat-view' : 'coding-chat-view'}`}>
      <ModePreferenceBar />
      {workMode === 'coding' && <SessionTabs />}
      <div ref={containerRef} className="flex-1 overflow-y-auto" id="messages-container">
        {messageCount === 0 && <TaskLauncher onOpenProject={openLocalProject} />}
        <MessageList />
        <div ref={bottomRef} />
      </div>
      {showScrollBtn && (
        <button
          type="button"
          aria-label={t('chat.scrollToBottom')}
          onClick={scrollToBottom}
          className="absolute bottom-[60px] right-4 z-10 w-8 h-8 rounded-full flex items-center justify-center shadow-lg transition-all hover:scale-110"
          style={{ background: 'var(--accent)', color: '#fff' }}
          title={t('chat.scrollToBottom')}
        >
          <ChevronDown size={16} />
        </button>
      )}
      <InputArea />
    </main>
  )
}
