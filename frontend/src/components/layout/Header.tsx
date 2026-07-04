import { memo, useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Search, Sun, Moon, Settings, Menu, PanelLeft, PanelRight, Maximize2, Minimize2, PanelsTopLeft, ChevronDown, Code2, MessageCircle } from 'lucide-react'
import { useSettingsStore, type WorkMode } from '../../store/settingsStore'
import { useChatStore } from '../../store/chatStore'
import { useSessionStore } from '../../store/sessionStore'
import { useTranslation } from '../../i18n'
import { formatShortcut, useShortcutConfig } from '../../utils/shortcuts'
import { api } from '../../services/api'
import SettingsPanel from '../settings/SettingsPanel'

function Header() {
  const { t } = useTranslation()
  const shortcuts = useShortcutConfig()
  const theme = useSettingsStore((s) => s.theme)
  const zenMode = useSettingsStore((s) => s.zenMode)
  const toggleTheme = useSettingsStore((s) => s.toggleTheme)
  const toggleZenMode = useSettingsStore((s) => s.toggleZenMode)
  const workbenchEnabled = useSettingsStore((s) => s.workbenchEnabled)
  const leftPanelVisible = useSettingsStore((s) => s.leftPanelVisible)
  const rightPanelVisible = useSettingsStore((s) => s.rightPanelVisible)
  const toggleWorkbench = useSettingsStore((s) => s.toggleWorkbench)
  const toggleLeftPanel = useSettingsStore((s) => s.toggleLeftPanel)
  const toggleRightPanel = useSettingsStore((s) => s.toggleRightPanel)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const setMobileSidebarOpen = useSettingsStore((s) => s.setMobileSidebarOpen)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const [settingsOpen, setSettingsOpen] = useState(false)

  useEffect(() => {
    const handler = () => setSettingsOpen(true)
    document.addEventListener('alaric-open-settings', handler)
    return () => document.removeEventListener('alaric-open-settings', handler)
  }, [])

  return (
    <header className="app-header shrink-0"
      style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <div className="app-header-left">
        {isMobile && (
          <button
            type="button"
            aria-label={t('sidebar.sessions')}
            onClick={() => setMobileSidebarOpen(true)}
            className="p-1 rounded transition-colors"
            style={{ color: 'var(--text2)' }}
            title={t('sidebar.sessions')}
          >
            <Menu size={18} />
          </button>
        )}
        <div className="app-brand" aria-label={t('app.name')}>
          <svg width="20" height="20" viewBox="0 0 64 64" fill="none" className="app-brand-mark shrink-0" aria-hidden="true">
            <path d="M32 3 L33.5 11 L41.5 12 L33.5 13 L32 21 L30.5 13 L22.5 12 L30.5 11 Z" fill="currentColor" opacity="0.85"/>
            <line x1="14" y1="57" x2="29" y2="20" stroke="currentColor" strokeWidth="5" strokeLinecap="round"/>
            <line x1="50" y1="57" x2="35" y2="20" stroke="currentColor" strokeWidth="5" strokeLinecap="round"/>
            <line x1="22" y1="42" x2="36" y2="42" stroke="currentColor" strokeWidth="4" strokeLinecap="round"/>
            <polyline points="36,42 42,45 36,48" stroke="currentColor" strokeWidth="3.5" strokeLinecap="round" strokeLinejoin="round"/>
          </svg>
          <span className="app-brand-name">{t('app.name')}</span>
        </div>
        {!isMobile && (
          <div className="app-header-panel-group">
            <button
              type="button"
              aria-label={workbenchEnabled ? t('header.closeWorkbench') : t('header.openWorkbench')}
              aria-pressed={workbenchEnabled}
              onClick={toggleWorkbench}
              className="ui-icon-button ui-focus-ring !min-h-7 !min-w-7"
              style={{ color: workbenchEnabled ? 'var(--accent)' : 'var(--text2)' }}
              title={workbenchEnabled ? t('header.closeWorkbench') : t('header.openWorkbench')}
            >
              <PanelsTopLeft size={14} />
            </button>
            {workbenchEnabled && (
              <>
                <button
                  type="button"
                  aria-label={leftPanelVisible ? t('header.hideLeftPanel') : t('header.showLeftPanel')}
                  aria-pressed={leftPanelVisible}
                  onClick={toggleLeftPanel}
                  className="ui-icon-button ui-focus-ring !min-h-7 !min-w-7"
                  style={{ color: leftPanelVisible ? 'var(--accent)' : 'var(--text2)' }}
                  title={leftPanelVisible ? t('header.hideLeftPanel') : t('header.showLeftPanel')}
                >
                  <PanelLeft size={14} />
                </button>
                <button
                  type="button"
                  aria-label={rightPanelVisible ? t('header.hideRightPanel') : t('header.showRightPanel')}
                  aria-pressed={rightPanelVisible}
                  onClick={toggleRightPanel}
                  className="ui-icon-button ui-focus-ring !min-h-7 !min-w-7"
                  style={{ color: rightPanelVisible ? 'var(--accent)' : 'var(--text2)' }}
                  title={rightPanelVisible ? t('header.hideRightPanel') : t('header.showRightPanel')}
                >
                  <PanelRight size={14} />
                </button>
              </>
            )}
          </div>
        )}
      </div>
      {!isMobile && (
        <button
          type="button"
          aria-label={t('cmd.placeholder')}
          className="app-command-trigger ui-focus-ring"
          onClick={() => document.dispatchEvent(new CustomEvent('alaric-open-command-center'))}
          title={`${t('cmd.placeholder')} (${formatShortcut(shortcuts.commandCenter)})`}
        >
          <Search size={13} />
          <span className="app-command-label">{t('cmd.placeholder')}</span>
          <kbd>{formatShortcut(shortcuts.commandCenter)}</kbd>
        </button>
      )}
      <div className="app-header-right">
        {!isMobile && <WorkModeSwitch />}
        <StatusDot />
        {!isMobile && <ModelSelector />}
        {isMobile && (
          <button
            type="button"
            aria-label={t('header.inspector')}
            onClick={() => setMobileInspectorOpen(true)}
            className="ui-icon-button ui-focus-ring !min-h-8 !min-w-8"
            style={{ color: 'var(--text2)' }}
            title={t('header.inspector')}
          >
            <PanelRight size={18} />
          </button>
        )}
        <button type="button" aria-label={t('header.settings')} onClick={() => setSettingsOpen(true)} className="ui-icon-button ui-focus-ring !min-h-8 !min-w-8"
          style={{ color: 'var(--text2)' }} title={t('header.settings')}>
          <Settings size={14} />
        </button>
        {!isMobile && (
          <>
            <button type="button" aria-label={zenMode ? t('header.exitZen') : t('header.enterZen')} aria-pressed={zenMode} onClick={toggleZenMode} className="ui-icon-button ui-focus-ring !min-h-8 !min-w-8"
              style={{ color: zenMode ? 'var(--accent)' : 'var(--text2)' }}
              title={`${zenMode ? t('header.exitZen') : t('header.enterZen')} (${formatShortcut(shortcuts.toggleZen)})`}>
              {zenMode ? <Minimize2 size={14} /> : <Maximize2 size={14} />}
            </button>
            <button
              type="button"
              aria-label={t('header.theme')}
              onClick={toggleTheme}
              className="ui-icon-button ui-focus-ring !min-h-8 !min-w-8"
              style={{ color: 'var(--text2)' }}
              title={t('header.theme')}
            >
              {theme === 'dark' ? <Sun size={14} /> : <Moon size={14} />}
            </button>
          </>
        )}
      </div>
      {settingsOpen && <SettingsPanel onClose={() => setSettingsOpen(false)} />}
    </header>
  )
}

