import {
  Activity,
  BookOpen,
  CalendarCheck,
  CheckCircle2,
  ChevronDown,
  ClipboardCheck,
  FileSearch,
  FileText,
  FlaskConical,
  FolderOpen,
  GitBranch,
  GitPullRequest,
  ShieldCheck,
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

const PRIMARY_TEMPLATE_KEYS = new Set<TranslationKey>(['task.continue', 'task.fixValidation', 'task.reviewChanges', 'task.localGate'])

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
  const primaryTemplate = useMemo(() => templates.find((template) => template.labelKey === 'task.continue') ?? templates[0], [templates])
  const quickTemplates = useMemo(
    () => templates.filter((template) => template.labelKey !== 'task.continue' && PRIMARY_TEMPLATE_KEYS.has(template.labelKey)),
    [templates],
  )
  const secondaryTemplates = useMemo(() => templates.filter((template) => !PRIMARY_TEMPLATE_KEYS.has(template.labelKey)), [templates])
  const workbenchActions = useMemo(() => taskWorkbenchActions.map(({ icon: Icon, labelKey, promptKey, descKey, tab }) => ({
    Icon,
    labelKey,
    label: t(labelKey),
    prompt: t(promptKey),
    desc: t(descKey),
    tab,
  })), [t])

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

  return (
    <section
      className="mx-auto flex min-h-[420px] w-full max-w-[820px] flex-col justify-center px-4 py-6 sm:min-h-[500px] sm:px-7 sm:py-10"
      aria-labelledby="task-workbench-title"
      style={isMobile ? { paddingLeft: 16, paddingRight: 16 } : undefined}
    >
      <div className="grid gap-5 xl:grid-cols-[minmax(0,1fr)_260px]">
        <div className="min-w-0">
          <div className="mb-5 flex flex-wrap items-center gap-2">
            <span className="ui-status-pill" style={{ background: 'color-mix(in srgb, var(--accent) 14%, transparent)', color: 'var(--accent)' }}>
              <Activity size={12} />
              {t('task.launcherEyebrow')}
            </span>
            <span className="ui-status-pill" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
              <ShieldCheck size={12} />
              {t('task.workbenchSafeMode')}
            </span>
          </div>
          <h1 id="task-workbench-title" className="text-[22px] font-semibold leading-tight text-balance sm:text-[32px]" style={{ color: 'var(--text)' }}>
            {t('task.workbenchTitle')}
          </h1>
          <p className="mt-3 max-w-[56ch] text-sm leading-relaxed text-pretty" style={{ color: 'var(--text2)' }}>
            {t('task.workbenchHint')}
          </p>

          <div className="mt-6 grid gap-2 sm:grid-cols-4">
            <TaskStage icon={CheckCircle2} label={t('task.stageProgress')} desc={t('task.stageProgressDesc')} />
            <TaskStage icon={GitBranch} label={t('task.stageDiff')} desc={t('task.stageDiffDesc')} />
            <TaskStage icon={ClipboardCheck} label={t('task.stageValidation')} desc={t('task.stageValidationDesc')} />
            <TaskStage icon={FileText} label={t('task.stageSnapshot')} desc={t('task.stageSnapshotDesc')} />
          </div>

          <button
            type="button"
            onClick={() => selectTemplate(primaryTemplate)}
            className="ui-panel ui-focus-ring group mt-5 flex w-full items-start gap-3 px-3.5 py-3.5 text-left transition-[background-color,border-color,transform] hover:border-[var(--accent)] hover:bg-[var(--bg2)] active:scale-[0.99] sm:gap-4 sm:px-4 sm:py-4"
            style={{ color: 'var(--text)' }}
          >
            <span className="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-md sm:h-10 sm:w-10" style={{ background: 'var(--accent)', color: '#fff' }}>
              <primaryTemplate.Icon size={17} />
            </span>
            <span className="min-w-0 flex-1">
              <span className="block text-base font-semibold leading-snug">{primaryTemplate.label}</span>
              <span className="mt-1 block text-xs leading-relaxed text-pretty" style={{ color: 'var(--text2)' }}>
                {primaryTemplate.desc}
              </span>
            </span>
          </button>

          <div className="mt-3 grid grid-cols-1 gap-1.5 sm:grid-cols-3 sm:gap-1">
            {quickTemplates.map(({ Icon, labelKey, label, prompt, desc }) => (
              <TaskLauncherCompactButton
                key={labelKey}
                Icon={Icon}
                label={label}
                labelKey={labelKey}
                prompt={prompt}
                desc={desc}
                onSelect={selectTemplate}
              />
            ))}
          </div>
        </div>

        <aside className="ui-panel flex min-w-0 flex-col gap-2 p-3" aria-label={t('task.workbenchActions')}>
          <div className="px-1 pb-1">
            <div className="text-xs font-semibold" style={{ color: 'var(--text)' }}>{t('task.workbenchActions')}</div>
            <div className="mt-1 text-[11px] leading-relaxed" style={{ color: 'var(--text2)' }}>{t('task.workbenchActionsHint')}</div>
          </div>
          {workbenchActions.map(({ Icon, labelKey, label, prompt, desc, tab }) => (
            <button
              key={`${labelKey}-${tab || 'input'}`}
              type="button"
              onClick={() => selectWorkbenchAction({ labelKey, label, prompt, tab })}
              className="ui-card-muted ui-focus-ring flex min-h-12 items-start gap-2.5 px-2.5 py-2 text-left transition-[background-color,border-color,transform] hover:border-[var(--accent)] hover:bg-[var(--bg3)] active:scale-[0.99]"
              style={{ color: 'var(--text)' }}
            >
              <Icon size={14} className="mt-0.5 shrink-0" style={{ color: 'var(--accent)' }} />
              <span className="min-w-0">
                <span className="block text-xs font-semibold leading-snug">{label}</span>
                <span className="mt-0.5 block text-[11px] leading-snug text-pretty" style={{ color: 'var(--text2)' }}>{desc}</span>
              </span>
            </button>
          ))}
          <div className="mt-1 flex flex-wrap items-center gap-2 border-t pt-2" style={{ borderColor: 'var(--border)' }}>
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
          {moreOpen && (
            <div id={morePanelId} className="grid grid-cols-1 gap-1.5">
              {secondaryTemplates.map(({ Icon, labelKey, label, prompt }) => (
                <button
                  key={labelKey}
                  type="button"
                  onClick={() => selectTemplate({ labelKey, label, prompt })}
                  className="ui-card-muted ui-focus-ring flex min-h-9 items-center gap-1.5 px-2.5 py-1.5 text-left text-xs transition-colors hover:bg-[var(--bg3)]"
                  style={{ color: 'var(--text2)' }}
                >
                  <Icon size={12} />
                  <span className="truncate">{label}</span>
                </button>
              ))}
            </div>
          )}
        </aside>
      </div>
    </section>
  )
}

