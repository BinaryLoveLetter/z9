import {
  Activity,
  BookOpen,
  CalendarCheck,
  ChevronDown,
  ClipboardCheck,
  FileSearch,
  FileText,
  FlaskConical,
  FolderOpen,
  GitBranch,
  GitPullRequest,
  Wrench,
} from 'lucide-react'
import { memo, useCallback, useId, useMemo, useState } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { useTranslation, type TranslationKey } from '../../i18n'

export const taskLauncherTemplates = [
  { icon: GitPullRequest, labelKey: 'task.continue', promptKey: 'task.prompt.continue', descKey: 'task.desc.continue' },
  { icon: ClipboardCheck, labelKey: 'task.fixValidation', promptKey: 'task.prompt.fixValidation', descKey: 'task.desc.fixValidation' },
  { icon: GitBranch, labelKey: 'task.reviewChanges', promptKey: 'task.prompt.reviewChanges', descKey: 'task.desc.reviewChanges' },
  { icon: FlaskConical, labelKey: 'task.addTests', promptKey: 'task.prompt.addTests', descKey: 'task.desc.addTests' },
  { icon: Wrench, labelKey: 'task.refactor', promptKey: 'task.prompt.refactor', descKey: 'task.desc.refactor' },
  { icon: BookOpen, labelKey: 'task.docsProgress', promptKey: 'task.prompt.docsProgress', descKey: 'task.desc.docsProgress' },
  { icon: FileSearch, labelKey: 'task.localGate', promptKey: 'task.prompt.localGate', descKey: 'task.desc.localGate' },
  { icon: CalendarCheck, labelKey: 'task.weeklyCheck', promptKey: 'task.prompt.weeklyCheck', descKey: 'task.desc.weeklyCheck' },
] satisfies Array<{ icon: typeof BookOpen; labelKey: TranslationKey; promptKey: TranslationKey; descKey: TranslationKey }>

export const taskLauncherTargetTabs: Partial<Record<TranslationKey, string>> = {
  'task.fixValidation': 'diagnostics',
  'task.reviewChanges': 'changes',
  'task.snapshotReview': 'snapshot',
  'task.addTests': 'diagnostics',
  'task.refactor': 'workspace',
  'task.docsProgress': 'review',
  'task.localGate': 'diagnostics',
  'task.weeklyCheck': 'status',
}

export const taskWorkbenchActions = [
  { icon: GitPullRequest, labelKey: 'task.continue', promptKey: 'task.prompt.continue', descKey: 'task.desc.continue', tab: undefined },
  { icon: GitBranch, labelKey: 'task.reviewChanges', promptKey: 'task.prompt.reviewChanges', descKey: 'task.desc.reviewChanges', tab: 'changes' },
  { icon: ClipboardCheck, labelKey: 'task.fixValidation', promptKey: 'task.prompt.fixValidation', descKey: 'task.desc.fixValidation', tab: 'diagnostics' },
  { icon: FileText, labelKey: 'task.snapshotReview', promptKey: 'task.prompt.snapshotReview', descKey: 'task.desc.snapshotReview', tab: 'snapshot' },
  { icon: FileSearch, labelKey: 'task.localGate', promptKey: 'task.prompt.localGate', descKey: 'task.desc.localGate', tab: 'diagnostics' },
] satisfies Array<{ icon: typeof BookOpen; labelKey: TranslationKey; promptKey: TranslationKey; descKey: TranslationKey; tab?: string }>

const WORKBENCH_ACTION_KEYS = new Set<TranslationKey>(taskWorkbenchActions.map((action) => action.labelKey))

export const taskDailyActions = [
  { icon: BookOpen, labelKey: 'task.dailyClarify', promptKey: 'task.prompt.dailyClarify', descKey: 'task.desc.dailyClarify', tab: undefined },
  { icon: FileText, labelKey: 'task.dailySummarize', promptKey: 'task.prompt.dailySummarize', descKey: 'task.desc.dailySummarize', tab: undefined },
  { icon: CalendarCheck, labelKey: 'task.dailyPlan', promptKey: 'task.prompt.dailyPlan', descKey: 'task.desc.dailyPlan', tab: undefined },
  { icon: FileSearch, labelKey: 'task.dailyReview', promptKey: 'task.prompt.dailyReview', descKey: 'task.desc.dailyReview', tab: undefined },
] satisfies Array<{ icon: typeof BookOpen; labelKey: TranslationKey; promptKey: TranslationKey; descKey: TranslationKey; tab?: string }>

export type TaskInlineAction = {
  icon: typeof BookOpen
  labelKey: TranslationKey
  promptKey: TranslationKey
  descKey: TranslationKey
  tab?: string
}

