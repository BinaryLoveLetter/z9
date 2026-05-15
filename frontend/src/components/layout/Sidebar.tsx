import { useState, useEffect } from 'react'
import { MessageSquare, Activity, Bot, Plus, Search, X, Sparkles, ChevronLeft, FolderGit2, GitBranch, Target, ClipboardCheck, Bug, Terminal, Zap, Brain, Plug, BookOpen, DollarSign, Code2, Trash2, FolderOpen, FileText, Archive, Undo } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import { useSessionStore } from '../../store/sessionStore'
import { useChatStore } from '../../store/chatStore'
import type { Session } from '../../store/sessionStore'
import { api } from '../../services/api'
import { appConfirm } from '../common/AppDialog'
import WorkspaceTab from '../inspector/WorkspaceTab'
import ChangesTab from '../inspector/ChangesTab'
import GoalTab from '../inspector/GoalTab'
import DigestTab from '../inspector/DigestTab'
import HealthTab from '../inspector/HealthTab'
import CommandsTab from '../inspector/CommandsTab'
import EventsTab from '../inspector/EventsTab'
import AgentsTab from '../inspector/AgentsTab'
import MemoryTab from '../inspector/MemoryTab'
import MCPTab from '../inspector/MCPTab'
import ChronicleTab from '../inspector/ChronicleTab'
import CostTab from '../inspector/CostTab'
import SnippetsTab from '../inspector/SnippetsTab'
import RuntimeTab from '../inspector/RuntimeTab'
import TranscriptTab from '../inspector/TranscriptTab'

