import { useSessionStore } from '../../store/sessionStore'
import { useChatStore } from '../../store/chatStore'
import { useTranslation } from '../../i18n'
import { Bug, GitBranch, Plus } from 'lucide-react'
import { memo, useCallback, useMemo } from 'react'
import { useSettingsStore } from '../../store/settingsStore'
import type { Session } from '../../types/session'

export function getVisibleSessionTabs(sessions: Session[], currentSessionId: string | null, limit = 4): Session[] {
  if (limit <= 0) return []
  const current = currentSessionId ? sessions.find((session) => session.id === currentSessionId) : undefined
  const recent = sessions.filter((session) => session.id !== currentSessionId)
  return (current ? [current, ...recent] : recent).slice(0, limit)
}

function SessionTabs() {
  const { t } = useTranslation()
  const sessions = useSessionStore((s) => s.sessions)
  const currentSessionId = useSessionStore((s) => s.currentSessionId)
  const setCurrentSession = useSessionStore((s) => s.setCurrentSession)
  const messageCount = useChatStore((s) => s.messages.length)
  const isMobile = useSettingsStore((s) => s.isMobile)

  const recent = useMemo(() => getVisibleSessionTabs(sessions, currentSessionId), [currentSessionId, sessions])
  const current = useMemo(() => sessions.find((s) => s.id === currentSessionId), [currentSessionId, sessions])
  const currentTitle = current?.title || t('session.noSession')
  const messageLabel = useMemo(() => t('session.messageCount', { count: messageCount }), [messageCount, t])
  const hasMessages = messageCount > 0
  const openContextTab = useCallback((tab: string) => {
    document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab } }))
  }, [])

  if (!hasMessages && !currentSessionId) {
    return null
  }

  if ((isMobile || recent.length <= 1) && !hasMessages) {
    return null
  }

  if (isMobile || recent.length <= 1) {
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
      <div className="flex h-7 items-center overflow-x-auto px-2 gap-0.5">
        {recent.map((s) => {
          const isActive = s.id === currentSessionId
          return (
            <button
              key={s.id}
              type="button"
              onClick={() => setCurrentSession(s.id)}
              className="ui-focus-ring flex items-center gap-1 px-2 py-0.5 rounded-t text-[11px] transition-colors whitespace-nowrap max-w-[132px] shrink-0"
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
          type="button"
          onClick={() => {
            useChatStore.getState().clearMessages()
            document.dispatchEvent(new CustomEvent('alaric-new-session'))
          }}
          aria-label={t('session.new')}
          className="ui-focus-ring flex items-center justify-center w-6 h-6 rounded text-xs shrink-0 transition-colors"
          style={{ color: 'var(--text2)' }}
          title={t('session.new')}>
          <Plus size={14} />
        </button>
      </div>
      {hasMessages && (
        <CurrentTaskBar
          title={currentTitle}
          messageLabel={messageLabel}
          onOpenChanges={() => openContextTab('changes')}
          onOpenValidation={() => openContextTab('diagnostics')}
          t={t}
        />
      )}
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
    <div className="flex min-h-9 items-center gap-2 border-t px-3 text-xs" style={{ borderColor: 'var(--border)' }}>
      <div className="min-w-0 flex-1">
        <div className="truncate font-medium" style={{ color: 'var(--text)' }}>{title}</div>
        <div className="truncate text-[10px]" style={{ color: 'var(--text2)' }}>{messageLabel}</div>
      </div>
      <button
        type="button"
        onClick={onOpenChanges}
        aria-label={t('session.openChanges')}
        className="ui-focus-ring flex h-7 w-7 shrink-0 items-center justify-center gap-1 rounded-md text-[11px] transition-colors hover:bg-[var(--bg3)] sm:w-auto sm:px-2"
        style={{ color: 'var(--text2)' }}
        title={t('session.openChanges')}
      >
        <GitBranch size={11} />
        <span className="hidden sm:inline">{t('context.changes')}</span>
      </button>
      <button
        type="button"
        onClick={onOpenValidation}
        aria-label={t('session.openValidation')}
        className="ui-focus-ring flex h-7 w-7 shrink-0 items-center justify-center gap-1 rounded-md text-[11px] transition-colors hover:bg-[var(--bg3)] sm:w-auto sm:px-2"
        style={{ color: 'var(--text2)' }}
        title={t('session.openValidation')}
      >
        <Bug size={11} />
        <span className="hidden sm:inline">{t('context.validate')}</span>
      </button>
    </div>
  )
})

export default memo(SessionTabs)
