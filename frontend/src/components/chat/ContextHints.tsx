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
  const visibleHints = useMemo(() => hints.slice(0, 3), [hints])
  const selectHint = useCallback((prompt: string) => setInput(prompt), [setInput])

  if (visibleHints.length === 0) return null

  return (
    <div className="hidden items-center gap-1.5 overflow-x-auto px-3 py-0.5 sm:flex" style={{ borderTop: '1px solid var(--border)' }}>
      <span className="hidden shrink-0 text-xs sm:inline" style={{ color: 'var(--text2)', fontSize: '10px' }}>
        {t('hint.sniffing')}
      </span>
      {visibleHints.map((hint) => (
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

  const tabStats = tabs.reduce((stats, [name, tab]) => {
    const isTestFile = name.includes('_test.') || name.includes('.test.')
    if (!tab.saved) stats.unsavedCount += 1
    if (isTestFile) {
      stats.testCount += 1
    } else {
      stats.sourceCount += 1
      if (!stats.firstSourceFile) stats.firstSourceFile = name
    }
    return stats
  }, { firstSourceFile: '', sourceCount: 0, testCount: 0, unsavedCount: 0 })
  const errorCount = diagnostics.reduce((count, diagnostic) => diagnostic.severity === 'error' ? count + 1 : count, 0)
  const hints: Hint[] = []

  if (tabStats.unsavedCount > 0) {
    hints.push({
      icon: GitBranch,
      text: t('hint.unsavedFiles', { count: tabStats.unsavedCount }),
      prompt: t('hint.commitPrompt'),
      color: 'var(--orange)',
    })
  }

  if (tabStats.testCount > 0 && tabStats.sourceCount > 0) {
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

  if (tabs.length === 1 && tabStats.sourceCount === 1) {
    hints.push({
      icon: FileText,
      text: t('hint.editing', { file: tabs[0][0] }),
      prompt: t('hint.editPrompt', { file: tabStats.firstSourceFile }),
      color: 'var(--accent)',
    })
  }

  if (tabStats.sourceCount >= 3) {
    hints.push({
      icon: Sparkles,
      text: t('hint.sourceFilesOpen', { count: tabStats.sourceCount }),
      prompt: t('hint.refactorPrompt', { count: tabStats.sourceCount }),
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
  const handleSelect = useCallback(() => onSelect(hint.prompt), [hint.prompt, onSelect])
  return (
    <button
      type="button"
      aria-label={hint.text}
      onClick={handleSelect}
      title={hint.text}
      className="ui-focus-ring flex min-h-6 shrink-0 items-center gap-1 rounded-md px-2 py-0.5 text-xs transition-colors hover:bg-[var(--bg3)]"
      style={{ background: 'var(--bg3)', color: hint.color, fontSize: '10px' }}>
      <Icon size={9} />
      <span className="hidden sm:inline">{hint.text}</span>
    </button>
  )
})
