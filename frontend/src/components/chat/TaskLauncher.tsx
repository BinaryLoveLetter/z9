import { Bug, Puzzle, Palette, FlaskConical, FileSearch, BookOpen } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'
import { useTranslation, type TranslationKey } from '../../i18n'

const templates = [
  { icon: Bug, labelKey: 'task.bugfix', promptKey: 'task.prompt.bugfix' },
  { icon: Puzzle, labelKey: 'task.feature', promptKey: 'task.prompt.feature' },
  { icon: Palette, labelKey: 'task.ui', promptKey: 'task.prompt.ui' },
  { icon: FlaskConical, labelKey: 'task.test', promptKey: 'task.prompt.test' },
  { icon: FileSearch, labelKey: 'task.review', promptKey: 'task.prompt.review' },
  { icon: BookOpen, labelKey: 'task.docs', promptKey: 'task.prompt.docs' },
] satisfies Array<{ icon: typeof Bug; labelKey: TranslationKey; promptKey: TranslationKey }>

export default function TaskLauncher() {
  const setInput = useChatStore((s) => s.setInput)
  const { t } = useTranslation()

  return (
    <div className="flex min-h-[360px] flex-col items-center justify-center px-5 py-10 text-center">
      <div className="text-xl font-semibold mb-2" style={{ color: 'var(--text)' }}>
        Alaric
      </div>
      <div className="text-sm mb-7 max-w-md leading-relaxed" style={{ color: 'var(--text2)' }}>
        {t('app.tagline')}
      </div>
      <div className="grid w-full max-w-xl grid-cols-2 gap-2 sm:grid-cols-3">
        {templates.map(({ icon: Icon, labelKey, promptKey }) => (
          <button
            key={labelKey}
            onClick={() => { setInput(t(promptKey)); document.dispatchEvent(new CustomEvent('alaric-focus-input')) }}
            className="flex items-center justify-center gap-2 rounded-md px-3 py-2.5 text-xs font-medium transition-colors hover:bg-[var(--bg3)]"
            style={{ background: 'var(--bg2)', color: 'var(--text)', border: '1px solid var(--border)' }}
          >
            <Icon size={14} style={{ color: 'var(--text2)' }} />
            {t(labelKey)}
          </button>
        ))}
      </div>
    </div>
  )
}
