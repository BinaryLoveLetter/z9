import { Send, Square } from 'lucide-react'
import type { RefObject } from 'react'

interface ComposerInputBarProps {
  textareaRef: RefObject<HTMLTextAreaElement | null>
  value: string
  disabled: boolean
  hasOpenTabs: boolean
  messageCount: number
  onChange: (e: React.ChangeEvent<HTMLTextAreaElement>) => void
  onKeyDown: (e: React.KeyboardEvent) => void
  onAbort: () => void
  onSend: () => void
}

export default function ComposerInputBar({
  textareaRef,
  value,
  disabled,
  hasOpenTabs,
  messageCount,
  onChange,
  onKeyDown,
  onAbort,
  onSend,
}: ComposerInputBarProps) {
  return (
    <div className="flex items-end gap-2 rounded-lg p-2 m-2" style={{ background: 'var(--bg3)' }}>
      <textarea
        ref={textareaRef}
        value={value}
        onChange={onChange}
        onKeyDown={onKeyDown}
        placeholder={disabled ? '处理中...' : hasOpenTabs ? '编辑代码或输入指令... (Ctrl+Enter 发送)' : messageCount > 0 ? '继续对话... (Shift+Enter 换行)' : '描述任务，例如：帮我写一个 HTTP 服务...'}
        disabled={disabled}
        rows={hasOpenTabs ? 1 : 3}
        className="flex-1 bg-transparent border-none outline-none resize-none text-sm"
        style={{ color: 'var(--text)' }}
      />
      <div className="flex items-center gap-1">
        {disabled ? (
          <button onClick={onAbort} className="p-1.5 rounded transition-colors"
            style={{ background: 'var(--red)', color: '#fff' }}>
            <Square size={14} fill="#fff" />
          </button>
        ) : (
          <button onClick={onSend} className="p-1.5 rounded transition-colors"
            style={{ background: value.trim() || hasOpenTabs ? 'var(--accent)' : 'var(--bg3)', color: value.trim() || hasOpenTabs ? '#fff' : 'var(--text2)' }}>
            <Send size={14} />
          </button>
        )}
      </div>
    </div>
  )
}
