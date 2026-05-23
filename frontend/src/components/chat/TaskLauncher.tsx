import { Bug, Puzzle, Palette, FlaskConical, FileSearch, BookOpen } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'

const templates = [
  { icon: Bug, label: 'Bug 修复', prompt: '帮我修复以下 Bug：' },
  { icon: Puzzle, label: '新功能', prompt: '帮我实现以下功能：' },
  { icon: Palette, label: 'UI 改进', prompt: '帮我优化以下 UI：' },
  { icon: FlaskConical, label: '测试', prompt: '帮我编写以下测试：' },
  { icon: FileSearch, label: '代码审查', prompt: '帮我审查以下代码：' },
  { icon: BookOpen, label: '文档', prompt: '帮我编写以下文档：' },
]

export default function TaskLauncher() {
  const setInput = useChatStore((s) => s.setInput)

  return (
    <div className="flex min-h-[360px] flex-col items-center justify-center px-5 py-10 text-center">
      <div className="text-xl font-semibold mb-2" style={{ color: 'var(--text)' }}>
        Alaric
      </div>
      <div className="text-sm mb-7 max-w-md leading-relaxed" style={{ color: 'var(--text2)' }}>
        你的 AI 编程伙伴，可以直接描述任务开始
      </div>
      <div className="grid w-full max-w-xl grid-cols-2 gap-2 sm:grid-cols-3">
        {templates.map(({ icon: Icon, label, prompt }) => (
          <button
            key={label}
            onClick={() => { setInput(prompt); document.dispatchEvent(new CustomEvent('alaric-focus-input')) }}
            className="flex items-center justify-center gap-2 rounded-md px-3 py-2.5 text-xs font-medium transition-colors hover:bg-[var(--bg3)]"
            style={{ background: 'var(--bg2)', color: 'var(--text)', border: '1px solid var(--border)' }}
          >
            <Icon size={14} style={{ color: 'var(--text2)' }} />
            {label}
          </button>
        ))}
      </div>
    </div>
  )
}
