import { useState, useEffect } from 'react'
import { Bot, Clock, CheckCircle, XCircle } from 'lucide-react'
import { api } from '../../services/api'

interface AgentThread {
  thread_id: string
  agent_name: string
  agent_role: string
  status: string
  summary?: string
}

export default function AgentsTab() {
  const [threads, setThreads] = useState<AgentThread[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    setLoading(true)
    api.get<{ threads?: AgentThread[] }>('/agent/threads').then((data) => {
      if (data.threads) setThreads(data.threads)
    }).catch(() => {}).finally(() => setLoading(false))
  }, [])

  const statusStyle = (status: string) => {
    switch (status) {
      case 'complete': return { bg: 'var(--green)', icon: CheckCircle }
      case 'running': return { bg: 'var(--accent)', icon: Clock }
      case 'failed': return { bg: 'var(--red)', icon: XCircle }
      default: return { bg: 'var(--text2)', icon: Bot }
    }
  }

  return (
    <div className="p-2">
      <div className="text-xs font-medium mb-2" style={{ color: 'var(--text)' }}>Agent 线程</div>
      {loading && <div className="text-xs" style={{ color: 'var(--text2)' }}>加载中...</div>}
      {!loading && threads.length === 0 && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>暂无 Agent 线程</div>
      )}
      {threads.map((t) => {
        const s = statusStyle(t.status)
        const Icon = s.icon
        return (
          <div key={t.thread_id} className="rounded-lg p-2 mb-1.5 flex items-center gap-2" style={{ background: 'var(--bg3)' }}>
            <Icon size={12} style={{ color: s.bg }} />
            <div className="flex-1 min-w-0">
              <div className="text-xs font-medium truncate" style={{ color: 'var(--text)' }}>{t.agent_name}</div>
              <div className="text-xs" style={{ color: 'var(--text2)' }}>{t.agent_role} · {t.status}</div>
            </div>
          </div>
        )
      })}
    </div>
  )
}