export default function Sidebar() {
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
  const setSidebarTab = useSettingsStore((s) => s.setSidebarTab)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const mobileSidebarOpen = useSettingsStore((s) => s.mobileSidebarOpen)
  const setMobileSidebarOpen = useSettingsStore((s) => s.setMobileSidebarOpen)
  const { sessions, currentSessionId, setSessions, setCurrentSession } = useSessionStore()
  const [search, setSearch] = useState('')
  const [loading, setLoading] = useState(false)
  const [recommended, setRecommended] = useState<Array<{ id: string; title: string; message_count: number; reason?: string }>>([])
  const [statusData, setStatusData] = useState<Record<string, unknown>>({})
  const [skills, setSkills] = useState<string[]>([])
  const [showArchived, setShowArchived] = useState(false)
  const getArchived = (): string[] => { try { return JSON.parse(localStorage.getItem('alaric-archived') || '[]') } catch { return [] } }
  const [archivedIds, setArchivedIds] = useState<string[]>(getArchived)
  const toggleArchive = (id: string) => { setArchivedIds((prev) => { const next = prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]; localStorage.setItem('alaric-archived', JSON.stringify(next)); return next }) }

  useEffect(() => { loadSessions(); loadRecommendations(); loadStatus() }, [])
  const loadStatus = async () => { try { const d = await api.get<{ provider?: string; tokens?: number; mode?: string; tools?: string[]; skills?: string[] }>('/status'); setStatusData(d as Record<string, unknown>); if (Array.isArray(d.skills)) setSkills(d.skills) } catch { /* ignore */ } }
  const loadSessions = async () => { setLoading(true); try { const d = await api.get('/sessions'); if (Array.isArray(d)) setSessions((d as Array<Record<string, unknown>>).map((s) => ({ id: String(s.id || ''), title: String(s.title || 'Untitled'), messageCount: Number(s.message_count || 0), createdAt: String(s.created_at || ''), updatedAt: String(s.updated_at || '') }))) } catch { /* ignore */ } setLoading(false) }
  const loadRecommendations = async () => { try { const d = await api.get<Array<{ id: string; title: string; message_count: number; reason?: string }>>('/session/recommend?current_session_id='+(currentSessionId||'')+'&limit=3'); if (Array.isArray(d)) setRecommended(d.slice(0, 3)) } catch { /* ignore */ } }

  const filtered = sessions.filter((s: Session) => { const isArchived = archivedIds.includes(s.id); if (!showArchived && isArchived) return false; if (showArchived && !isArchived) return false; return s.title.toLowerCase().includes(search.toLowerCase()) })

  const allTabs = [
    { id: 'sessions', icon: MessageSquare, label: '会话' }, { id: 'workspace', icon: FolderGit2, label: '文件' }, { id: 'changes', icon: GitBranch, label: '变更' },
    { id: 'goal', icon: Target, label: 'Goal' }, { id: 'review', icon: ClipboardCheck, label: '复盘' }, { id: 'diagnostics', icon: Bug, label: '诊断' },
    { id: 'commands', icon: Terminal, label: '命令' }, { id: 'events', icon: Zap, label: '事件' }, { id: 'agents', icon: Bot, label: 'Agent' },
    { id: 'memory', icon: Brain, label: '记忆' }, { id: 'mcp', icon: Plug, label: 'MCP' }, { id: 'chronicle', icon: BookOpen, label: '故事线' },
    { id: 'cost', icon: DollarSign, label: '成本' }, { id: 'snippets', icon: Code2, label: '片段' }, { id: 'transcript', icon: FileText, label: '记录' },
    { id: 'status', icon: Activity, label: '状态' },
  ]

  return (
    <aside className={(isMobile ? 'mobile-panel left '+(mobileSidebarOpen?'open':'') : 'shrink-0 max-md:hidden') + ' flex flex-row border-r'}
      style={{ background: 'var(--bg2)', borderColor: 'var(--border)', width: isMobile ? '280px' : '340px' }}>
      <div className="flex flex-col border-r w-[48px] shrink-0 overflow-y-auto py-2 gap-1" style={{ borderColor: 'var(--border)' }}>
        {isMobile && <button onClick={() => setMobileSidebarOpen(false)} className="p-2 mx-auto" style={{ color: 'var(--text2)' }}><ChevronLeft size={15} /></button>}
        {allTabs.map(({ id, icon: Icon, label }) => (
          <button key={id} onClick={() => setSidebarTab(id)} className="flex flex-col items-center justify-center py-2 gap-0.5 transition-colors relative"
            style={{ color: sidebarTab === id ? 'var(--accent)' : 'var(--text2)' }} title={label}>
            <Icon size={18} /><span className="text-[9px] leading-none">{label}</span>
            {sidebarTab === id && <span className="absolute left-0 top-1 bottom-1 w-0.5 rounded-r" style={{ background: 'var(--accent)' }} />}
          </button>
        ))}
      </div>
      <div className="flex-1 flex flex-col min-w-0 overflow-hidden">
        {sidebarTab === 'sessions' && (
          <div className="flex flex-col flex-1 overflow-hidden">
            <div className="p-2">
              <div className="flex items-center gap-2 px-2 py-1.5 rounded text-xs" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
                <Search size={12} />
                <input className="flex-1 bg-transparent border-none outline-none text-xs" style={{ color: 'var(--text)' }} placeholder="搜索会话..." value={search} onChange={(e) => setSearch(e.target.value)} />
                {search && <button onClick={() => setSearch('')}><X size={12} /></button>}
              </div>
            </div>
            <div className="flex-1 overflow-y-auto px-2">
              <button onClick={() => { document.dispatchEvent(new CustomEvent('alaric-new-session')); if (isMobile) setMobileSidebarOpen(false) }}
                className="w-full flex items-center gap-2 px-2 py-2 rounded text-xs mb-1 transition-colors" style={{ color: 'var(--text2)' }}
                onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--bg3)')} onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}><Plus size={13} />新会话</button>
              <button onClick={async () => { try { const data = await api.post<{ path?: string; error?: string }>('/status', { action: 'pick_folder' }); if (data.path) location.reload(); } catch { /* ignore */ } }}
                className="w-full flex items-center gap-2 px-2 py-2 rounded text-xs mb-1 transition-colors" style={{ color: 'var(--text2)' }}
                onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--bg3)')} onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}><FolderOpen size={13} />打开项目文件夹</button>
              {recommended.length > 0 && (<div className="mb-2"><div className="flex items-center gap-1 px-2 py-1 text-xs" style={{ color: 'var(--accent)' }}><Sparkles size={10} /><span className="font-medium">推荐</span></div>
                {recommended.map((r) => (<button key={r.id} onClick={() => { setCurrentSession(r.id); if (isMobile) setMobileSidebarOpen(false) }} className="w-full text-left px-3 py-1.5 rounded text-xs mb-0.5 transition-colors hover:opacity-80" style={{ background: 'rgba(88,166,255,0.06)', color: 'var(--text)' }}><div className="font-medium truncate">{r.title || 'Untitled'}</div><div className="flex items-center gap-2 mt-0.5" style={{ color: 'var(--text2)' }}><span>{r.message_count} 消息</span>{r.reason && <span className="truncate">· {r.reason}</span>}</div></button>))}
              </div>)}
              {loading && <div className="text-xs p-2" style={{ color: 'var(--text2)' }}>加载中...</div>}
              {sessions.some((s) => archivedIds.includes(s.id)) && (
                <button onClick={() => setShowArchived(!showArchived)} className="w-full flex items-center gap-1.5 px-2 py-1.5 rounded text-xs mb-1 transition-colors" style={{ color: showArchived ? 'var(--accent)' : 'var(--text2)' }}>
                  <Archive size={11} />{showArchived ? '← 返回活跃会话' : '已归档 (' + String(sessions.filter((s) => archivedIds.includes(s.id)).length) + ')'}</button>
              )}
              {filtered.map((s: Session) => (
                <div key={s.id} className="flex items-center group mb-0.5">
                  <button onClick={() => { setCurrentSession(s.id); if (isMobile) setMobileSidebarOpen(false) }} className="flex-1 text-left px-2 py-2 rounded text-xs transition-colors" style={{ background: s.id === currentSessionId ? 'var(--bg3)' : 'transparent', color: s.id === currentSessionId ? 'var(--text)' : 'var(--text2)' }}>
                    <div className="font-medium truncate">{s.title || 'Untitled'}</div><div className="flex items-center gap-2 mt-0.5" style={{ color: 'var(--text2)' }}><span>{s.messageCount} 消息</span></div></button>
                  <button onClick={(e) => { e.stopPropagation(); toggleArchive(s.id) }} className="p-1 rounded opacity-0 group-hover:opacity-100 transition-opacity shrink-0" style={{ color: archivedIds.includes(s.id) ? 'var(--green)' : 'var(--text2)' }} title={archivedIds.includes(s.id) ? '取消归档' : '归档'}>{archivedIds.includes(s.id) ? <Undo size={12} /> : <Archive size={12} />}</button>
                  <button onClick={async (e) => { e.stopPropagation(); if (!(await appConfirm('删除会话 "' + (s.title || 'Untitled') + '"？', '删除会话'))) return; try { await api.delete('/session?id='+s.id); loadSessions(); if (s.id === currentSessionId) useChatStore.getState().clearMessages() } catch { /* ignore */ } }}
                    className="p-1 rounded opacity-0 group-hover:opacity-100 transition-opacity shrink-0" style={{ color: 'var(--red)' }} title="删除会话"><Trash2 size={12} /></button>
                </div>
              ))}
            </div>
          </div>
        )}
        {sidebarTab === 'workspace' && <div className="flex-1 overflow-y-auto"><WorkspaceTab /></div>}
        {sidebarTab === 'changes' && <div className="flex-1 overflow-y-auto"><ChangesTab /></div>}
        {sidebarTab === 'goal' && <div className="flex-1 overflow-y-auto"><GoalTab /></div>}
        {sidebarTab === 'review' && <div className="flex-1 overflow-y-auto"><DigestTab /></div>}
        {sidebarTab === 'diagnostics' && <div className="flex-1 overflow-y-auto"><HealthTab /></div>}
        {sidebarTab === 'commands' && <div className="flex-1 overflow-y-auto"><CommandsTab /></div>}
        {sidebarTab === 'events' && <div className="flex-1 overflow-y-auto"><EventsTab /></div>}
        {sidebarTab === 'agents' && <div className="flex-1 overflow-y-auto"><AgentsTab /></div>}
        {sidebarTab === 'memory' && <div className="flex-1 overflow-y-auto"><MemoryTab /></div>}
        {sidebarTab === 'mcp' && <div className="flex-1 overflow-y-auto"><MCPTab /></div>}
        {sidebarTab === 'chronicle' && <div className="flex-1 overflow-y-auto"><ChronicleTab /></div>}
        {sidebarTab === 'cost' && <div className="flex-1 overflow-y-auto"><CostTab /></div>}
        {sidebarTab === 'snippets' && <div className="flex-1 overflow-y-auto"><SnippetsTab /></div>}
        {sidebarTab === 'transcript' && <div className="flex-1 overflow-y-auto"><TranscriptTab /></div>}
        {sidebarTab === 'status' && <div className="flex-1 overflow-y-auto"><RuntimeTab /></div>}
      </div>
    </aside>
  )
}
