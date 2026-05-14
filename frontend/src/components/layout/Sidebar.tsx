import { useState, useEffect } from 'react'
import { MessageSquare, Activity, Bot, Plus, Search, X, Sparkles } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import { useSessionStore } from '../../store/sessionStore'
import { useChatStore } from '../../store/chatStore'
import type { Session } from '../../store/sessionStore'
import { api } from '../../services/api'

export default function Sidebar() {
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
  const setSidebarTab = useSettingsStore((s) => s.setSidebarTab)
  const { sessions, currentSessionId, setSessions, setCurrentSession } = useSessionStore()
  const [search, setSearch] = useState('')
  const [loading, setLoading] = useState(false)
  const [recommended, setRecommended] = useState<Array<{ id: string; title: string; message_count: number; reason?: string }>>([])

  useEffect(() => {
    loadSessions()
    loadRecommendations()
  }, [])

  const loadSessions = async () => {
    setLoading(true)
    try {
      const data = await api.get('/sessions')
      if (Array.isArray(data)) {
        setSessions((data as Array<Record<string, unknown>>).map((s) => ({
          id: String(s.id || ''),
          title: String(s.title || 'Untitled'),
          messageCount: Number(s.message_count || 0),
          createdAt: String(s.created_at || ''),
          updatedAt: String(s.updated_at || ''),
        })))
      }
    } catch { /* ignore */ }
    setLoading(false)
  }

  const loadRecommendations = async () => {
    try {
      const data = await api.get<Array<{ id: string; title: string; message_count: number; reason?: string }>>(
        `/session/recommend?current_session_id=${currentSessionId || ''}&limit=3`
      )
      if (Array.isArray(data)) setRecommended(data.slice(0, 3))
    } catch { /* ignore */ }
  }

  const filtered = sessions.filter((s: Session) =>
    s.title.toLowerCase().includes(search.toLowerCase())
  )

  const tabs = [
    { id: 'sessions' as const, icon: MessageSquare, label: '会话' },
    { id: 'status' as const, icon: Activity, label: '状态' },
    { id: 'agent' as const, icon: Bot, label: 'Agent' },
  ]

  return (
    <aside
      className="w-[260px] shrink-0 flex flex-col border-r max-md:hidden"
      style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}
    >
      <div className="flex border-b" style={{ borderColor: 'var(--border)' }}>
        {tabs.map(({ id, icon: Icon, label }) => (
          <button
            key={id}
            onClick={() => setSidebarTab(id)}
            className="flex-1 flex items-center justify-center gap-1 py-2 text-xs font-medium transition-colors"
            style={{
              color: sidebarTab === id ? 'var(--accent)' : 'var(--text2)',
              borderBottom: sidebarTab === id ? '2px solid var(--accent)' : '2px solid transparent',
            }}
          >
            <Icon size={13} />
            {label}
          </button>
        ))}
      </div>

      {sidebarTab === 'sessions' && (
        <div className="flex flex-col flex-1 overflow-hidden">
          <div className="p-2">
            <div className="flex items-center gap-2 px-2 py-1.5 rounded text-xs"
              style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
              <Search size={12} />
              <input
                className="flex-1 bg-transparent border-none outline-none text-xs"
                style={{ color: 'var(--text)' }}
                placeholder="搜索会话..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
              {search && (
                <button onClick={() => setSearch('')}><X size={12} /></button>
              )}
            </div>
          </div>
          <div className="flex-1 overflow-y-auto px-2">
            <button
              onClick={() => useChatStore.getState().clearMessages()}
              className="w-full flex items-center gap-2 px-2 py-2 rounded text-xs mb-1 transition-colors"
              style={{ color: 'var(--text2)' }}
              onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--bg3)')}
              onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}
            >
              <Plus size={13} />
              新会话
            </button>
            {recommended.length > 0 && (
              <div className="mb-2">
                <div className="flex items-center gap-1 px-2 py-1 text-xs" style={{ color: 'var(--accent)' }}>
                  <Sparkles size={10} />
                  <span className="font-medium">推荐</span>
                </div>
                {recommended.map((r) => (
                  <button
                    key={r.id}
                    onClick={() => setCurrentSession(r.id)}
                    className="w-full text-left px-3 py-1.5 rounded text-xs mb-0.5 transition-colors hover:opacity-80"
                    style={{ background: 'rgba(88,166,255,0.06)', color: 'var(--text)' }}
                  >
                    <div className="font-medium truncate">{r.title || 'Untitled'}</div>
                    <div className="flex items-center gap-2 mt-0.5" style={{ color: 'var(--text2)' }}>
                      <span>{r.message_count} 消息</span>
                      {r.reason && <span className="truncate">· {r.reason}</span>}
                    </div>
                  </button>
                ))}
              </div>
            )}
            {loading && <div className="text-xs p-2" style={{ color: 'var(--text2)' }}>加载中...</div>}
            {filtered.map((s: Session) => (
              <button
                key={s.id}
                onClick={() => setCurrentSession(s.id)}
                className="w-full text-left px-2 py-2 rounded text-xs mb-0.5 transition-colors"
                style={{
                  background: s.id === currentSessionId ? 'var(--bg3)' : 'transparent',
                  color: s.id === currentSessionId ? 'var(--text)' : 'var(--text2)',
                }}
              >
                <div className="font-medium truncate">{s.title || 'Untitled'}</div>
                <div className="flex items-center gap-2 mt-0.5" style={{ color: 'var(--text2)' }}>
                  <span>{s.messageCount} 消息</span>
                </div>
              </button>
            ))}
          </div>
        </div>
      )}

      {sidebarTab === 'status' && (
        <div className="p-3 text-xs space-y-3 overflow-y-auto" style={{ color: 'var(--text2)' }}>
          <div>
            <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>Provider</div>
            <div>DeepSeek V4 Pro</div>
          </div>
          <div>
            <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>Token 用量</div>
            <div>0 tokens</div>
          </div>
          <div>
            <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>权限模式</div>
            <div>default</div>
          </div>
        </div>
      )}

      {sidebarTab === 'agent' && (
        <div className="p-3 text-xs space-y-3 overflow-y-auto" style={{ color: 'var(--text2)' }}>
          <div>
            <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>系统提示词</div>
            <div>Alaric — 帮助完成软件工程任务，使用简体中文回复。</div>
          </div>
          <div>
            <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>工具清单</div>
            <div>read, write, edit, patch, bash, grep, glob, ls, ast, browser</div>
          </div>
          <div>
            <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>注入技能</div>
            <div>0 个已加载</div>
          </div>
        </div>
      )}
    </aside>
  )
}
