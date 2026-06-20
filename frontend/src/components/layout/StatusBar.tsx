import { memo, useMemo } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { Terminal, AlertCircle, AlertTriangle } from 'lucide-react'
import { useTranslation } from '../../i18n'
import { formatShortcut, useShortcutConfig } from '../../utils/shortcuts'

function StatusBar() {
  const { t } = useTranslation()
  const shortcuts = useShortcutConfig()
  const running = useChatStore((s) => s.running)
  const turnCount = useChatStore((s) => s.turnCount)
  const toggleTerminal = useSettingsStore((s) => s.toggleTerminal)
  const diagnostics = useWorkspaceStore((s) => s.diagnostics)
  const isMobile = useSettingsStore((s) => s.isMobile)

  const { errors, warnings } = useMemo(() => {
    return diagnostics.reduce((counts, diagnostic) => {
      if (diagnostic.severity === 'error') counts.errors += 1
      if (diagnostic.severity === 'warning') counts.warnings += 1
      return counts
    }, { errors: 0, warnings: 0 })
  }, [diagnostics])
  const statusLabel = useMemo(() => running ? t('status.running') : t('status.idle'), [running, t])
  const commandShortcut = useMemo(() => formatShortcut(shortcuts.commandCenter), [shortcuts.commandCenter])
  const terminalShortcut = useMemo(() => formatShortcut(shortcuts.toggleTerminal), [shortcuts.toggleTerminal])
  const terminalTitle = useMemo(() => `${t('help.toggleTerminal')} (${terminalShortcut})`, [terminalShortcut, t])

  return (
    <footer className="flex h-6 shrink-0 items-center px-2 text-xs sm:px-3 border-t"
      style={{ background: 'var(--bg2)', color: 'var(--text2)', borderColor: 'var(--border)' }}>
      <div className="flex min-w-0 items-center gap-2 sm:gap-3">
        <span className="flex items-center gap-1">
          <span className="w-1.5 h-1.5 rounded-full" style={{ background: running ? 'var(--green)' : 'var(--text2)' }} />
          {statusLabel}
        </span>
        {turnCount > 0 && <span className="hidden tabular-nums sm:inline">Turn {turnCount}</span>}
        {errors > 0 && (
          <span className="flex items-center gap-0.5 tabular-nums" style={{ color: 'var(--red)' }} title={`${t('health.error')}: ${errors}`}>
            <AlertCircle size={10} />{errors}
          </span>
        )}
        {warnings > 0 && (
          <span className="flex items-center gap-0.5 tabular-nums" style={{ color: 'var(--orange)' }} title={`${t('health.warning')}: ${warnings}`}>
            <AlertTriangle size={10} />{warnings}
          </span>
        )}
      </div>
      <div className="ml-auto flex items-center gap-2">
        {!isMobile && <span className="tabular-nums" style={{ fontSize: '10px', opacity: 0.6 }}>{commandShortcut} {t('cmd.kind.command')}</span>}
        <button type="button" onClick={toggleTerminal} aria-label={terminalTitle} className="ui-icon-button ui-focus-ring !min-h-5 !min-w-5 gap-1 px-1 transition-colors" title={terminalTitle}>
          <Terminal size={12} />
          <span className="hidden tabular-nums sm:inline">{terminalShortcut}</span>
        </button>
        {!isMobile && <span>? {t('cmd.help')}</span>}
      </div>
    </footer>
  )
}

export default memo(StatusBar)
