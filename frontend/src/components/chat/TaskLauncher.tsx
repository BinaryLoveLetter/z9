import { BookOpen, CalendarCheck, ClipboardCheck, FileSearch, FlaskConical, GitBranch, GitPullRequest, Wrench } from 'lucide-react'
import { memo, useCallback, useMemo } from 'react'
import { useChatStore } from '../../store/chatStore'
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

function TaskLauncher({ onOpenProject }: { onOpenProject?: () => void }) {
  const setInput = useChatStore((s) => s.setInput)
  const { t } = useTranslation()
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

  const selectTemplate = useCallback((prompt: string) => {
    setInput(prompt)
    if (prompt === t('task.prompt.reviewChanges')) {
      document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab: 'changes' } }))
    }
    document.dispatchEvent(new CustomEvent('alaric-focus-input'))
  }, [setInput, t])

  return (
    <div className="mx-auto flex min-h-[360px] w-full max-w-2xl flex-col justify-center px-4 py-8 sm:px-6 sm:py-10">
      <div className="mb-5 text-center sm:mb-6">
        <div className="text-[11px] font-medium" style={{ color: 'var(--accent)' }}>
          {t('task.launcherEyebrow')}
        </div>
        <div className="mt-1 text-2xl font-semibold text-balance" style={{ color: 'var(--text)' }}>
          Alaric
        </div>
        <div className="mx-auto mt-2 max-w-md text-sm leading-relaxed text-pretty" style={{ color: 'var(--text2)' }}>
          {t('task.launcherHint')}
        </div>
      </div>

      <button
        type="button"
        onClick={() => selectTemplate(primaryTemplate.prompt)}
        className="ui-panel ui-focus-ring flex w-full items-start gap-3 px-4 py-4 text-left transition-all hover:border-[var(--accent)] hover:bg-[var(--bg2)] active:scale-[0.99]"
        style={{ color: 'var(--text)' }}
      >
        <span className="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-md" style={{ background: 'var(--accent)', color: '#fff' }}>
          <primaryTemplate.Icon size={17} />
        </span>
        <span className="min-w-0 flex-1">
          <span className="block text-sm font-semibold">{primaryTemplate.label}</span>
          <span className="mt-1 block text-xs leading-relaxed text-pretty" style={{ color: 'var(--text2)' }}>
            {primaryTemplate.desc}
          </span>
        </span>
      </button>

      <div className="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-3">
        {quickTemplates.map(({ Icon, labelKey, label, prompt, desc }) => (
          <TaskLauncherCompactButton
            key={labelKey}
            Icon={Icon}
            label={label}
            prompt={prompt}
            desc={desc}
            onSelect={selectTemplate}
          />
        ))}
      </div>

      <div className="mt-4 flex flex-wrap items-center justify-center gap-1.5">
        {secondaryTemplates.map(({ Icon, labelKey, label, prompt }) => (
          <button
            key={labelKey}
            onClick={() => selectTemplate(prompt)}
            className="ui-focus-ring inline-flex min-h-8 items-center gap-1.5 rounded-md border px-2.5 py-1.5 text-xs transition-colors hover:bg-[var(--bg3)]"
            style={{ color: 'var(--text2)', borderColor: 'var(--border)' }}
          >
            <Icon size={12} />
            {label}
          </button>
        ))}
        {onOpenProject && (
          <button
            type="button"
            onClick={onOpenProject}
            className="ui-focus-ring inline-flex min-h-8 items-center gap-1.5 rounded-md border px-2.5 py-1.5 text-xs transition-colors hover:bg-[var(--bg3)]"
            style={{ color: 'var(--text2)', borderColor: 'var(--border)' }}
          >
            {t('chat.openLocalProject')}
          </button>
        )}
      </div>
    </div>
  )
}

export default memo(TaskLauncher)

const TaskLauncherCompactButton = memo(function TaskLauncherCompactButton({
  Icon,
  label,
  prompt,
  desc,
  onSelect,
}: {
  Icon: typeof BookOpen
  label: string
  prompt: string
  desc: string
  onSelect: (prompt: string) => void
}) {
  return (
    <button
      onClick={() => onSelect(prompt)}
      className="ui-card-muted ui-focus-ring flex min-h-[76px] flex-col items-start justify-start gap-1.5 px-3 py-2.5 text-left text-xs transition-all hover:border-[var(--accent)] hover:bg-[var(--bg3)] active:scale-[0.99]"
      style={{ color: 'var(--text)' }}
    >
      <span className="flex items-center gap-2 font-medium">
        <Icon size={14} style={{ color: 'var(--text2)' }} />
        {label}
      </span>
      <span className="leading-relaxed" style={{ color: 'var(--text2)' }}>{desc}</span>
    </button>
  )
})
