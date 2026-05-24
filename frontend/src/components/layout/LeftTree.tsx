import { useState, useEffect } from 'react'
import { useSettingsStore } from '../../store/settingsStore'
import { useSessionStore } from '../../store/sessionStore'
import { useChatStore } from '../../store/chatStore'
import type { Session } from '../../types/session'
import { api } from '../../services/api'
import { appConfirm } from '../common/AppDialog'
import { readJSONArray, writeJSON } from '../../utils/storage'
import { toSession, type SessionResponse } from '../../types/session'
import {
  MessageSquare, FolderGit2, GitBranch, Target,
  Bug, Terminal, Zap, Bot, Brain, Plug, BookOpen,
  DollarSign, Code2, FileText, Activity, Clock, Key, Shield,
  ChevronRight, ChevronDown, Plus, Search, Archive, Undo, Trash2,
} from 'lucide-react'

const NAV_ITEMS = [
  { id: 'sessions', icon: MessageSquare, label: '会话' },
  { id: 'workspace', icon: FolderGit2, label: '工作区', children: [
    { id: 'workspace', icon: FolderGit2, label: '文件浏览' },
    { id: 'changes', icon: GitBranch, label: 'Git 变更' },
  ]},
  { id: 'goals', icon: Target, label: '目标', children: [
    { id: 'goal', icon: Target, label: 'Goal 追踪' },
  ]},
  { id: 'tools', icon: Terminal, label: '工具', children: [
    { id: 'diagnostics', icon: Bug, label: '诊断' },
    { id: 'commands', icon: Terminal, label: '命令' },
    { id: 'agents', icon: Bot, label: 'Agent' },
    { id: 'events', icon: Zap, label: '事件' },
  ]},
  { id: 'memory', icon: Brain, label: '记忆', children: [
    { id: 'memory', icon: Brain, label: '记忆管理' },
    { id: 'mcp', icon: Plug, label: 'MCP 插件' },
    { id: 'chronicle', icon: BookOpen, label: '故事线' },
  ]},
  { id: 'more', icon: Activity, label: '更多', children: [
    { id: 'automation', icon: Clock, label: '自动化' },
    { id: 'vault', icon: Key, label: '凭证' },
    { id: 'environment', icon: Shield, label: '环境' },
    { id: 'review', icon: FileText, label: '工作报告' },
    { id: 'cost', icon: DollarSign, label: '成本' },
    { id: 'snippets', icon: Code2, label: '片段' },
    { id: 'transcript', icon: FileText, label: '记录' },
    { id: 'status', icon: Activity, label: '状态' },
  ]},
]

