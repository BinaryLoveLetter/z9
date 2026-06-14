import { BookOpen, CalendarCheck, ClipboardCheck, FileSearch, FlaskConical, GitPullRequest, Wrench } from 'lucide-react'
import { memo, useCallback, useMemo } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useTranslation, type TranslationKey } from '../../i18n'

export const taskLauncherTemplates = [
  { icon: GitPullRequest, labelKey: 'task.continue', promptKey: 'task.prompt.continue', descKey: 'task.desc.continue' },
  { icon: ClipboardCheck, labelKey: 'task.fixValidation', promptKey: 'task.prompt.fixValidation', descKey: 'task.desc.fixValidation' },
  { icon: FlaskConical, labelKey: 'task.addTests', promptKey: 'task.prompt.addTests', descKey: 'task.desc.addTests' },
  { icon: Wrench, labelKey: 'task.refactor', promptKey: 'task.prompt.refactor', descKey: 'task.desc.refactor' },
  { icon: BookOpen, labelKey: 'task.docsProgress', promptKey: 'task.prompt.docsProgress', descKey: 'task.desc.docsProgress' },
  { icon: FileSearch, labelKey: 'task.localGate', promptKey: 'task.prompt.localGate', descKey: 'task.desc.localGate' },
  { icon: CalendarCheck, labelKey: 'task.weeklyCheck', promptKey: 'task.prompt.weeklyCheck', descKey: 'task.desc.weeklyCheck' },
] satisfies Array<{ icon: typeof BookOpen; labelKey: TranslationKey; promptKey: TranslationKey; descKey: TranslationKey }>

function TaskLauncher() {
  const setInput = useChatStore((s) => s.setInput)
  const { t } = useTranslation()
  const templates = useMemo(() => taskLauncherTemplates.map(({ icon: Icon, labelKey, promptKey, descKey }) => ({
    Icon,
    labelKey,
    label: t(labelKey),
    prompt: t(promptKey),
    desc: t(descKey),
  })), [t])

  const selectTemplate = useCallback((prompt: string) => {
    setInput(prompt)
    document.dispatchEvent(new CustomEvent('alaric-focus-input'))
  }, [setInput])

  return (
    <div className="mx-auto flex min-h-[360px] w-full max-w-3xl flex-col items-center justify-center px-5 py-10 text-center">
      <div className="text-2xl font-semibold mb-2" style={{ color: 'var(--text)' }}>
        Alaric
      </div>
      <div className="text-sm mb-7 max-w-md leading-relaxed" style={{ color: 'var(--text2)' }}>
        {t('task.launcherHint')}
      </div>
      <div className="grid w-full grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-3">
        {templates.map(({ Icon, labelKey, label, prompt, desc }) => (
          <TaskLauncherCard
            key={labelKey}
            Icon={Icon}
            label={label}
            prompt={prompt}
            desc={desc}
            onSelect={selectTemplate}
          />
        ))}
      </div>
    </div>
  )
}

export default memo(TaskLauncher)

const TaskLauncherCard = memo(function TaskLauncherCard({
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
      className="flex min-h-20 flex-col items-start justify-start gap-1.5 rounded-lg px-3.5 py-3 text-left text-xs transition-colors hover:bg-[var(--bg3)]"
      style={{ background: 'var(--bg2)', color: 'var(--text)', border: '1px solid var(--border)' }}
    >
      <span className="flex items-center gap-2 font-medium">
        <Icon size={14} style={{ color: 'var(--text2)' }} />
        {label}
      </span>
      <span className="leading-relaxed" style={{ color: 'var(--text2)' }}>{desc}</span>
    </button>
  )
})