const MODEL_PRESETS = [
  { id: 'deepseek-v4-flash', label: 'DeepSeek V4 Flash' },
  { id: 'deepseek-v4-pro', label: 'DeepSeek V4 Pro' },
  { id: 'deepseek-v3', label: 'DeepSeek V3' },
  { id: 'claude-sonnet-4-20250514', label: 'Claude Sonnet' },
  { id: 'claude-opus-4-20250514', label: 'Claude Opus' },
  { id: 'gpt-4o', label: 'GPT-4o' },
]

const WORK_MODE_OPTIONS: { mode: WorkMode; icon: typeof Code2; label: 'header.workModeCoding' | 'header.workModeDaily' }[] = [
  { mode: 'coding', icon: Code2, label: 'header.workModeCoding' },
  { mode: 'daily', icon: MessageCircle, label: 'header.workModeDaily' },
]

const WorkModeSwitch = memo(function WorkModeSwitch() {
  const { t } = useTranslation()
  const workMode = useSettingsStore((s) => s.workMode)
  const setWorkMode = useSettingsStore((s) => s.setWorkMode)

  return (
    <div className="app-mode-switch" role="group" aria-label={t('header.workMode')}>
      {WORK_MODE_OPTIONS.map(({ mode, icon: Icon, label }) => {
        const active = workMode === mode
        return (
          <button
            key={mode}
            type="button"
            aria-pressed={active}
            onClick={() => setWorkMode(mode)}
            className="ui-focus-ring"
            title={t(label)}
          >
            <Icon size={13} />
            <span>{t(label)}</span>
          </button>
        )
      })}
    </div>
  )
})

