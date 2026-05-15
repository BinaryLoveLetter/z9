import { useState, useEffect, useCallback, useRef } from 'react'
import { Bot, Clock, CheckCircle, XCircle, Play, Square } from 'lucide-react'
import { api } from '../../services/api'
import { appPrompt } from '../common/AppDialog'
import Skeleton from '../common/Skeleton'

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
  const mountedRef = useRef(true)
  useEffect(() => () => { mountedRef.current = false }, [])

  const load = useCallback(() => {
    setLoading(true)
    api.get<{ threads?: AgentThread[] }>('/agent/threads').then((data) => {
      if (data.threads) setThreads(data.threads)
    }).catch(() => {}).finally(() => setLoading(false))
  }, [])

  useEffect(() => { load() }, [load])

  const runAgent = async () => {
    const task = await appPrompt('输入 Agent 任务描述:')
    if (!task) return
    try {
      await api.post('/agent/run', { task, role: 'worker' })
      const timer = setTimeout(() => { if (mountedRef.current) load() }, 500)
    } catch { /* ignore */ }
  }

  const abortAgent = async (threadId: string) => {
    try {
      await api.post('/agent/abort', { thread_id: threadId })
      load()
    } catch { /* ignore */ }
  }

  const statusStyle = (status: string) => {
    switch (status) {
      case 'completed': return { bg: 'var(--green)', icon: CheckCircle }
      case 'running': return { bg: 'var(--accent)', icon: Clock }
      case 'failed': return { bg: 'var(--red)', icon: XCircle }
      case 'stopped': return { bg: 'var(--orange)', icon: XCircle }
      default: return { bg: 'var(--text2)', icon: Bot }
    }
  }

  return (
    <div className="p-2">
      <div className="flex items-center justify-between mb-2">
        <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>Agent 线程</span>
        <button onClick={runAgent} className="flex items-center gap-1 text-xs px-2 py-0.5 rounded"
          style={{ background: 'var(--accent)', color: '#fff' }}>
          <Play size={10} />运行
        </button>
      </div>
      {loading && <Skeleton lines={2} />}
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
              {t.summary && <div className="text-xs mt-0.5 truncate" style={{ color: 'var(--text2)' }}>{t.summary}</div>}
            </div>
            {t.status === 'running' && (
              <button onClick={() => abortAgent(t.thread_id)} className="p-1 rounded" style={{ color: 'var(--red)' }}>
                <Square size={12} />
              </button>
            )}
          </div>
        )
      })}
    </div>
  )
}
