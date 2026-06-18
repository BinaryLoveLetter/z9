import { useSessionStore } from '../../store/sessionStore'
import { useChatStore } from '../../store/chatStore'
import { useTranslation } from '../../i18n'
import { Bug, GitBranch, Plus } from 'lucide-react'
import { memo, useCallback, useMemo } from 'react'

function SessionTabs() {
  const { t } = useTranslation()
  const sessions = useSessionStore((s) => s.sessions)
  const currentSessionId = useSessionStore((s) => s.currentSessionId)
  const setCurrentSession = useSessionStore((s) => s.setCurrentSession)
  const messageCount = useChatStore((s) => s.messages.length)

  // Show last 6 sessions
  const recent = useMemo(() => sessions.slice(0, 6), [sessions])
  const current = useMemo(() => sessions.find((s) => s.id === currentSessionId), [currentSessionId, sessions])
  const currentTitle = current?.title || t('session.noSession')
  const messageLabel = useMemo(() => t('session.messageCount', { count: messageCount }), [messageCount, t])
  const openContextTab = useCallback((tab: string) => {
    document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab } }))
  }, [])

  if (recent.length <= 1) {
    return (
      <CurrentTaskBar
        title={currentTitle}
        messageLabel={messageLabel}
        onOpenChanges={() => openContextTab('changes')}
        onOpenValidation={() => openContextTab('diagnostics')}
        t={t}
      />
    )
  }

  return (
    <div className="shrink-0 border-b" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <div className="flex h-7 items-center overflow-x-auto px-1 gap-0.5">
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
              <span className="truncate">{s.title || t('sidebar.untitled')}</span>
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
      </div>
      <CurrentTaskBar
        title={currentTitle}
        messageLabel={messageLabel}
        onOpenChanges={() => openContextTab('changes')}
        onOpenValidation={() => openContextTab('diagnostics')}
        t={t}
      />
    </div>
  )
}

const CurrentTaskBar = memo(function CurrentTaskBar({
  title,
  messageLabel,
  onOpenChanges,
  onOpenValidation,
  t,
}: {
  title: string
  messageLabel: string
  onOpenChanges: () => void
  onOpenValidation: () => void
  t: ReturnType<typeof useTranslation>['t']
}) {
  return (
    <div className="flex h-8 items-center gap-2 border-t px-2 text-xs" style={{ borderColor: 'var(--border)' }}>
      <div className="min-w-0 flex-1">
        <div className="truncate font-medium" style={{ color: 'var(--text)' }}>{title}</div>
        <div className="truncate text-[10px]" style={{ color: 'var(--text2)' }}>{messageLabel}</div>
      </div>
      <button
        type="button"
        onClick={onOpenChanges}
        className="flex h-6 items-center gap-1 rounded px-2 text-[11px] transition-colors hover:bg-[var(--bg3)]"
        style={{ color: 'var(--text2)' }}
        title={t('session.openChanges')}
      >
        <GitBranch size={11} />
        <span>{t('context.changes')}</span>
      </button>
      <button
        type="button"
        onClick={onOpenValidation}
        className="flex h-6 items-center gap-1 rounded px-2 text-[11px] transition-colors hover:bg-[var(--bg3)]"
        style={{ color: 'var(--text2)' }}
        title={t('session.openValidation')}
      >
        <Bug size={11} />
        <span>{t('context.validate')}</span>
      </button>
    </div>
  )
})

export default memo(SessionTabs)
