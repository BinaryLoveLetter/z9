import { useEffect, useState } from 'react'
import {
  MessageSquare, FolderGit2, GitBranch, Target,
  Bug, Terminal, Zap, Bot, Brain, Plug, BookOpen,
  DollarSign, Code2, FileText, Activity, Clock, Key, Shield,
  Plus, Search, Archive, Undo, Trash2,
} from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import { useSessionStore } from '../../store/sessionStore'
import { useChatStore } from '../../store/chatStore'
import type { Session } from '../../types/session'
import { api } from '../../services/api'
import { appConfirm } from '../common/AppDialog'
import { readJSONArray, writeJSON } from '../../utils/storage'
import { toSession, type SessionResponse } from '../../types/session'

type SectionId = 'sessions' | 'workspace' | 'tools' | 'memory' | 'more'

type Section = {
  id: SectionId
  icon: typeof MessageSquare
  label: string
  children?: Array<{ id: string; icon: typeof MessageSquare; label: string }>
}

const SECTIONS: Section[] = [
  { id: 'sessions', icon: MessageSquare, label: '会话' },
  {
    id: 'workspace',
    icon: FolderGit2,
    label: '工作区',
    children: [
      { id: 'workspace', icon: FolderGit2, label: '文件浏览' },
      { id: 'changes', icon: GitBranch, label: 'Git 变更' },
      { id: 'goal', icon: Target, label: '目标追踪' },
    ],
  },
  {
    id: 'tools',
    icon: Terminal,
    label: '工具',
    children: [
      { id: 'diagnostics', icon: Bug, label: '诊断' },
      { id: 'commands', icon: Terminal, label: '命令' },
      { id: 'agents', icon: Bot, label: 'Agent' },
      { id: 'events', icon: Zap, label: '事件' },
    ],
  },
  {
    id: 'memory',
    icon: Brain,
    label: '记忆',
    children: [
      { id: 'memory', icon: Brain, label: '记忆管理' },
      { id: 'mcp', icon: Plug, label: 'MCP 插件' },
      { id: 'chronicle', icon: BookOpen, label: '故事线' },
    ],
  },
  {
    id: 'more',
    icon: Activity,
    label: '更多',
    children: [
      { id: 'automation', icon: Clock, label: '自动化' },
      { id: 'vault', icon: Key, label: '凭证' },
      { id: 'environment', icon: Shield, label: '环境' },
      { id: 'review', icon: FileText, label: '工作报告' },
      { id: 'cost', icon: DollarSign, label: '成本' },
      { id: 'snippets', icon: Code2, label: '片段' },
      { id: 'transcript', icon: FileText, label: '记录' },
      { id: 'status', icon: Activity, label: '状态' },
    ],
  },
]

