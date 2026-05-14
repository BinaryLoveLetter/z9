import { useState, useEffect, useCallback } from 'react'
import { Search } from 'lucide-react'

interface CommandItem {
  id: string
  label: string
  kind: string
  action: () => void
}

export default function CommandCenter() {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [index, setIndex] = useState(0)

  const toggle = useCallback(() => setOpen((v) => !v), [])

  useEffect(() => {
    const handler = () => toggle()
    document.addEventListener('z9-open-command-center', handler)
    return () => document.removeEventListener('z9-open-command-center', handler)
  }, [toggle])

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
        e.preventDefault()
        toggle()
      }
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  }, [toggle])

  const items: CommandItem[] = [
    { id: 'new-session', label: '新会话', kind: '会话', action: () => { setOpen(false) } },
    { id: 'toggle-theme', label: '切换主题', kind: '设置', action: () => { setOpen(false) } },
    { id: 'toggle-inspector', label: '切换检查器', kind: '视图', action: () => { setOpen(false) } },
    { id: 'toggle-terminal', label: '切换终端', kind: '视图', action: () => { setOpen(false) } },
    { id: 'help', label: '快捷键帮助', kind: '帮助', action: () => { setOpen(false) } },
  ]

  const filtered = items.filter((item) =>
    item.label.toLowerCase().includes(query.toLowerCase())
  )

  useEffect(() => { setIndex(0) }, [query])

  const execute = (item: CommandItem) => item.action()

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') { e.preventDefault(); setIndex((i) => Math.min(i + 1, filtered.length - 1)) }
    if (e.key === 'ArrowUp') { e.preventDefault(); setIndex((i) => Math.max(i - 1, 0)) }
    if (e.key === 'Enter' && filtered[index]) { execute(filtered[index]) }
    if (e.key === 'Escape') setOpen(false)
  }

  if (!open) return null

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center pt-[15vh]"
      style={{ background: 'rgba(0,0,0,0.5)' }}
      onClick={() => setOpen(false)}>
      <div className="w-[560px] max-h-[400px] rounded-xl overflow-hidden shadow-2xl"
        style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }}
        onClick={(e) => e.stopPropagation()}>
        <div className="flex items-center gap-2 px-4 py-3 border-b" style={{ borderColor: 'var(--border)' }}>
          <Search size={16} style={{ color: 'var(--text2)' }} />
          <input
            autoFocus
            className="flex-1 bg-transparent border-none outline-none text-sm"
            style={{ color: 'var(--text)' }}
            placeholder="搜索命令、会话、文件..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
          />
        </div>
        <div className="overflow-y-auto max-h-[300px] p-2">
          {filtered.map((item, i) => (
            <button
              key={item.id}
              className={`w-full flex items-center gap-3 px-3 py-2 rounded text-sm text-left transition-colors ${i === index ? 'bg-[var(--bg3)]' : ''}`}
              style={{ color: i === index ? 'var(--accent)' : 'var(--text)' }}
              onMouseEnter={() => setIndex(i)}
              onClick={() => execute(item)}
            >
              <span className="text-xs px-1.5 py-0.5 rounded" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
                {item.kind}
              </span>
              {item.label}
            </button>
          ))}
          {filtered.length === 0 && (
            <div className="text-center py-6 text-sm" style={{ color: 'var(--text2)' }}>无匹配结果</div>
          )}
        </div>
      </div>
    </div>
  )
}
