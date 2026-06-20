import { BookOpen, CalendarCheck, ChevronDown, ClipboardCheck, FileSearch, FlaskConical, FolderOpen, GitBranch, GitPullRequest, Wrench } from 'lucide-react'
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
  'task.addTests': 'diagnostics',
  'task.refactor': 'workspace',
  'task.docsProgress': 'review',
  'task.localGate': 'diagnostics',
  'task.weeklyCheck': 'status',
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

  return (
    <div
      className="flex min-h-[360px] flex-col justify-center py-8 sm:min-h-[420px] sm:py-12"
      style={{ width: 'min(calc(100% - 40px), 560px)', marginLeft: 'auto', marginRight: 'auto' }}
    >
      <div className="mb-6 text-left sm:mb-7">
        <div className="text-[11px] font-medium" style={{ color: 'var(--accent)' }}>
          {t('task.launcherEyebrow')}
        </div>
        <div className="mt-1 text-[28px] font-semibold leading-tight text-balance sm:text-[32px]" style={{ color: 'var(--text)' }}>
          Alaric
        </div>
        <div className="mt-3 max-w-[42ch] text-sm leading-relaxed text-pretty" style={{ color: 'var(--text2)' }}>
          {t('task.launcherHint')}
        </div>
      </div>

      <button
        type="button"
        onClick={() => selectTemplate(primaryTemplate)}
        className="ui-panel ui-focus-ring group flex w-full items-start gap-3 px-3.5 py-3.5 text-left transition-[background-color,border-color,transform] hover:border-[var(--accent)] hover:bg-[var(--bg2)] active:scale-[0.99] sm:gap-4 sm:px-4 sm:py-4"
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

      <div className="mt-4 flex flex-wrap items-center gap-2">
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
        <div id={morePanelId} className="mt-2 grid grid-cols-2 gap-1.5 sm:grid-cols-3">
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
    </div>
  )
}

export default memo(TaskLauncher)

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