export default function LeftTree() {
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
  const setSidebarTab = useSettingsStore((s) => s.setSidebarTab)
  const { sessions, currentSessionId, setSessions, setCurrentSession } = useSessionStore()
  const [activeSection, setActiveSection] = useState<SectionId>('sessions')
  const [search, setSearch] = useState('')
  const [showAllSessions, setShowAllSessions] = useState(false)
  const [showArchived, setShowArchived] = useState(false)
  const [archivedIds, setArchivedIds] = useState<string[]>(() => readJSONArray<string>('alaric-archived'))

  useEffect(() => {
    api.get<SessionResponse[]>('/sessions')
      .then((d) => {
        if (Array.isArray(d)) setSessions(d.map(toSession))
      })
      .catch(() => undefined)
  }, [setSessions])

  useEffect(() => {
    if (sidebarTab === 'sessions') {
      setActiveSection('sessions')
      return
    }
    const matched = SECTIONS.find((section) => section.children?.some((child) => child.id === sidebarTab))
    if (matched) setActiveSection(matched.id)
  }, [sidebarTab])

  const toggleArchive = (id: string) => {
    setArchivedIds((prev) => {
      const next = prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]
      writeJSON('alaric-archived', next)
      return next
    })
  }

  const filtered = sessions.filter((s: Session) => {
    const archived = archivedIds.includes(s.id)
    if (!showArchived && archived) return false
    if (showArchived && !archived) return false
    return s.title.toLowerCase().includes(search.toLowerCase())
  })
  const visibleSessions = search ? filtered : filtered.slice(0, showAllSessions ? filtered.length : 6)

  const activeSectionConfig = SECTIONS.find((section) => section.id === activeSection) ?? SECTIONS[0]
  const activeChild = activeSectionConfig.children?.find((child) => child.id === sidebarTab) ?? activeSectionConfig.children?.[0]

  const openSection = (sectionId: SectionId) => {
    setActiveSection(sectionId)
    if (sectionId === 'sessions') {
      setSidebarTab('sessions')
      return
    }
    const section = SECTIONS.find((s) => s.id === sectionId)
    const next = section?.children?.find((child) => child.id === sidebarTab) ?? section?.children?.[0]
    if (next) setSidebarTab(next.id)
  }

  const renderSessions = () => (
    <>
      <div className="p-2 border-b" style={{ borderColor: 'var(--border)' }}>
        <button
          onClick={() => {
            document.dispatchEvent(new CustomEvent('alaric-new-session'))
            useChatStore.getState().clearMessages()
          }}
          className="w-full flex items-center gap-2 px-2 py-1.5 rounded transition-colors hover:bg-[var(--bg3)]"
          style={{ color: 'var(--text)' }}
        >
          <Plus size={14} />
          新会话
        </button>
      </div>

      <div className="px-2 pt-2">
        <div className="flex items-center gap-1.5 px-2 py-1 rounded" style={{ background: 'var(--bg3)' }}>
          <Search size={10} style={{ color: 'var(--text2)' }} />
          <input
            className="flex-1 bg-transparent border-none outline-none text-xs"
            style={{ color: 'var(--text)' }}
            placeholder="搜索会话..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
      </div>

      <div className="flex-1 overflow-y-auto px-2 py-2 space-y-1">
        {sessions.some((s) => archivedIds.includes(s.id)) && (
          <button
            onClick={() => setShowArchived(!showArchived)}
            className="w-full flex items-center gap-1.5 px-2 py-1 rounded text-xs transition-colors hover:bg-[var(--bg3)]"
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
                  if (!(await appConfirm(`删除会话 "${s.title || 'Untitled'}"？`, '删除会话'))) return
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

        {!search && filtered.length > 6 && (
          <button
            onClick={() => setShowAllSessions((v) => !v)}
            className="w-full mt-1 py-1.5 rounded text-xs transition-colors hover:bg-[var(--bg3)]"
            style={{ color: 'var(--text2)' }}
          >
            {showAllSessions ? '收起会话' : `查看更多会话 (${filtered.length - 6})`}
          </button>
        )}
      </div>
    </>
  )

  const renderSection = () => {
    if (!activeSectionConfig.children) return null

    return (
      <>
        <div className="px-3 py-2 border-b" style={{ borderColor: 'var(--border)' }}>
          <div className="text-xs font-semibold" style={{ color: 'var(--text)' }}>
            {activeSectionConfig.label}
          </div>
          <div className="text-[11px] mt-0.5" style={{ color: 'var(--text2)' }}>
            {activeChild?.label || '选择一个功能'}
          </div>
        </div>
        <div className="flex-1 overflow-y-auto p-2">
          <div className={activeSection === 'more' ? 'grid grid-cols-2 gap-1.5' : 'space-y-1'}>
            {activeSectionConfig.children.map((child) => (
              <button
                key={child.id}
                onClick={() => setSidebarTab(child.id)}
                className="w-full flex items-center gap-1.5 rounded px-2 py-1.5 text-xs transition-colors"
                style={{ background: sidebarTab === child.id ? 'var(--bg3)' : 'transparent', color: sidebarTab === child.id ? 'var(--text)' : 'var(--text2)' }}
              >
                <child.icon size={12} />
                <span className="truncate">{child.label}</span>
              </button>
            ))}
          </div>
        </div>
      </>
    )
  }

  return (
    <aside className="w-[276px] shrink-0 border-r flex overflow-hidden text-xs" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <div className="w-11 shrink-0 border-r flex flex-col items-center py-2 gap-1" style={{ borderColor: 'var(--border)' }}>
        {SECTIONS.map((section) => {
          const Icon = section.icon
          const active = activeSection === section.id
          return (
            <button
              key={section.id}
              onClick={() => openSection(section.id)}
              className="w-8 h-8 rounded flex items-center justify-center transition-colors"
              style={{ background: active ? 'var(--bg3)' : 'transparent', color: active ? 'var(--accent)' : 'var(--text2)' }}
              title={section.label}
            >
              <Icon size={13} />
            </button>
          )
        })}
      </div>

      <div className="flex-1 min-w-0 flex flex-col overflow-hidden">
        {activeSection === 'sessions' ? renderSessions() : renderSection()}
      </div>
    </aside>
  )
}