export const taskInlineActions = [
  { icon: GitPullRequest, labelKey: 'task.continue', promptKey: 'task.prompt.continue', descKey: 'task.desc.continue', tab: undefined },
  { icon: ClipboardCheck, labelKey: 'task.fixValidation', promptKey: 'task.prompt.fixValidation', descKey: 'task.desc.fixValidation', tab: 'diagnostics' },
  { icon: GitBranch, labelKey: 'task.reviewChanges', promptKey: 'task.prompt.reviewChanges', descKey: 'task.desc.reviewChanges', tab: 'changes' },
  { icon: FileSearch, labelKey: 'task.localGate', promptKey: 'task.prompt.localGate', descKey: 'task.desc.localGate', tab: 'diagnostics' },
] satisfies TaskInlineAction[]

export function taskActionTitle(label: string, desc: string) {
  return desc ? `${label} · ${desc}` : label
}

export function prioritizeTaskInlineActions(actions: TaskInlineAction[], validationStatus: string | undefined) {
  const status = normalizeTaskActionStatus(validationStatus)
  if (status === 'failed') return moveTaskActionFirst(actions, 'task.fixValidation')
  if (status === 'not_run' || status === 'skipped' || status === 'pending') return moveTaskActionFirst(actions, 'task.localGate')
  return actions
}

export function isTaskInlineActionEmphasized(labelKey: TranslationKey, validationStatus: string | undefined) {
  const status = normalizeTaskActionStatus(validationStatus)
  if (status === 'failed') return labelKey === 'task.fixValidation'
  if (status === 'not_run' || status === 'skipped' || status === 'pending') return labelKey === 'task.localGate'
  return false
}

function moveTaskActionFirst(actions: TaskInlineAction[], labelKey: TranslationKey) {
  const target = actions.find((action) => action.labelKey === labelKey)
  if (!target) return actions
  return [target, ...actions.filter((action) => action !== target)]
}

function normalizeTaskActionStatus(status: string | undefined) {
  return (status || '').trim().toLowerCase()
}

export function getTaskLauncherTargetTab(labelKey: TranslationKey): string | undefined {
  return taskLauncherTargetTabs[labelKey]
}

