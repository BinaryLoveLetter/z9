import { useState, useEffect } from 'react'
import { Zap, MessageSquare, Wrench, AlertCircle } from 'lucide-react'
import { api } from '../../services/api'
import Skeleton from '../common/Skeleton'

import { useSessionStore } from '../../store/sessionStore'

interface SessionEvent {
  id: string
  type: string
  position: number
  summary: string
  created_at: string
}

export default function EventsTab() {
  const [events, setEvents] = useState<SessionEvent[]>([])
  const [loading, setLoading] = useState(false)
  const sid = useSessionStore((s) => s.currentSessionId) || ''

  useEffect(() => {
    if (!sid) return
    const timer = setTimeout(() => {
      setLoading(true)
      api.get<{ events?: SessionEvent[] }>(`/session/events?session_id=${sid}&limit=50`).then((data) => {
        if (data.events) setEvents(data.events)
      }).catch(() => {}).finally(() => setLoading(false))
    }, 0)
    return () => clearTimeout(timer)
  }, [sid])

  const eventIcon = (type: string) => {
    if (type.includes('tool')) return <Wrench size={10} />
    if (type.includes('message')) return <MessageSquare size={10} />
    if (type.includes('error')) return <AlertCircle size={10} style={{ color: 'var(--red)' }} />
    return <Zap size={10} style={{ color: 'var(--accent)' }} />
  }

  return (
    <div className="p-2">
      <div className="text-xs font-medium mb-2" style={{ color: 'var(--text)' }}>事件时间线</div>
      {loading && <Skeleton lines={2} />}
      {!loading && events.length === 0 && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>暂无事件</div>
      )}
      <div className="space-y-1">
        {events.slice(0, 30).map((evt) => (
          <div key={evt.id} className="flex items-center gap-2 px-2 py-1 rounded text-xs" style={{ background: 'var(--bg3)' }}>
            {eventIcon(evt.type)}
            <span className="flex-1 truncate" style={{ color: 'var(--text2)' }}>{evt.summary || evt.type}</span>
            <span className="shrink-0" style={{ color: 'var(--text2)', fontFamily: 'var(--font-mono)', fontSize: '10px' }}>
              #{evt.position}
            </span>
          </div>
        ))}
      </div>
    </div>
  )
}
