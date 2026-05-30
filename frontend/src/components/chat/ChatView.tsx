import { useRef, useEffect, useState } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useTranslation } from '../../i18n'
import { useSessionStore } from '../../store/sessionStore'
import MessageList from './MessageList'
import InputArea from './InputArea'
import TaskLauncher from './TaskLauncher'
import SessionTabs from './SessionTabs'
import { ChevronDown, FolderOpen } from 'lucide-react'
import { api } from '../../services/api'
import { parseJSON } from '../../utils/storage'

export default function ChatView() {
  const { t } = useTranslation()
  const messages = useChatStore((s) => s.messages)
  const running = useChatStore((s) => s.running)
  const bottomRef = useRef<HTMLDivElement>(null)
  const containerRef = useRef<HTMLDivElement>(null)
  const [showScrollBtn, setShowScrollBtn] = useState(false)
  const currentSessionId = useSessionStore((s) => s.currentSessionId)

  // Load historical messages when switching sessions
  useEffect(() => {
    if (!currentSessionId) return
    api.get<{ messages?: Array<{ id: string; role: string; content: string; images?: Array<{ url: string; detail?: string }>; tool_name?: string; tool_input?: string; is_error?: boolean; created_at: number }> }>(`/session?id=${currentSessionId}`)
      .then((data) => {
        if (data.messages && data.messages.length > 0) {
          useChatStore.setState({ messages: data.messages.map((m) => ({
            id: m.id,
            role: (m.role === 'tool_result' ? 'tool_result' : m.role === 'tool' ? 'tool' : m.role) as 'user'|'assistant'|'tool'|'system'|'tool_result',
            content: m.content || '',
            images: m.images?.map((img) => ({ url: img.url, detail: img.detail === 'low' || img.detail === 'high' ? img.detail : 'auto' })),
            toolName: m.tool_name,
            toolInput: m.tool_input ? parseJSON<Record<string, unknown> | undefined>(m.tool_input, undefined) : undefined,
            isError: m.is_error,
            timestamp: m.created_at * 1000,
          })) })
        }
      })
      .catch(() => undefined)
  }, [currentSessionId])

  // Auto-scroll to bottom on new messages
  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages, running])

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
    <main className="flex-1 flex flex-col min-w-0 relative" style={{ background: 'var(--bg)' }}>
      <SessionTabs />
      <div ref={containerRef} className="flex-1 overflow-y-auto" id="messages-container">
        {/* Open project button — bottom-left corner of chat */}
        {messages.length === 0 && (
          <button onClick={async () => { try { const d = await api.post<{ path?: string }>('/status', { action: 'pick_folder' }); if (d.path) location.reload() } catch { /* ignore */ } }}
            className="absolute bottom-24 left-4 flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs transition-colors hover:opacity-80 z-10"
            style={{ background: 'var(--bg3)', color: 'var(--text2)', border: '1px solid var(--border)' }}>
            <FolderOpen size={13} /> {t('chat.openLocalProject')}
          </button>
        )}
        {messages.length === 0 && <TaskLauncher />}
        <MessageList />
        <div ref={bottomRef} />
      </div>
      {showScrollBtn && (
        <button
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
