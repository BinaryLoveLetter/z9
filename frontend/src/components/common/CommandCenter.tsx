import { useState, useEffect, useCallback, useMemo } from 'react'
import { Search, MessageSquare, FolderGit2, Terminal, Target, File } from 'lucide-react'
import { useSessionStore } from '../../store/sessionStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { useSettingsStore } from '../../store/settingsStore'
import { api } from '../../services/api'

interface CommandItem {
  id: string
  label: string
  kind: string
  detail: string
  icon: typeof Search
  action: () => void
}

// Static commands always available
const staticCommands: CommandItem[] = [
  { id: 'new-session', label: '新会话', kind: '命令', detail: '', icon: MessageSquare, action: () => {} },
  { id: 'toggle-theme', label: '切换主题', kind: '命令', detail: '', icon: Terminal, action: () => {} },
  { id: 'toggle-inspector', label: '切换检查器', kind: '命令', detail: '', icon: Terminal, action: () => {} },
  { id: 'toggle-terminal', label: '切换终端', kind: '命令', detail: '', icon: Terminal, action: () => {} },
  { id: 'help', label: '快捷键帮助', kind: '命令', detail: '? 键打开', icon: Search, action: () => {} },
]

export default function CommandCenter() {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [index, setIndex] = useState(0)
  const [goalData, setGoalData] = useState<CommandItem[]>([])
  const [commandData, setCommandData] = useState<CommandItem[]>([])
  const [searchResults, setSearchResults] = useState<CommandItem[]>([])
  const sessions = useSessionStore((s) => s.sessions)
  const tree = useWorkspaceStore((s) => s.tree)

  const toggle = useCallback(() => setOpen((v) => !v), [])

  // FTS5 search
  useEffect(() => {
    if (!open || query.trim().length < 2) return
    const timer = setTimeout(() => {
      api.get<{ results?: Array<{ session_id: string; message_id: string; role: string; snippet: string; content: string; source?: string; reason?: string }> }>(`/search?q=${encodeURIComponent(query)}`)
        .then((data) => {
          if (data.results) {
            setSearchResults(data.results.map((r) => ({
              id: `mem-${r.message_id}`,
              label: r.snippet?.replace(/<mark>/g, '').replace(/<\/mark>/g, '') || r.content?.slice(0, 60) || '',
              kind: '记忆',
              detail: [r.role, r.reason || r.source].filter(Boolean).join(' · '),
              icon: Search,
              action: () => setOpen(false),
            })))
          }
        }).catch(() => setSearchResults([]))
    }, 300)
    return () => clearTimeout(timer)
  }, [query, open])

  useEffect(() => {
    if (open && query.trim().length >= 2) return
    const timer = setTimeout(() => setSearchResults([]), 0)
    return () => clearTimeout(timer)
  }, [open, query])

  // Load real data when opened
  useEffect(() => {
    if (!open) return
    // Goals
    api.get<{ goals?: Array<{ id: string; title: string; status: string }> }>('/status').then((data) => {
      if (data.goals) {
        setGoalData(data.goals.slice(0, 10).map((g) => ({
          id: `goal-${g.id}`,
          label: g.title,
          kind: 'Goal',
          detail: g.status,
          icon: Target,
          action: () => setOpen(false),
        })))
      }
    }).catch(() => {})
    // Commands
    api.get<{ commands?: Array<{ name: string; description: string }> }>('/status').then((data) => {
      if (data.commands) {
        setCommandData(data.commands.slice(0, 10).map((c) => ({
          id: `cmd-${c.name}`,
          label: c.name,
          kind: '命令',
          detail: c.description || '',
          icon: Terminal,
          action: () => setOpen(false),
        })))
      }
    }).catch(() => {})
  }, [open])

  const sessionData = useMemo(() => sessions.slice(0, 10).map((s) => ({
    id: `session-${s.id}`,
    label: s.title || 'Untitled',
    kind: '会话',
    detail: `${s.messageCount} 消息`,
    icon: MessageSquare,
    action: () => {
      useSessionStore.getState().setCurrentSession(s.id)
      setOpen(false)
    },
  })), [sessions])

  useEffect(() => {
    const handler = () => toggle()
    document.addEventListener('alaric-open-command-center', handler)
    return () => document.removeEventListener('alaric-open-command-center', handler)
  }, [toggle])

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key === 'k') { e.preventDefault(); toggle() }
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  }, [toggle])

  // Build workspace file items
  const workspaceData = useMemo(() => {
    const flatten = (entries: typeof tree, prefix = ''): CommandItem[] => {
      return entries.flatMap((e) => {
        const item: CommandItem = {
          id: `file-${e.path}`,
          label: e.name,
          kind: '文件',
          detail: prefix || e.path,
          icon: e.isDir ? FolderGit2 : File,
          action: () => setOpen(false),
        }
        if (e.children) return [item, ...flatten(e.children, e.path)]
        return [item]
      })
    }
    return flatten(tree).slice(0, 20)
  }, [tree])

  const allItems = useMemo(() =>
    [...staticCommands, ...commandData, ...sessionData, ...goalData, ...workspaceData, ...searchResults],
    [commandData, sessionData, goalData, workspaceData, searchResults]
  )

  const filtered = useMemo(() => {
    if (!query.trim()) return allItems.slice(0, 20)
    const q = query.toLowerCase()
    return allItems
      .filter((item) => item.label.toLowerCase().includes(q) || item.detail.toLowerCase().includes(q))
      .slice(0, 15)
  }, [allItems, query])

  useEffect(() => {
    const timer = setTimeout(() => setIndex(0), 0)
    return () => clearTimeout(timer)
  }, [query])

  const execute = (item: CommandItem) => {
    item.action()
    if (item.id === 'toggle-theme') useSettingsStore.getState().toggleTheme()
    if (item.id === 'toggle-inspector') useSettingsStore.getState().toggleInspector()
    if (item.id === 'toggle-terminal') useSettingsStore.getState().toggleTerminal()
    if (item.id === 'new-session') document.dispatchEvent(new CustomEvent('alaric-new-session'))
    if (item.id === 'help') document.dispatchEvent(new CustomEvent('alaric-toggle-help'))
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') { e.preventDefault(); setIndex((i) => Math.min(i + 1, filtered.length - 1)) }
    if (e.key === 'ArrowUp') { e.preventDefault(); setIndex((i) => Math.max(i - 1, 0)) }
    if (e.key === 'Enter' && filtered[index]) { execute(filtered[index]) }
    if (e.key === 'Escape') setOpen(false)
  }

  if (!open) return null

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center pt-[15vh] modal-overlay"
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
            placeholder="搜索会话、文件、命令、Goal..."
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
          />
        </div>
        <div className="overflow-y-auto max-h-[300px] p-2">
          {filtered.map((item, i) => {
            const Icon = item.icon
            return (
              <button
                key={item.id}
                className={`w-full flex items-center gap-3 px-3 py-2 rounded text-sm text-left transition-colors ${i === index ? 'bg-[var(--bg3)]' : ''}`}
                style={{ color: i === index ? 'var(--accent)' : 'var(--text)' }}
                onMouseEnter={() => setIndex(i)}
                onClick={() => execute(item)}
              >
                <Icon size={14} style={{ color: 'var(--text2)' }} />
                <span className="flex-1 truncate">{item.label}</span>
                {item.detail && (
                  <span className="text-xs truncate max-w-[120px]" style={{ color: 'var(--text2)' }}>{item.detail}</span>
                )}
                <span className="text-xs px-1.5 py-0.5 rounded" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
                  {item.kind}
                </span>
              </button>
            )
          })}
          {filtered.length === 0 && (
            <div className="text-center py-6 text-sm" style={{ color: 'var(--text2)' }}>无匹配结果</div>
          )}
        </div>
      </div>
    </div>
  )
}
