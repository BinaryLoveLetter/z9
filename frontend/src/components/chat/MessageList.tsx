import { useChatStore } from '../../store/chatStore'
import type { ChatMessage } from '../../store/chatStore'
import { t as translate, useTranslation } from '../../i18n'
import { Bot, User, AlertCircle, Copy, RefreshCw, Search, X, FileText } from 'lucide-react'
import ThinkingBlock from '../common/ThinkingBlock'
import MascotAvatar from '../common/MascotAvatar'
import MessageContextMenu from './MessageContextMenu'
import { useSettingsStore } from '../../store/settingsStore'
import { lazy, memo, Suspense, useState, useEffect, useRef, useCallback, useMemo } from 'react'
import { onPageVisible, shouldRunForegroundRefresh } from '../../utils/visibility'
import TaskRunCard from './TaskRunCard'
import { buildConversationItems } from './runPresentation'

const MAX_VISIBLE = 200
const LOAD_STEP = 100
const MarkdownRenderer = lazy(() => import('../common/Markdown'))

export default function MessageList() {
  const { t } = useTranslation()
  const messages = useChatStore((s) => s.messages)
  const count = messages.length
  const [visibleState, setVisibleState] = useState({ firstMsgId: '', count: MAX_VISIBLE })
  const sentinelRef = useRef<HTMLDivElement>(null)
  const [searchQuery, setSearchQuery] = useState('')
  const [searchOpen, setSearchOpen] = useState(false)
  const [relativeTimeTick, setRelativeTimeTick] = useState(0)
  const running = useChatStore((s) => s.running)
  const workMode = useSettingsStore((s) => s.workMode)

  // Unified timer for all messages (refresh relative timestamps)
  useEffect(() => {
    const refresh = () => setRelativeTimeTick((t) => t + 1)
    const timer = setInterval(() => {
      if (shouldRunForegroundRefresh()) refresh()
    }, 30000)
    const cleanupVisible = onPageVisible(refresh)
    return () => {
      clearInterval(timer)
      cleanupVisible()
    }
  }, [])

  // Update page title only when message count changes
  useEffect(() => {
    document.title = count > 0 ? `Alaric · ${t('message.pageTitle', { count })}` : 'Alaric'
  }, [count, t])

  const firstMsgId = messages.length > 0 ? messages[0].id : ''
  const visibleCount = visibleState.firstMsgId === firstMsgId ? visibleState.count : MAX_VISIBLE

  // IntersectionObserver: load more when sentinel is visible
  const loadMore = useCallback(() => {
    setVisibleState((prev) => {
      const current = prev.firstMsgId === firstMsgId ? prev.count : MAX_VISIBLE
      return { firstMsgId, count: Math.min(current + LOAD_STEP, messages.length) }
    })
  }, [firstMsgId, messages.length])

  useEffect(() => {
    const sentinel = sentinelRef.current
    if (!sentinel || messages.length <= visibleCount) return
    const observer = new IntersectionObserver(([entry]) => {
      if (entry.isIntersecting) loadMore()
    }, { threshold: 0.1 })
    observer.observe(sentinel)
    return () => observer.disconnect()
  }, [visibleCount, messages.length, loadMore])

  const { hasMore, visible } = useMemo(() => {
    const more = messages.length > visibleCount
    const baseVisible = more ? messages.slice(messages.length - visibleCount) : messages
    const normalizedQuery = searchQuery.toLowerCase()
    const filtered = normalizedQuery
      ? baseVisible.filter((msg) => msg.content?.toLowerCase().includes(normalizedQuery))
      : baseVisible
    return { hasMore: more, visible: filtered }
  }, [messages, searchQuery, visibleCount])
  const conversationItems = useMemo(() => buildConversationItems(visible), [visible])
  const latestRunItemId = useMemo(() => [...conversationItems].reverse().find((item) => item.type === 'run')?.id, [conversationItems])

  return (
    <div className={`message-list mx-auto max-w-3xl space-y-5 px-4 pb-8 pt-4 ${workMode === 'daily' ? 'collaboration-message-list' : 'coding-message-list'}`}>
      {count > 5 && (
        <div className="flex items-center justify-end gap-1">
          {searchOpen && (
            <div className="flex items-center gap-1 px-2 py-1 rounded" style={{ background: 'var(--bg3)' }}>
              <input
                className="bg-transparent border-none outline-none text-xs w-40"
                style={{ color: 'var(--text)' }}
                aria-label={t('message.search')}
                placeholder={t('message.searchPlaceholder')}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                autoFocus
              />
              {searchQuery && (
                <button
                  type="button"
                  aria-label={t('message.clearSearch')}
                  title={t('message.clearSearch')}
                  onClick={() => setSearchQuery('')}
                  className="shrink-0"
                  style={{ color: 'var(--text2)' }}
                >
                  <X size={10} />
                </button>
              )}
            </div>
          )}
          <button
            type="button"
            aria-label={t('message.search')}
            aria-expanded={searchOpen}
            onClick={() => { setSearchOpen((v) => !v); if (searchOpen) setSearchQuery('') }}
            className="p-1 rounded transition-colors hover:bg-[var(--bg3)]"
            style={{ color: searchOpen ? 'var(--accent)' : 'var(--text2)' }}
            title={t('message.search')}
          >
            <Search size={12} />
          </button>
        </div>
      )}
      {searchQuery && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>
          {t('message.searchResults', { count: visible.length })}
        </div>
      )}
      {hasMore && !searchQuery && (
        <div ref={sentinelRef} className="w-full text-center text-xs py-1" style={{ color: 'var(--text2)' }}>
          {t('message.loadMore', { count: messages.length - visibleCount })}
        </div>
      )}
      {conversationItems.map((item) => item.type === 'run' ? (
        <TaskRunCard
          key={item.id}
          messages={item.messages}
          taskTitle={item.taskTitle}
          running={running && item.id === latestRunItemId}
        />
      ) : (
        <MessageBlock key={item.id} msg={item.message} relativeTimeTick={relativeTimeTick} />
      ))}
    </div>
  )
}

