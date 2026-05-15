import { useWorkspaceStore } from '../../store/workspaceStore'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { Sparkles, FileText, TestTube, GitBranch, Lightbulb } from 'lucide-react'

interface Hint {
  icon: typeof Sparkles
  text: string
  prompt: string
  color: string
}

export default function ContextHints() {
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
  const hasWarnings = diagnostics.some((d) => d.severity === 'warning')

  const hints: Hint[] = []

  // Unsaved changes → offer to commit
  if (unsavedTabs.length > 0) {
    hints.push({
      icon: GitBranch,
      text: `${unsavedTabs.length} 个文件未保存`,
      prompt: `帮我总结一下当前的改动并生成 commit message`,
      color: 'var(--orange)',
    })
  }

  // Test + source opened together → offer to write tests
  if (testFiles.length > 0 && sourceFiles.length > 0) {
    hints.push({
      icon: TestTube,
      text: '代码 + 测试已打开',
      prompt: `帮我运行测试并检查覆盖率`,
      color: 'var(--purple)',
    })
  }

  // Errors present → offer to fix
  if (hasErrors) {
    hints.push({
      icon: Lightbulb,
      text: `${diagnostics.filter((d) => d.severity === 'error').length} 个诊断错误`,
      prompt: `帮我修复当前文件的诊断错误`,
      color: 'var(--red)',
    })
  }

  // Single file open → offer code review
  if (tabs.length === 1 && sourceFiles.length === 1) {
    hints.push({
      icon: FileText,
      text: `正在编辑 ${tabs[0][0]}`,
      prompt: `帮我审查 ${tabs[0][0]} 的代码质量`,
      color: 'var(--accent)',
    })
  }

  // Multiple files → offer refactor
  if (sourceFiles.length >= 3) {
    hints.push({
      icon: Sparkles,
      text: `${sourceFiles.length} 个源文件已打开`,
      prompt: `帮我分析这 ${sourceFiles.length} 个文件的依赖关系并提出重构建议`,
      color: 'var(--green)',
    })
  }

  if (hints.length === 0) return null

  return (
    <div className="flex items-center gap-1.5 px-3 py-1.5 overflow-x-auto" style={{ borderTop: '1px solid var(--border)' }}>
      <span className="text-xs shrink-0" style={{ color: 'var(--text2)', fontSize: '10px' }}>
        💡 嗅探到:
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