const ModelSelector = memo(function ModelSelector() {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)
  const currentSessionId = useSessionStore((s) => s.currentSessionId)
  const selectedModel = useSessionStore((s) => s.sessions.find((session) => session.id === s.currentSessionId)?.modelId || 'deepseek-v4-flash')

  useEffect(() => {
    if (!open) return
    const close = (e: MouseEvent) => { if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false) }
    document.addEventListener('mousedown', close)
    return () => document.removeEventListener('mousedown', close)
  }, [open])

  const select = useCallback(async (modelId: string) => {
    setOpen(false)
    if (currentSessionId) {
      useSessionStore.getState().updateSession(currentSessionId, { modelId })
      await api.post('/session/model', { session_id: currentSessionId, model_id: modelId }).catch(() => {})
    }
  }, [currentSessionId])

  const currentLabel = useMemo(() => MODEL_PRESETS.find((m) => m.id === selectedModel)?.label || selectedModel, [selectedModel])

  return (
    <div ref={ref} className="relative">
      <button
        type="button"
        aria-expanded={open}
        aria-haspopup="menu"
        onClick={() => setOpen((value) => !value)}
        className="app-model-button ui-focus-ring"
        style={{ color: 'var(--text2)' }}
        title={t('header.switchModel')}
      >
        {currentLabel}
        <ChevronDown size={10} />
      </button>
      {open && (
        <div className="absolute top-full right-0 mt-1 rounded-lg shadow-lg z-50 py-1 min-w-[180px]"
          role="menu"
          style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }}>
          {MODEL_PRESETS.map((model) => (
            <button
              type="button"
              role="menuitemradio"
              aria-checked={model.id === selectedModel}
              key={model.id}
              onClick={() => select(model.id)}
              className="w-full text-left px-3 py-1.5 text-xs transition-colors hover:bg-[var(--bg3)]"
              style={{ color: model.id === selectedModel ? 'var(--accent)' : 'var(--text)' }}
            >
              {model.label}
              {model.id === selectedModel && <span className="ml-1 opacity-50">[selected]</span>}
            </button>
          ))}
          <div className="px-3 py-1 text-xs" style={{ color: 'var(--text2)', opacity: 0.5, borderTop: '1px solid var(--border)' }}>
            {t('header.noCache')}
          </div>
        </div>
      )}
    </div>
  )
})

const StatusDot = memo(function StatusDot() {
  const running = useChatStore((s) => s.running)
  const { t } = useTranslation()
  return (
    <span
      className="app-status-pill"
      title={running ? t('status.running') : t('status.idle')}
    >
      <span className="app-status-dot" style={{ background: running ? 'var(--accent)' : 'var(--green)' }} />
      <span className="hidden lg:inline">{running ? t('status.running') : t('status.idle')}</span>
    </span>
  )
})

export default memo(Header)