function formatTime(ts: number): string {
  const diff = Date.now() - ts
  const sec = Math.floor(diff / 1000)
  if (sec < 60) return translate('message.timeJustNow')
  const min = Math.floor(sec / 60)
  if (min < 60) return translate('message.timeMinutesAgo', { n: min })
  const hour = Math.floor(min / 60)
  if (hour < 24) return translate('message.timeHoursAgo', { n: hour })
  return new Date(ts).toLocaleDateString()
}

const MessageBlock = memo(function MessageBlock({ msg }: { msg: ChatMessage; relativeTimeTick: number }) {
  const { t } = useTranslation()
  const workMode = useSettingsStore((s) => s.workMode)
  const openWorkbenchPanel = useSettingsStore((s) => s.openWorkbenchPanel)
  const [ctxMenu, setCtxMenu] = useState<{ x: number; y: number } | null>(null)

  const onContextMenu = useCallback((e: React.MouseEvent) => {
    if (!useSettingsStore.getState().contextMenuEnabled) return
    e.preventDefault()
    setCtxMenu({ x: e.clientX, y: e.clientY })
  }, [])

  const openAction = useCallback((tab: string) => {
    openWorkbenchPanel(tab)
    if (tab === 'diagnostics') {
      window.setTimeout(() => {
        window.dispatchEvent(new CustomEvent('alaric-refresh-health'))
      }, 0)
    }
  }, [openWorkbenchPanel])

  const closeContextMenu = useCallback(() => setCtxMenu(null), [])

  const isUser = msg.role === 'user'
  const isError = msg.role === 'error'
  const isAssistant = msg.role === 'assistant'

  return (
    <div className={`message-block flex gap-3 animate-fade-in group ${isUser ? 'message-block-user flex-row-reverse' : isAssistant ? 'message-block-assistant' : 'message-block-error'} ${workMode === 'daily' ? 'is-collaboration' : ''}`}
      onContextMenu={onContextMenu}>
      {/* Avatar */}
      <div className="message-avatar shrink-0 mt-0.5">
        {isUser ? (
          <div className="w-7 h-7 rounded-full flex items-center justify-center" style={{ background: 'var(--accent)' }}>
            <User size={14} color="#fff" />
          </div>
        ) : isAssistant && msg.isStreaming ? (
          <div style={{ width: 26, height: 26 }}><MascotAvatar active size={26} /></div>
        ) : (
          <div className="w-7 h-7 rounded-full flex items-center justify-center"
            style={{ background: isError ? 'var(--red)' : 'var(--purple)' }}>
            {isError ? <AlertCircle size={14} color="#fff" /> : <Bot size={14} color="#fff" />}
          </div>
        )}
      </div>
      <div className={`message-body min-w-0 ${isUser ? 'max-w-[75%]' : 'flex-1 max-w-[85%]'}`}>
        {/* Role label */}
        <div className="flex items-center gap-2 mb-0.5">
          <span className="text-xs font-semibold" style={{ color: isUser ? 'var(--accent)' : isError ? 'var(--red)' : 'var(--text2)' }}>
            {isUser ? t('chat.you') : isError ? t('chat.error') : t('chat.agent')}
          </span>
          {msg.timestamp && <span className="text-xs" style={{ color: 'var(--text2)', opacity: 0.4, fontSize: '10px' }}>{formatTime(msg.timestamp)}</span>}
          {msg.turnNumber && <span className="text-xs" style={{ color: 'var(--text2)', opacity: 0.4, fontSize: '10px' }}>· {t('message.turn', 'Turn')} {msg.turnNumber}</span>}
        </div>
        {/* Content */}
        <div className={`text-sm leading-relaxed ${isUser ? 'rounded-2xl rounded-tr-md px-4 py-2.5' : 'py-0.5'}`}
          style={isUser ? { background: 'var(--bg3)', color: 'var(--text)' } : {}}>
          {isUser ? (
            <div className="space-y-2">
              <p className="whitespace-pre-wrap">{msg.content}</p>
              {msg.images?.length ? (
                <div className="flex flex-wrap gap-2">
                  {msg.images.map((img, idx) => (
                    <img
                      key={`${img.url}-${idx}`}
                      src={img.url}
                      alt={img.name || `attachment-${idx + 1}`}
                      className="max-h-40 max-w-full rounded border"
                      style={{ borderColor: 'var(--border)', background: 'var(--bg)' }}
                    />
                  ))}
                </div>
              ) : null}
            </div>
          ) : (
            <>
              {isAssistant && workMode === 'daily' && !msg.isStreaming && msg.content && (
                <div className="collaboration-result-label">
                  <FileText size={12} />
                  <span>{t('collaboration.resultLabel')}</span>
                </div>
              )}
              {isAssistant && msg.thinking && (
                <ThinkingBlock content={msg.thinking} isStreaming={msg.isStreaming} />
              )}
              <Suspense fallback={<MarkdownFallback content={msg.content} />}>
                <MarkdownRenderer content={msg.content} />
              </Suspense>
            </>
          )}
        </div>
        {msg.actions?.length ? (
          <div className="mt-2 flex flex-wrap gap-1.5">
            {msg.actions.map((action) => (
              <button
                key={`${msg.id}-${action.tab}-${action.label}`}
                type="button"
                onClick={() => openAction(action.tab)}
                className="rounded px-2 py-1 text-xs transition-colors hover:opacity-80"
                style={{ background: 'var(--bg3)', border: '1px solid var(--border)', color: 'var(--text2)' }}
              >
                {action.label}
              </button>
            ))}
          </div>
        ) : null}
        <MessageHoverActions content={msg.content} isUser={isUser} isStreaming={Boolean(msg.isStreaming)} />
      </div>
      {ctxMenu && (
        <MessageContextMenu x={ctxMenu.x} y={ctxMenu.y} role={msg.role} content={msg.content} onClose={closeContextMenu} />
      )}
    </div>
  )
}, (prev, next) => prev.msg === next.msg && prev.relativeTimeTick === next.relativeTimeTick)