export default function LeftTree() {
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
  const setSidebarTab = useSettingsStore((s) => s.setSidebarTab)
  const { sessions, currentSessionId, setSessions, setCurrentSession } = useSessionStore()
  const [search, setSearch] = useState('')
  const [showAllSessions, setShowAllSessions] = useState(false)
  const [expanded, setExpanded] = useState<Set<string>>(new Set(['sessions', 'workspace']))
  const [showArchived, setShowArchived] = useState(false)
  const [archivedIds, setArchivedIds] = useState<string[]>(() => readJSONArray<string>('alaric-archived'))

  const toggleArchive = (id: string) => {
    setArchivedIds((p) => {
      const n = p.includes(id) ? p.filter((x) => x !== id) : [...p, id]
      writeJSON('alaric-archived', n)
      return n
    })
  }

  useEffect(() => {
    api.get<SessionResponse[]>('/sessions')
      .then((d) => {
        if (Array.isArray(d)) setSessions(d.map(toSession))
      })
      .catch(() => undefined)
  }, [setSessions])

  useEffect(() => {
    const activeGroup = NAV_ITEMS.find((g) => g.children?.some((c) => c.id === sidebarTab))
    if (!activeGroup) return
    setExpanded((prev) => {
      const next = new Set<string>(['sessions'])
      next.add(activeGroup.id)
      if (prev.has('sessions')) next.add('sessions')
      return next
    })
  }, [sidebarTab])

  const toggle = (id: string) => setExpanded((p) => {
    const n = new Set(p)
    if (n.has(id)) n.delete(id)
    else n.add(id)
    return n
  })

  const filtered = sessions.filter((s: Session) => {
    const archived = archivedIds.includes(s.id)
    if (!showArchived && archived) return false
    if (showArchived && !archived) return false
    return s.title.toLowerCase().includes(search.toLowerCase())
  })
  const visibleSessions = search ? filtered : filtered.slice(0, showAllSessions ? filtered.length : 8)

  return (
    <aside className="w-[204px] shrink-0 border-r flex flex-col overflow-y-auto text-xs" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <div className="p-2 space-y-1 border-b" style={{ borderColor: 'var(--border)' }}>
        <button
          onClick={() => {
            document.dispatchEvent(new CustomEvent('alaric-new-session'))
            useChatStore.getState().clearMessages()
          }}
          className="w-full flex items-center gap-2 px-2 py-1.5 rounded transition-colors hover:opacity-80"
          style={{ color: 'var(--text)' }}
        >
          <Plus size={14} /> 新会话
        </button>
      </div>

      {expanded.has('sessions') && (
        <div className="px-2 pt-1">
          <div className="flex items-center gap-1.5 px-2 py-1 rounded" style={{ background: 'var(--bg3)' }}>
            <Search size={10} style={{ color: 'var(--text2)' }} />
            <input
              className="flex-1 bg-transparent border-none outline-none text-xs"
              style={{ color: 'var(--text)' }}
              placeholder="搜索..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
            />
          </div>
        </div>
      )}

      {expanded.has('sessions') && (
        <div className="flex-1 overflow-y-auto px-2 py-1 space-y-0.5">
          {sessions.some((s) => archivedIds.includes(s.id)) && (
            <button
              onClick={() => setShowArchived(!showArchived)}
              className="w-full flex items-center gap-1.5 px-2 py-1 rounded text-xs"
              style={{ color: showArchived ? 'var(--accent)' : 'var(--text2)' }}
            >
              <Archive size={10} />
              {showArchived ? '返回活动' : `已归档 (${sessions.filter((s) => archivedIds.includes(s.id)).length})`}
            </button>
          )}
          {visibleSessions.map((s) => (
            <button
              key={s.id}
              onClick={() => setCurrentSession(s.id)}
              className="w-full text-left px-2 py-1.5 rounded text-xs transition-colors group flex items-center"
              style={{ background: s.id === currentSessionId ? 'var(--bg3)' : 'transparent', color: s.id === currentSessionId ? 'var(--text)' : 'var(--text2)' }}
            >
              <span className="flex-1 truncate">{s.title || 'Untitled'}</span>
              <span className="text-xs opacity-0 group-hover:opacity-100 transition-opacity flex items-center gap-0.5 ml-1" style={{ fontSize: '9px' }}>
                <button onClick={(e) => { e.stopPropagation(); toggleArchive(s.id) }} style={{ color: archivedIds.includes(s.id) ? 'var(--green)' : 'var(--text2)' }}>
                  {archivedIds.includes(s.id) ? <Undo size={9} /> : <Archive size={9} />}
                </button>
                <button
                  onClick={async (e) => {
                    e.stopPropagation()
                    if (!(await appConfirm(`删除 "${s.title || 'Untitled'}"？`, '删除'))) return
                    try {
                      await api.delete('/session?id=' + s.id)
                      setSessions(sessions.filter((x) => x.id !== s.id))
                      if (s.id === currentSessionId) useChatStore.getState().clearMessages()
                    } catch { /* ignore */ }
                  }}
                  style={{ color: 'var(--red)' }}
                >
                  <Trash2 size={9} />
                </button>
              </span>
            </button>
          ))}
          {!search && filtered.length > 8 && (
            <button
              onClick={() => setShowAllSessions((v) => !v)}
              className="w-full mt-1 py-1.5 rounded text-xs transition-colors"
              style={{ color: 'var(--text2)' }}
            >
              {showAllSessions ? '收起会话' : `查看更多会话 (${filtered.length - 8})`}
            </button>
          )}
        </div>
      )}

      <div className={`${expanded.has('sessions') ? 'border-t' : 'flex-1'} py-1`} style={{ borderColor: 'var(--border)' }}>
        {NAV_ITEMS.filter((g) => g.id !== 'sessions').map((g) => (
          <div key={g.id}>
            <button
              onClick={() => {
                if (g.children) toggle(g.id)
                else setSidebarTab(g.id)
              }}
              className="w-full flex items-center gap-1 px-2.5 py-1.5 text-xs font-medium transition-colors hover:bg-[var(--bg3)]"
              style={{ color: expanded.has(g.id) || sidebarTab === g.id ? 'var(--text)' : 'var(--text2)' }}
              title={g.label}
            >
              {g.children ? (expanded.has(g.id) ? <ChevronDown size={10} /> : <ChevronRight size={10} />) : <span className="w-2.5" />}
              <g.icon size={12} />
              <span className="truncate">{g.label}</span>
            </button>
            {g.children && expanded.has(g.id) && g.children.map((c) => (
              <button
                key={c.id}
                onClick={() => setSidebarTab(c.id)}
                className="w-full flex items-center gap-1 pl-8 pr-2 py-1.5 text-xs transition-colors rounded-sm"
                style={{ color: sidebarTab === c.id ? 'var(--accent)' : 'var(--text2)', background: sidebarTab === c.id ? 'var(--bg3)' : 'transparent' }}
              >
                <c.icon size={12} />
                <span>{c.label}</span>
              </button>
            ))}
          </div>
        ))}
      </div>
    </aside>
  )
}
