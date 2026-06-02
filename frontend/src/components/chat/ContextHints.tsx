import { memo, useCallback, useMemo } from 'react'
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

type WorkspaceState = ReturnType<typeof useWorkspaceStore.getState>
type Translate = ReturnType<typeof useTranslation>['t']

function ContextHints() {
  const { t } = useTranslation()
  const enabled = useSettingsStore((s) => s.contextHintsEnabled)
  const openTabs = useWorkspaceStore((s) => s.openTabs)
  const diagnostics = useWorkspaceStore((s) => s.diagnostics)
  const setInput = useChatStore((s) => s.setInput)
  const hints = useMemo(
    () => buildContextHints({ enabled, openTabs, diagnostics, t }),
    [diagnostics, enabled, openTabs, t],
  )
  const selectHint = useCallback((prompt: string) => setInput(prompt), [setInput])

  if (hints.length === 0) return null

  return (
    <div className="flex items-center gap-1.5 px-3 py-1.5 overflow-x-auto" style={{ borderTop: '1px solid var(--border)' }}>
      <span className="text-xs shrink-0" style={{ color: 'var(--text2)', fontSize: '10px' }}>
        {t('hint.sniffing')}
      </span>
      {hints.slice(0, 3).map((hint) => (
        <ContextHintButton key={`${hint.text}-${hint.prompt}`} hint={hint} onSelect={selectHint} />
      ))}
    </div>
  )
}

export default memo(ContextHints)

function buildContextHints({
  enabled,
  openTabs,
  diagnostics,
  t,
}: {
  enabled: boolean
  openTabs: WorkspaceState['openTabs']
  diagnostics: WorkspaceState['diagnostics']
  t: Translate
}) {
  if (!enabled) return []

  const tabs = Object.entries(openTabs)
  if (tabs.length === 0) return []

  const unsavedTabs = tabs.filter(([, tab]) => !tab.saved)
  const testFiles = tabs.filter(([name]) => name.includes('_test.') || name.includes('.test.'))
  const sourceFiles = tabs.filter(([name]) => !name.includes('_test.') && !name.includes('.test.'))
  const errorCount = diagnostics.filter((d) => d.severity === 'error').length
  const hints: Hint[] = []

  if (unsavedTabs.length > 0) {
    hints.push({
      icon: GitBranch,
      text: t('hint.unsavedFiles', { count: unsavedTabs.length }),
      prompt: t('hint.commitPrompt'),
      color: 'var(--orange)',
    })
  }

  if (testFiles.length > 0 && sourceFiles.length > 0) {
    hints.push({
      icon: TestTube,
      text: t('hint.codeAndTest'),
      prompt: t('hint.testPrompt'),
      color: 'var(--purple)',
    })
  }

  if (errorCount > 0) {
    hints.push({
      icon: Lightbulb,
      text: t('hint.diagErrors', { count: errorCount }),
      prompt: t('hint.fixErrorsPrompt'),
      color: 'var(--red)',
    })
  }

  if (tabs.length === 1 && sourceFiles.length === 1) {
    hints.push({
      icon: FileText,
      text: t('hint.editing', { file: tabs[0][0] }),
      prompt: t('hint.editPrompt', { file: tabs[0][0] }),
      color: 'var(--accent)',
    })
  }

  if (sourceFiles.length >= 3) {
    hints.push({
      icon: Sparkles,
      text: t('hint.sourceFilesOpen', { count: sourceFiles.length }),
      prompt: t('hint.refactorPrompt', { count: sourceFiles.length }),
      color: 'var(--green)',
    })
  }

  return hints
}

const ContextHintButton = memo(function ContextHintButton({
  hint,
  onSelect,
}: {
  hint: Hint
  onSelect: (prompt: string) => void
}) {
  const Icon = hint.icon
  return (
    <button
      onClick={() => onSelect(hint.prompt)}
      className="flex items-center gap-1 px-2 py-0.5 rounded-full text-xs shrink-0 transition-colors hover:opacity-80"
      style={{ background: 'var(--bg3)', color: hint.color, fontSize: '10px' }}>
      <Icon size={9} />
      {hint.text}
    </button>
  )
})