const MessageHoverActions = memo(function MessageHoverActions({
  content,
  isUser,
  isStreaming,
}: {
  content: string
  isUser: boolean
  isStreaming: boolean
}) {
  const { t } = useTranslation()

  const copyText = useCallback(() => {
    navigator.clipboard.writeText(content).then(() => {
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('message.copied') }))
    }).catch(() => {})
  }, [content, t])

  const retry = useCallback(() => {
    if (!content) return
    useChatStore.getState().setInput(content)
    document.dispatchEvent(new CustomEvent('alaric-send-message'))
  }, [content])

  return (
    <div className={`flex items-center gap-1 mt-0.5 transition-opacity ${isStreaming ? 'opacity-0' : 'opacity-0 group-hover:opacity-100'}`}>
      <button type="button" aria-label={t('message.copy')} onClick={copyText} className="p-0.5 rounded hover:opacity-80" style={{ color: 'var(--text2)' }} title={t('message.copy')}><Copy size={11} /></button>
      {isUser && <button type="button" aria-label={t('message.resend')} onClick={retry} className="p-0.5 rounded hover:opacity-80" style={{ color: 'var(--text2)' }} title={t('message.resend')}><RefreshCw size={11} /></button>}
    </div>
  )
})

const MarkdownFallback = memo(function MarkdownFallback({ content }: { content: string }) {
  return <p className="whitespace-pre-wrap">{content}</p>
})
