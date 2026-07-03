import { memo, useCallback, useEffect, useMemo, useState } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { useTranslation, type TranslationKey } from '../../i18n'
import { useSessionStore } from '../../store/sessionStore'
import { api } from '../../services/api'
import { buildRunDetails, type SessionEvent } from '../inspector/runDetailsData'
import { statusColor, validationLabel } from '../inspector/runDetailsHelpers'
import { workflowValidationCommand, workflowValidationStatus } from '../layout/WorkflowSummary'
import { getTaskLauncherTargetTab, isTaskInlineActionEmphasized, prioritizeTaskInlineActions, taskActionTitle, taskInlineActions } from './TaskLauncher'

type TaskRailTranslate = (key: TranslationKey, params?: Record<string, string | number> | string) => string

function TaskActionRail() {
  const { t } = useTranslation()
  const setInput = useChatStore((s) => s.setInput)
  const running = useChatStore((s) => s.running)
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const isMobile = useSettingsStore((s) => s.isMobile)
  const openWorkbenchPanel = useSettingsStore((s) => s.openWorkbenchPanel)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const [events, setEvents] = useState<SessionEvent[]>([])

  const loadEvents = useCallback(async () => {
    if (!sid) {
      setEvents([])
      return
    }
    try {
      const data = await api.get<{ events?: SessionEvent[] }>(`/session/events?session_id=${encodeURIComponent(sid)}&limit=80`)
      setEvents(data.events || [])
    } catch (err) {
      console.warn('[TaskActionRail] 最近验证状态加载失败', err)
      setEvents([])
    }
  }, [sid])

  useEffect(() => {
    const timer = setTimeout(() => { void loadEvents() }, 0)
    return () => clearTimeout(timer)
  }, [loadEvents])

  useEffect(() => {
    const handler = () => { void loadEvents() }
    window.addEventListener('alaric-refresh-changes', handler)
    return () => window.removeEventListener('alaric-refresh-changes', handler)
  }, [loadEvents])

  const latestRun = useMemo(() => buildRunDetails(events)[0], [events])
  const validationStatus = useMemo(() => latestRun ? workflowValidationStatus(latestRun) : '', [latestRun])
  const validationCommand = useMemo(() => latestRun ? workflowValidationCommand(latestRun) : '', [latestRun])
  const orderedActions = useMemo(() => prioritizeTaskInlineActions(taskInlineActions, validationStatus), [validationStatus])
  const status = useMemo(() => taskRailStatusModel(running, validationStatus, validationCommand, t), [running, t, validationCommand, validationStatus])
  const actions = useMemo(() => orderedActions.map(({ icon: Icon, labelKey, promptKey, descKey, tab }) => ({
    Icon,
    labelKey,
    label: t(labelKey),
    prompt: t(promptKey),
    desc: t(descKey),
    emphasized: isTaskInlineActionEmphasized(labelKey, validationStatus),
    tab,
  })), [orderedActions, t, validationStatus])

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
      <div
        className="flex min-h-9 min-w-[104px] shrink-0 items-center gap-1.5 rounded-md border px-2 py-1 text-xs"
        style={{ background: 'var(--bg)', borderColor: status.tone, color: 'var(--text)' }}
        title={status.detail}
      >
        <span className={`h-1.5 w-1.5 shrink-0 rounded-full ${running ? 'animate-pulse' : ''}`} style={{ background: status.tone }} />
        <span className="min-w-0">
          <span className="block truncate font-medium" style={{ color: status.tone }}>{status.label}</span>
          <span className="block max-w-[128px] truncate text-[10px]" style={{ color: 'var(--text2)' }}>{status.detail}</span>
        </span>
      </div>
      {actions.map(({ Icon, labelKey, label, prompt, desc, emphasized, tab }) => {
        const title = taskActionButtonTitle(taskActionTitle(label, desc), running, t)
        return (
        <button
          key={labelKey}
          type="button"
          disabled={running}
          onClick={() => selectAction({ labelKey, label, prompt, tab })}
          title={title}
          aria-label={title}
          className="ui-focus-ring flex min-h-9 shrink-0 items-center gap-1.5 rounded-md border px-2.5 py-1.5 text-xs transition-[background-color,border-color,color,transform,opacity] hover:border-[var(--accent)] hover:bg-[var(--bg3)] active:scale-[0.98] disabled:opacity-50"
          style={{
            background: emphasized ? 'var(--bg3)' : 'var(--bg)',
            borderColor: emphasized ? statusColor(validationStatus) : 'var(--border)',
            color: emphasized ? statusColor(validationStatus) : 'var(--text)',
          }}
        >
          <Icon size={13} className="shrink-0" style={{ color: emphasized ? statusColor(validationStatus) : 'var(--accent)' }} />
          <span className="truncate font-medium">{label}</span>
        </button>
        )
      })}
    </nav>
  )
}

export function taskRailStatusModel(running: boolean, validationStatus: string | undefined, validationCommand: string, t: TaskRailTranslate) {
  if (running) {
    return { label: t('task.statusRunning'), detail: t('task.statusRunningDetail'), tone: 'var(--accent)' }
  }
  const status = (validationStatus || '').trim().toLowerCase()
  if (status === 'failed') {
    return { label: t('task.statusValidationFailed'), detail: validationCommand || t('task.statusValidationFailedDetail'), tone: 'var(--red)' }
  }
  if (status === 'passed') {
    return { label: t('task.statusValidationPassed'), detail: validationCommand || t('task.statusValidationPassedDetail'), tone: 'var(--green)' }
  }
  if (status === 'not_run' || status === 'skipped' || status === 'pending') {
    return { label: t('task.statusValidationMissing'), detail: t('task.statusValidationMissingDetail'), tone: 'var(--orange)' }
  }
  if (status) {
    return { label: validationLabel(status, t), detail: validationCommand || t('task.statusReadyDetail'), tone: statusColor(status) }
  }
  return { label: t('task.statusReady'), detail: t('task.statusReadyDetail'), tone: 'var(--text2)' }
}

export function taskActionButtonTitle(title: string, running: boolean, t: TaskRailTranslate) {
  return running ? `${title} · ${t('task.disabledRunning')}` : title
}

export default memo(TaskActionRail)
