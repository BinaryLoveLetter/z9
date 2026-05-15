import { Bug, Puzzle, Palette, FlaskConical, FileSearch, BookOpen } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'

const templates = [
  { icon: Bug, label: 'Bug 修复', prompt: '帮我修复以下 Bug：', color: 'var(--red)' },
  { icon: Puzzle, label: '新功能', prompt: '帮我实现以下功能：', color: 'var(--green)' },
  { icon: Palette, label: 'UI 改进', prompt: '帮我优化以下 UI：', color: 'var(--purple)' },
  { icon: FlaskConical, label: '测试', prompt: '帮我编写以下测试：', color: 'var(--orange)' },
  { icon: FileSearch, label: '代码审查', prompt: '帮我审查以下代码：', color: 'var(--accent)' },
  { icon: BookOpen, label: '文档', prompt: '帮我编写以下文档：', color: 'var(--text2)' },
]

export default function TaskLauncher() {
  const setInput = useChatStore((s) => s.setInput)

  return (
    <div className="flex flex-col items-center justify-center py-12 px-4">
      <div className="text-lg font-bold mb-1" style={{ color: 'var(--text)' }}>
        Alaric
      </div>
      <div className="text-sm mb-6" style={{ color: 'var(--text2)' }}>
        你的 AI 编程智能体，可以直接描述任务开始
      </div>
      <div className="flex flex-wrap justify-center gap-2 max-w-xl">
        {templates.map(({ icon: Icon, label, prompt, color }) => (
          <button
            key={label}
            onClick={() => { setInput(prompt); document.dispatchEvent(new CustomEvent('alaric-focus-input')) }}
            className="flex items-center gap-2 px-3 py-2 rounded-full text-xs font-medium transition-all hover:scale-105"
            style={{ background: 'var(--bg2)', color, border: `1px solid var(--border)` }}
          >
            <Icon size={14} />
            {label}
          </button>
        ))}
      </div>
    </div>
  )
}