export default memo(TaskLauncher)

const TaskStage = memo(function TaskStage({
  icon: Icon,
  label,
  desc,
}: {
  icon: typeof BookOpen
  label: string
  desc: string
}) {
  return (
    <div className="ui-card-muted px-2.5 py-2 sm:min-h-[76px]">
      <div className="flex items-center gap-1.5 text-xs font-semibold" style={{ color: 'var(--text)' }}>
        <Icon size={13} style={{ color: 'var(--accent)' }} />
        <span className="truncate">{label}</span>
      </div>
      <div className="mt-1.5 text-[11px] leading-snug text-pretty" style={{ color: 'var(--text2)' }}>
        {desc}
      </div>
    </div>
  )
})

const TaskLauncherCompactButton = memo(function TaskLauncherCompactButton({
  Icon,
  label,
  labelKey,
  prompt,
  desc,
  onSelect,
}: {
  Icon: typeof BookOpen
  label: string
  labelKey: TranslationKey
  prompt: string
  desc: string
  onSelect: (template: { labelKey: TranslationKey; label: string; prompt: string }) => void
}) {
  return (
    <button
      type="button"
      onClick={() => onSelect({ labelKey, label, prompt })}
      className="ui-focus-ring flex min-h-9 items-center justify-start gap-1.5 rounded-md px-2.5 py-1.5 text-left text-xs transition-[background-color,color,transform] hover:bg-[var(--bg3)] active:scale-[0.98] sm:px-2"
      style={{ color: 'var(--text)' }}
    >
      <span className="flex min-w-0 items-center gap-1.5 font-medium sm:gap-2">
        <Icon size={14} style={{ color: 'var(--text2)' }} />
        <span className="min-w-0 truncate">{label}</span>
      </span>
      <span className="sr-only">{desc}</span>
    </button>
  )
})
