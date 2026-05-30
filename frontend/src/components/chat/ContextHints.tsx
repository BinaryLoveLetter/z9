import { useWorkspaceStore } from '../../store/workspaceStore'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { useTranslation } from '../../i18n'
import { Sparkles, FileText, TestTube, GitBranch, Lightbulb } from 'lucide-react'

interface Hint {
  icon: typeof Sparkles
  text: string
  prompt: string
  color: string
}

export default function ContextHints() {
  const { t } = useTranslation()
  const enabled = useSettingsStore((s) => s.contextHintsEnabled)
  const { openTabs, diagnostics } = useWorkspaceStore()
  const setInput = useChatStore((s) => s.setInput)

  if (!enabled) return null

  const tabs = Object.entries(openTabs)
  if (tabs.length === 0) return null

  const unsavedTabs = tabs.filter(([, t]) => !t.saved)
  const testFiles = tabs.filter(([name]) => name.includes('_test.') || name.includes('.test.'))
  const sourceFiles = tabs.filter(([name]) => !name.includes('_test.') && !name.includes('.test.'))
  const hasErrors = diagnostics.some((d) => d.severity === 'error')
  const hints: Hint[] = []

  // Unsaved changes → offer to commit
  if (unsavedTabs.length > 0) {
    hints.push({
      icon: GitBranch,
      text: t('hint.unsavedFiles', { count: unsavedTabs.length }),
      prompt: t('hint.commitPrompt'),
      color: 'var(--orange)',
    })
  }

  // Test + source opened together → offer to write tests
  if (testFiles.length > 0 && sourceFiles.length > 0) {
    hints.push({
      icon: TestTube,
      text: t('hint.codeAndTest'),
      prompt: t('hint.testPrompt'),
      color: 'var(--purple)',
    })
  }

  // Errors present → offer to fix
  if (hasErrors) {
    hints.push({
      icon: Lightbulb,
      text: t('hint.diagErrors', { count: diagnostics.filter((d) => d.severity === 'error').length }),
      prompt: t('hint.fixErrorsPrompt'),
      color: 'var(--red)',
    })
  }

  // Single file open → offer code review
  if (tabs.length === 1 && sourceFiles.length === 1) {
    hints.push({
      icon: FileText,
      text: t('hint.editing', { file: tabs[0][0] }),
      prompt: t('hint.editPrompt', { file: tabs[0][0] }),
      color: 'var(--accent)',
    })
  }

  // Multiple files → offer refactor
  if (sourceFiles.length >= 3) {
    hints.push({
      icon: Sparkles,
      text: t('hint.sourceFilesOpen', { count: sourceFiles.length }),
      prompt: t('hint.refactorPrompt', { count: sourceFiles.length }),
      color: 'var(--green)',
    })
  }

  if (hints.length === 0) return null

  return (
    <div className="flex items-center gap-1.5 px-3 py-1.5 overflow-x-auto" style={{ borderTop: '1px solid var(--border)' }}>
      <span className="text-xs shrink-0" style={{ color: 'var(--text2)', fontSize: '10px' }}>
        {t('hint.sniffing')}
      </span>
      {hints.slice(0, 3).map((hint, i) => {
        const Icon = hint.icon
        return (
          <button
            key={i}
            onClick={() => setInput(hint.prompt)}
            className="flex items-center gap-1 px-2 py-0.5 rounded-full text-xs shrink-0 transition-colors hover:opacity-80"
            style={{ background: 'var(--bg3)', color: hint.color, fontSize: '10px' }}>
            <Icon size={9} />
            {hint.text}
          </button>
        )
      })}
    </div>
  )
}
