import { memo, useCallback, useMemo } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { useTranslation, type TranslationKey } from '../../i18n'
import { getTaskLauncherTargetTab, taskActionTitle, taskInlineActions } from './TaskLauncher'

function TaskActionRail() {
  const { t } = useTranslation()
  const setInput = useChatStore((s) => s.setInput)
  const running = useChatStore((s) => s.running)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const openWorkbenchPanel = useSettingsStore((s) => s.openWorkbenchPanel)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const actions = useMemo(() => taskInlineActions.map(({ icon: Icon, labelKey, promptKey, descKey, tab }) => ({
    Icon,
    labelKey,
    label: t(labelKey),
    prompt: t(promptKey),
    desc: t(descKey),
    tab,
  })), [t])

  const selectAction = useCallback((action: { labelKey: TranslationKey; label: string; prompt: string; tab?: string }) => {
    if (running) return
    setInput(action.prompt)
    const targetTab = action.tab ?? getTaskLauncherTargetTab(action.labelKey)
    if (targetTab) {
      openWorkbenchPanel(targetTab)
      document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab: targetTab } }))
      if (isMobile) setMobileInspectorOpen(true)
    }
    document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('task.templatePrepared', { name: action.label }) }))
    document.dispatchEvent(new CustomEvent('alaric-focus-input'))
  }, [isMobile, openWorkbenchPanel, running, setInput, setMobileInspectorOpen, t])

  return (
    <nav className="flex gap-1.5 overflow-x-auto border-b px-2 py-1.5" style={{ borderColor: 'var(--border)' }} aria-label={t('task.inlineActions')}>
      {actions.map(({ Icon, labelKey, label, prompt, desc, tab }) => (
        <button
          key={labelKey}
          type="button"
          disabled={running}
          onClick={() => selectAction({ labelKey, label, prompt, tab })}
          title={taskActionTitle(label, desc)}
          aria-label={taskActionTitle(label, desc)}
          className="ui-focus-ring flex min-h-9 shrink-0 items-center gap-1.5 rounded-md border px-2.5 py-1.5 text-xs transition-[background-color,border-color,color,transform,opacity] hover:border-[var(--accent)] hover:bg-[var(--bg3)] active:scale-[0.98] disabled:opacity-50"
          style={{ background: 'var(--bg)', borderColor: 'var(--border)', color: 'var(--text)' }}
        >
          <Icon size={13} className="shrink-0" style={{ color: 'var(--accent)' }} />
          <span className="truncate font-medium">{label}</span>
        </button>
      ))}
    </nav>
  )
}

export default memo(TaskActionRail)
