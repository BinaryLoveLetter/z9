import { useChatStore } from '../../store/chatStore'

export default function StatusBar() {
  const running = useChatStore((s) => s.running)
  const turnCount = useChatStore((s) => s.turnCount)

  return (
    <footer className="h-6 flex items-center px-3 text-xs shrink-0 border-t"
      style={{ background: 'var(--bg2)', color: 'var(--text2)', borderColor: 'var(--border)' }}>
      <div className="flex items-center gap-3">
        <span className="flex items-center gap-1">
          <span className="w-1.5 h-1.5 rounded-full" style={{ background: running ? 'var(--green)' : 'var(--text2)' }} />
          {running ? 'Running' : 'Idle'}
        </span>
        {turnCount > 0 && <span>Turn {turnCount}/50</span>}
      </div>
      <div className="ml-auto flex items-center gap-2">
        <span>? 帮助</span>
      </div>
    </footer>
  )
}
