import { useState, useEffect, useCallback } from 'react'
import { MessageSquare, Activity, Bot, Plus, Search, X, Sparkles, ChevronLeft, FolderGit2, GitBranch, Target, ClipboardCheck, Bug, Terminal, Zap, Brain, Plug, BookOpen, DollarSign, Code2, Trash2, FolderOpen, FileText, Archive, Undo } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import { useSessionStore } from '../../store/sessionStore'
import { useChatStore } from '../../store/chatStore'
import type { Session } from '../../types/session'
import { api } from '../../services/api'
import { appConfirm } from '../common/AppDialog'
import { useTranslation } from '../../i18n'
import { readJSONArray, writeJSON } from '../../utils/storage'
import { toSession, type RecommendedSessionResponse, type SessionResponse } from '../../types/session'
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
  const { t } = useTranslation()
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
  const setSidebarTab = useSettingsStore((s) => s.setSidebarTab)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const mobileSidebarOpen = useSettingsStore((s) => s.mobileSidebarOpen)
  const setMobileSidebarOpen = useSettingsStore((s) => s.setMobileSidebarOpen)
  const { sessions, currentSessionId, setSessions, setCurrentSession } = useSessionStore()
  const [search, setSearch] = useState('')
  const [loading, setLoading] = useState(false)
  const [recommended, setRecommended] = useState<RecommendedSessionResponse[]>([])
  const [showArchived, setShowArchived] = useState(false)
  const [archivedIds, setArchivedIds] = useState<string[]>(() => readJSONArray<string>('alaric-archived'))
  const toggleArchive = (id: string) => { setArchivedIds((prev) => { const next = prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]; writeJSON('alaric-archived', next); return next }) }

  const loadSessions = useCallback(async () => {
    setLoading(true)
    try {
      const d = await api.get<SessionResponse[]>('/sessions')
      if (Array.isArray(d)) {
        setSessions(d.map(toSession))
      }
    } catch { /* ignore */ }
    setLoading(false)
  }, [setSessions])

  const loadRecommendations = useCallback(async () => {
    try {
      const d = await api.get<RecommendedSessionResponse[]>('/session/recommend?current_session_id='+(currentSessionId||'')+'&limit=3')
      if (Array.isArray(d)) setRecommended(d.slice(0, 3))
    } catch { /* ignore */ }
  }, [currentSessionId])

  useEffect(() => {
    const timer = setTimeout(() => {
      loadSessions()
      loadRecommendations()
    }, 0)
    return () => clearTimeout(timer)
  }, [loadRecommendations, loadSessions])

  const filtered = sessions.filter((s: Session) => { const isArchived = archivedIds.includes(s.id); if (!showArchived && isArchived) return false; if (showArchived && !isArchived) return false; return s.title.toLowerCase().includes(search.toLowerCase()) })

  const allTabs = [
    { id: 'sessions', icon: MessageSquare, label: t('sidebar.sessions') }, { id: 'workspace', icon: FolderGit2, label: t('sidebar.files') }, { id: 'changes', icon: GitBranch, label: t('sidebar.changes') },
    { id: 'goal', icon: Target, label: 'Goal' }, { id: 'review', icon: ClipboardCheck, label: t('sidebar.reviewShort') }, { id: 'diagnostics', icon: Bug, label: t('sidebar.diagnostics') },
    { id: 'commands', icon: Terminal, label: t('sidebar.commands') }, { id: 'events', icon: Zap, label: t('sidebar.events') }, { id: 'agents', icon: Bot, label: t('sidebar.agent') },
    { id: 'memory', icon: Brain, label: t('sidebar.memory') }, { id: 'mcp', icon: Plug, label: 'MCP' }, { id: 'chronicle', icon: BookOpen, label: t('sidebar.chronicle') },
    { id: 'cost', icon: DollarSign, label: t('sidebar.cost') }, { id: 'snippets', icon: Code2, label: t('sidebar.snippets') }, { id: 'transcript', icon: FileText, label: t('sidebar.transcript') },
    { id: 'status', icon: Activity, label: t('sidebar.status') },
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
                <input className="flex-1 bg-transparent border-none outline-none text-xs" style={{ color: 'var(--text)' }} placeholder={t('sidebar.search')} value={search} onChange={(e) => setSearch(e.target.value)} />
                {search && <button onClick={() => setSearch('')}><X size={12} /></button>}
              </div>
            </div>
            <div className="flex-1 overflow-y-auto px-2">
              <button onClick={() => { document.dispatchEvent(new CustomEvent('alaric-new-session')); if (isMobile) setMobileSidebarOpen(false) }}
                className="w-full flex items-center gap-2 px-2 py-2 rounded text-xs mb-1 transition-colors" style={{ color: 'var(--text2)' }}
                onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--bg3)')} onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}><Plus size={13} />{t('sidebar.newSession')}</button>
              <button onClick={async () => { try { const data = await api.post<{ path?: string; error?: string }>('/status', { action: 'pick_folder' }); if (data.path) location.reload(); } catch { /* ignore */ } }}
                className="w-full flex items-center gap-2 px-2 py-2 rounded text-xs mb-1 transition-colors" style={{ color: 'var(--text2)' }}
                onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--bg3)')} onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}><FolderOpen size={13} />{t('sidebar.openProjectFolder')}</button>
              {recommended.length > 0 && (<div className="mb-2"><div className="flex items-center gap-1 px-2 py-1 text-xs" style={{ color: 'var(--accent)' }}><Sparkles size={10} /><span className="font-medium">{t('sidebar.recommended')}</span></div>
                {recommended.map((r) => (<button key={r.id} onClick={() => { setCurrentSession(r.id); if (isMobile) setMobileSidebarOpen(false) }} className="w-full text-left px-3 py-1.5 rounded text-xs mb-0.5 transition-colors hover:opacity-80" style={{ background: 'rgba(88,166,255,0.06)', color: 'var(--text)' }}><div className="font-medium truncate">{r.title || t('sidebar.untitled')}</div><div className="flex items-center gap-2 mt-0.5" style={{ color: 'var(--text2)' }}><span>{template(t('sidebar.messages'), { count: String(r.message_count) })}</span>{r.reason && <span className="truncate">· {r.reason}</span>}</div></button>))}
              </div>)}
              {loading && <div className="text-xs p-2" style={{ color: 'var(--text2)' }}>{t('sidebar.loading')}</div>}
              {sessions.some((s) => archivedIds.includes(s.id)) && (
                <button onClick={() => setShowArchived(!showArchived)} className="w-full flex items-center gap-1.5 px-2 py-1.5 rounded text-xs mb-1 transition-colors" style={{ color: showArchived ? 'var(--accent)' : 'var(--text2)' }}>
                  <Archive size={11} />{showArchived ? t('sidebar.archiveBack') : template(t('sidebar.archivedCount'), { count: String(sessions.filter((s) => archivedIds.includes(s.id)).length) })}</button>
              )}
              {filtered.map((s: Session) => (
                <div key={s.id} className="flex items-center group mb-0.5">
                  <button onClick={() => { setCurrentSession(s.id); if (isMobile) setMobileSidebarOpen(false) }} className="flex-1 text-left px-2 py-2 rounded text-xs transition-colors" style={{ background: s.id === currentSessionId ? 'var(--bg3)' : 'transparent', color: s.id === currentSessionId ? 'var(--text)' : 'var(--text2)' }}>
                    <div className="font-medium truncate">{s.title || t('sidebar.untitled')}</div><div className="flex items-center gap-2 mt-0.5" style={{ color: 'var(--text2)' }}><span>{template(t('sidebar.messages'), { count: String(s.messageCount) })}</span></div></button>
                  <button onClick={(e) => { e.stopPropagation(); toggleArchive(s.id) }} className="p-1 rounded opacity-0 group-hover:opacity-100 transition-opacity shrink-0" style={{ color: archivedIds.includes(s.id) ? 'var(--green)' : 'var(--text2)' }} title={archivedIds.includes(s.id) ? t('sidebar.unarchive') : t('sidebar.archive')}>{archivedIds.includes(s.id) ? <Undo size={12} /> : <Archive size={12} />}</button>
                  <button onClick={async (e) => { e.stopPropagation(); if (!(await appConfirm(template(t('sidebar.deleteSessionConfirm'), { title: s.title || t('sidebar.untitled') }), t('sidebar.deleteTitle')))) return; try { await api.delete('/session?id='+s.id); loadSessions(); if (s.id === currentSessionId) useChatStore.getState().clearMessages() } catch { /* ignore */ } }}
                    className="p-1 rounded opacity-0 group-hover:opacity-100 transition-opacity shrink-0" style={{ color: 'var(--red)' }} title={t('sidebar.deleteTitle')}><Trash2 size={12} /></button>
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

function template(value: string, replacements: Record<string, string>) {
  return Object.entries(replacements).reduce((text, [key, replacement]) => text.replace(`{${key}}`, replacement), value)
}
