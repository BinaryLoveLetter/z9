import { useSessionStore } from '../../store/sessionStore'
import { useChatStore } from '../../store/chatStore'
import { useTranslation } from '../../i18n'
import { Plus } from 'lucide-react'
import { memo, useMemo } from 'react'

function SessionTabs() {
  const { t } = useTranslation()
  const sessions = useSessionStore((s) => s.sessions)
  const currentSessionId = useSessionStore((s) => s.currentSessionId)
  const setCurrentSession = useSessionStore((s) => s.setCurrentSession)
  const messageCount = useChatStore((s) => s.messages.length)

  // Show last 6 sessions
  const recent = useMemo(() => sessions.slice(0, 6), [sessions])
  const current = useMemo(() => sessions.find((s) => s.id === currentSessionId), [currentSessionId, sessions])
  const currentSummary = useMemo(() => {
    if (!current || messageCount === 0) return ''
    return `${current.title} · ${t('session.messageCount', { count: messageCount })}`
  }, [current, messageCount, t])

  if (recent.length <= 1) return null

  return (
    <div className="flex items-center border-b overflow-x-auto shrink-0 px-1 gap-0.5"
      style={{ background: 'var(--bg2)', borderColor: 'var(--border)', height: 28 }}>
      {recent.map((s) => {
        const isActive = s.id === currentSessionId
        return (
          <button
            key={s.id}
            onClick={() => setCurrentSession(s.id)}
            className="flex items-center gap-1 px-2 py-0.5 rounded-t text-[11px] transition-colors whitespace-nowrap max-w-[150px] shrink-0"
            style={{
              background: isActive ? 'var(--bg)' : 'transparent',
              color: isActive ? 'var(--text)' : 'var(--text2)',
              borderBottom: isActive ? '2px solid var(--accent)' : '2px solid transparent',
              marginBottom: -1,
            }}>
            <span className="truncate">{s.title || 'Untitled'}</span>
          </button>
        )
      })}
      <button
        onClick={() => {
          useChatStore.getState().clearMessages()
          document.dispatchEvent(new CustomEvent('alaric-new-session'))
        }}
        className="flex items-center justify-center w-6 h-6 rounded text-xs shrink-0 transition-colors"
        style={{ color: 'var(--text2)' }}
        title={t('session.new')}>
        <Plus size={14} />
      </button>
      {currentSummary && (
        <span className="ml-auto text-xs mr-2 shrink-0" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          {currentSummary}
        </span>
      )}
    </div>
  )
}

export default memo(SessionTabs)