function TaskLauncher({ onOpenProject }: { onOpenProject?: () => void }) {
  const setInput = useChatStore((s) => s.setInput)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const workMode = useSettingsStore((s) => s.workMode)
  const openWorkbenchPanel = useSettingsStore((s) => s.openWorkbenchPanel)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const { t } = useTranslation()
  const [moreOpen, setMoreOpen] = useState(false)
  const morePanelId = useId()
  const templates = useMemo(() => taskLauncherTemplates.map(({ icon: Icon, labelKey, promptKey, descKey }) => ({
    Icon,
    labelKey,
    label: t(labelKey),
    prompt: t(promptKey),
    desc: t(descKey),
  })), [t])
  const secondaryTemplates = useMemo(() => templates.filter((template) => !WORKBENCH_ACTION_KEYS.has(template.labelKey)), [templates])
  const workbenchActions = useMemo(() => taskWorkbenchActions.map(({ icon: Icon, labelKey, promptKey, descKey, tab }) => ({
    Icon,
    labelKey,
    label: t(labelKey),
    prompt: t(promptKey),
    desc: t(descKey),
    tab,
  })), [t])
  const dailyActions = useMemo(() => taskDailyActions.map(({ icon: Icon, labelKey, promptKey, descKey, tab }) => ({
    Icon,
    labelKey,
    label: t(labelKey),
    prompt: t(promptKey),
    desc: t(descKey),
    tab,
  })), [t])
  const isDailyMode = workMode === 'daily'
  const launcherActions = isDailyMode ? dailyActions : workbenchActions
  const primaryAction = useMemo(
    () => launcherActions.find((action) => action.labelKey === 'task.continue' || action.labelKey === 'task.dailyClarify') ?? launcherActions[0],
    [launcherActions],
  )
  const compactWorkbenchActions = useMemo(
    () => launcherActions.filter((action) => action !== primaryAction),
    [launcherActions, primaryAction],
  )
  const launcherTitle = t(isDailyMode ? 'task.dailyTitle' : 'task.workbenchTitle')
  const launcherHint = isDailyMode ? '' : t('task.workbenchHint')
  const launcherModeHint = isDailyMode ? '' : t('task.workbenchSafeMode')
  const showActionDescriptions = !isDailyMode
  const showMoreTemplates = !isDailyMode && secondaryTemplates.length > 0

  const selectTemplate = useCallback((template: { labelKey: TranslationKey; label: string; prompt: string }) => {
    setInput(template.prompt)
    const targetTab = getTaskLauncherTargetTab(template.labelKey)
    if (targetTab) {
      openWorkbenchPanel(targetTab)
      document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab: targetTab } }))
      if (isMobile) setMobileInspectorOpen(true)
    }
    document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('task.templatePrepared', { name: template.label }) }))
    document.dispatchEvent(new CustomEvent('alaric-focus-input'))
  }, [isMobile, openWorkbenchPanel, setInput, setMobileInspectorOpen, t])

  const selectWorkbenchAction = useCallback((action: { labelKey: TranslationKey; label: string; prompt: string; tab?: string }) => {
    setInput(action.prompt)
    const targetTab = action.tab ?? getTaskLauncherTargetTab(action.labelKey)
    if (targetTab) {
      openWorkbenchPanel(targetTab)
      document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab: targetTab } }))
      if (isMobile) setMobileInspectorOpen(true)
    }
    document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('task.templatePrepared', { name: action.label }) }))
    document.dispatchEvent(new CustomEvent('alaric-focus-input'))
  }, [isMobile, openWorkbenchPanel, setInput, setMobileInspectorOpen, t])

  if (isDailyMode) {
    return (
      <section
        className="task-launcher-shell daily-launcher-shell flex flex-col justify-end px-4 pb-8 pt-8 sm:pb-10"
        aria-labelledby="task-workbench-title"
        style={isMobile ? { paddingLeft: 16, paddingRight: 16 } : undefined}
      >
        <div className="mx-auto flex w-full max-w-[30rem] flex-col items-center gap-4 text-center sm:gap-3">
          <h1 id="task-workbench-title" className="text-[21px] font-semibold leading-tight text-balance sm:text-[24px]" style={{ color: 'var(--text)' }}>
            {launcherTitle}
          </h1>
          <div className="grid w-full grid-cols-2 gap-1.5 sm:grid-cols-4">
            {launcherActions.map(({ Icon, labelKey, label, prompt, tab }) => (
              <TaskLauncherDailyButton
                key={`${labelKey}-${tab || 'input'}`}
                Icon={Icon}
                label={label}
                labelKey={labelKey}
                prompt={prompt}
                tab={tab}
                onSelect={selectWorkbenchAction}
              />
            ))}
          </div>
        </div>
      </section>
    )
  }

  return (
    <section
      className="task-launcher-shell flex min-h-[310px] flex-col justify-center px-4 py-5 sm:min-h-[430px] sm:px-6 sm:py-8"
      aria-labelledby="task-workbench-title"
      style={isMobile ? { paddingLeft: 16, paddingRight: 16 } : undefined}
    >
      <div className="min-w-0">
        <div className="mb-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-[11px] sm:mb-3 sm:text-xs" style={{ color: 'var(--text2)' }}>
          <Activity size={12} style={{ color: 'var(--accent)' }} />
          <span>{t('task.launcherEyebrow')}</span>
          {launcherModeHint && (
            <>
              <span className="h-1 w-1 rounded-full" style={{ background: 'var(--border)' }} />
              <span>{launcherModeHint}</span>
            </>
          )}
        </div>
        <h1 id="task-workbench-title" className="text-[19px] font-semibold leading-tight text-balance sm:text-[26px]" style={{ color: 'var(--text)' }}>
          {launcherTitle}
        </h1>
        {launcherHint && (
          <p className="mt-2 max-w-[58ch] text-[13px] leading-5 text-pretty sm:text-sm sm:leading-relaxed" style={{ color: 'var(--text2)' }}>
            {launcherHint}
          </p>
        )}

        {primaryAction && (
          <button
            type="button"
            onClick={() => selectWorkbenchAction(primaryAction)}
            className="ui-panel ui-focus-ring group mt-4 flex w-full items-center gap-2.5 px-3 py-2.5 text-left transition-[background-color,border-color,transform] hover:border-[var(--accent)] hover:bg-[var(--bg2)] active:scale-[0.99] sm:mt-5 sm:gap-3 sm:px-3.5 sm:py-3"
            style={{ color: 'var(--text)' }}
            aria-label={showActionDescriptions ? taskActionTitle(primaryAction.label, primaryAction.desc) : primaryAction.label}
            title={showActionDescriptions ? taskActionTitle(primaryAction.label, primaryAction.desc) : primaryAction.label}
          >
            <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md sm:h-9 sm:w-9" style={{ background: 'var(--accent)', color: '#fff' }}>
              <primaryAction.Icon size={15} />
            </span>
            <span className="min-w-0 flex-1">
              <span className="block text-sm font-semibold leading-snug">{primaryAction.label}</span>
              {showActionDescriptions && (
                <span className="mt-0.5 block truncate text-xs" style={{ color: 'var(--text2)' }}>
                  {primaryAction.desc}
                </span>
              )}
            </span>
          </button>
        )}

        <div className="mt-2 grid grid-cols-2 gap-1.5 sm:grid-cols-4">
          {compactWorkbenchActions.map(({ Icon, labelKey, label, prompt, desc, tab }) => (
            <TaskLauncherCompactButton
              key={`${labelKey}-${tab || 'input'}`}
              Icon={Icon}
              label={label}
              labelKey={labelKey}
              prompt={prompt}
              desc={showActionDescriptions ? desc : ''}
              tab={tab}
              onSelect={selectWorkbenchAction}
            />
          ))}
        </div>

        <div className="mt-2.5 flex flex-wrap items-center gap-2 sm:mt-3">
          {showMoreTemplates && (
            <button
              type="button"
              onClick={() => setMoreOpen((value) => !value)}
              aria-expanded={moreOpen}
              aria-controls={morePanelId}
              className="ui-focus-ring inline-flex min-h-8 items-center gap-1.5 rounded-md px-1.5 py-1 text-xs transition-colors hover:bg-[var(--bg3)]"
              style={{ color: 'var(--text2)' }}
            >
              {t('context.more')}
              <ChevronDown size={12} className="transition-transform" style={{ transform: moreOpen ? 'rotate(180deg)' : 'rotate(0deg)' }} />
            </button>
          )}
          {onOpenProject && (
            <button
              type="button"
              onClick={onOpenProject}
              className="ui-focus-ring inline-flex min-h-8 items-center gap-1.5 rounded-md px-1.5 py-1 text-xs transition-colors hover:bg-[var(--bg3)]"
              style={{ color: 'var(--text2)' }}
            >
              <FolderOpen size={12} />
              <span>{t('chat.openLocalProject')}</span>
            </button>
          )}
        </div>
        {showMoreTemplates && moreOpen && (
          <div id={morePanelId} className="mt-1.5 flex flex-wrap gap-1.5">
            {secondaryTemplates.map(({ Icon, labelKey, label, prompt }) => (
              <button
                key={labelKey}
                type="button"
                onClick={() => selectTemplate({ labelKey, label, prompt })}
                className="ui-focus-ring inline-flex min-h-8 items-center gap-1.5 rounded-md px-2 py-1 text-xs transition-colors hover:bg-[var(--bg3)]"
                style={{ color: 'var(--text2)' }}
              >
                <Icon size={12} />
                <span>{label}</span>
              </button>
            ))}
          </div>
        )}
      </div>
    </section>
  )
}

