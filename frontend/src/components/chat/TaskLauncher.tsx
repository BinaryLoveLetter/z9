import { BookOpen, CalendarCheck, ClipboardCheck, FileSearch, FlaskConical, GitPullRequest, Wrench } from 'lucide-react'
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

export default function TaskLauncher() {
  const setInput = useChatStore((s) => s.setInput)
  const { t } = useTranslation()

  return (
    <div className="flex min-h-[360px] flex-col items-center justify-center px-5 py-10 text-center">
      <div className="text-xl font-semibold mb-2" style={{ color: 'var(--text)' }}>
        Alaric
      </div>
      <div className="text-sm mb-7 max-w-md leading-relaxed" style={{ color: 'var(--text2)' }}>
        {t('task.launcherHint')}
      </div>
      <div className="grid w-full max-w-xl grid-cols-2 gap-2 sm:grid-cols-3">
        {taskLauncherTemplates.map(({ icon: Icon, labelKey, promptKey, descKey }) => (
          <button
            key={labelKey}
            onClick={() => { setInput(t(promptKey)); document.dispatchEvent(new CustomEvent('alaric-focus-input')) }}
            className="flex min-h-20 flex-col items-start justify-start gap-1 rounded-md px-3 py-2.5 text-left text-xs transition-colors hover:bg-[var(--bg3)]"
            style={{ background: 'var(--bg2)', color: 'var(--text)', border: '1px solid var(--border)' }}
          >
            <span className="flex items-center gap-2 font-medium">
              <Icon size={14} style={{ color: 'var(--text2)' }} />
              {t(labelKey)}
            </span>
            <span className="leading-relaxed" style={{ color: 'var(--text2)' }}>{t(descKey)}</span>
          </button>
        ))}
      </div>
    </div>
  )
}