export default memo(TaskLauncher)

const TaskLauncherCompactButton = memo(function TaskLauncherCompactButton({
  Icon,
  label,
  labelKey,
  prompt,
  desc,
  tab,
  onSelect,
}: {
  Icon: typeof BookOpen
  label: string
  labelKey: TranslationKey
  prompt: string
  desc: string
  tab?: string
  onSelect: (template: { labelKey: TranslationKey; label: string; prompt: string; tab?: string }) => void
}) {
  const title = taskActionTitle(label, desc)
  return (
    <button
      type="button"
      onClick={() => onSelect({ labelKey, label, prompt, tab })}
      title={title}
      aria-label={title}
      className="ui-focus-ring flex min-h-9 items-center justify-start gap-1.5 rounded-md border px-2.5 py-1.5 text-left text-xs transition-[background-color,border-color,color,transform] hover:bg-[var(--bg3)] active:scale-[0.98] sm:px-2"
      style={{
        color: 'var(--text)',
        borderColor: 'color-mix(in srgb, var(--border) 52%, transparent)',
        background: 'color-mix(in srgb, var(--bg2) 45%, transparent)',
      }}
    >
      <Icon size={13} className="shrink-0" style={{ color: 'var(--text2)' }} />
      <span className="min-w-0 truncate font-medium">{label}</span>
    </button>
  )
})

const TaskLauncherDailyButton = memo(function TaskLauncherDailyButton({
  Icon,
  label,
  labelKey,
  prompt,
  tab,
  onSelect,
}: {
  Icon: typeof BookOpen
  label: string
  labelKey: TranslationKey
  prompt: string
  tab?: string
  onSelect: (template: { labelKey: TranslationKey; label: string; prompt: string; tab?: string }) => void
}) {
  return (
    <button
      type="button"
      onClick={() => onSelect({ labelKey, label, prompt, tab })}
      title={label}
      aria-label={label}
      className="ui-focus-ring inline-flex min-h-9 items-center justify-center gap-1.5 rounded-lg border px-2 text-xs font-medium transition-[background-color,border-color,color,transform] hover:bg-[var(--bg2)] active:scale-[0.98]"
      style={{
        color: 'var(--text)',
        borderColor: 'color-mix(in srgb, var(--border) 48%, transparent)',
        background: 'transparent',
      }}
    >
      <Icon size={13} className="shrink-0" style={{ color: 'var(--text2)' }} />
      <span className="truncate">{label}</span>
    </button>
  )
})
