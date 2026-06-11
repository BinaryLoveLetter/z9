import { memo, useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Activity, AlertCircle, FileText, MessageSquare, RefreshCw, Wrench, Zap } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation } from '../../i18n'
import Skeleton from '../common/Skeleton'
import { RunDetailsCard } from './RunDetailsCard'
import { buildRunDetails, sessionEventsSignature, type SessionEvent } from './runDetailsData'
import { eventIconKind, eventSummary } from './runDetailsHelpers'
import { TriggerHistoryPanel, type TriggerHistoryResponse } from './TriggerHistoryPanel'
import type { Translate } from './runDetailsTypes'

import { useSessionStore } from '../../store/sessionStore'
import { onPageVisible, shouldRunForegroundRefresh } from '../../utils/visibility'

function EventsTab() {
  const { t } = useTranslation()
  const [events, setEvents] = useState<SessionEvent[]>([])
  const [triggerHistory, setTriggerHistory] = useState<TriggerHistoryResponse | null>(null)
  const [loading, setLoading] = useState(false)
  const [triggerLoading, setTriggerLoading] = useState(false)
  const [expandedRun, setExpandedRun] = useState<string | null | undefined>(undefined)
  const eventsSignatureRef = useRef('')
  const sid = useSessionStore((s) => s.currentSessionId) || ''

  const loadTriggerHistory = useCallback(async (quiet = false) => {
    if (!quiet) setTriggerLoading(true)
    try {
      const data = await api.get<TriggerHistoryResponse>('/triggers/history?limit=6')
      setTriggerHistory(data)
    } catch (err) {
      console.warn('[EventsTab] 加载 trigger history 失败', err)
      if (!quiet) setTriggerHistory(null)
    } finally {
      if (!quiet) setTriggerLoading(false)
    }
  }, [])

  const loadEvents = useCallback(async (quiet = false) => {
    if (!sid) {
      eventsSignatureRef.current = ''
      setEvents([])
    } else {
      if (!quiet) setLoading(true)
      try {
        const data = await api.get<{ events?: SessionEvent[], latest_position?: number }>(`/session/events?session_id=${sid}&limit=80`)
        const nextEvents = data.events || []
        const nextSignature = sessionEventsSignature(sid, nextEvents, data.latest_position)
        if (eventsSignatureRef.current !== nextSignature) {
          eventsSignatureRef.current = nextSignature
          setEvents(nextEvents)
        }
      } catch (err) {
        console.warn('[EventsTab] 加载 session events 失败', err)
        eventsSignatureRef.current = ''
        if (!quiet) setEvents([])
      } finally {
        if (!quiet) setLoading(false)
      }
    }
    await loadTriggerHistory(quiet)
  }, [loadTriggerHistory, sid])

  useEffect(() => {
    const initialTimer = setTimeout(() => { void loadEvents() }, 0)
    if (!sid) return () => clearTimeout(initialTimer)
    const timer = setInterval(() => {
      if (shouldRunForegroundRefresh()) void loadEvents(true)
    }, 5000)
    const cleanupVisible = onPageVisible(() => { void loadEvents(true) })
    return () => {
      clearTimeout(initialTimer)
      clearInterval(timer)
      cleanupVisible()
    }
  }, [loadEvents, sid])

  const runs = useMemo(() => buildRunDetails(events), [events])
  const visibleRuns = useMemo(() => runs.slice(0, 3), [runs])
  const visibleEvents = useMemo(() => events.slice(0, 30).map((event) => ({
    id: event.id,
    position: event.position,
    summary: eventSummary(event, t),
    iconKind: eventIconKind(event.type),
  })), [events, t])
  const visibleExpandedRun = useMemo(() => (
    expandedRun === undefined
      ? runs[0]?.runId || null
      : expandedRun && runs.some((run) => run.runId === expandedRun) ? expandedRun : null
  ), [expandedRun, runs])
  const toggleRun = useCallback((runId: string) => {
    setExpandedRun((current) => {
      const activeRun = current === undefined ? runs[0]?.runId || null : current
      return activeRun === runId ? null : runId
    })
  }, [runs])

  return (
    <div className="p-2 space-y-3 text-xs">
      <div className="flex items-center justify-between gap-2">
        <div className="font-medium" style={{ color: 'var(--text)' }}>{t('events.title')}</div>
        <button
          type="button"
          onClick={() => void loadEvents()}
          disabled={loading || triggerLoading}
          title={t('events.refresh')}
          className="p-1 rounded transition-opacity disabled:opacity-40 hover:opacity-80"
          style={{ color: 'var(--text2)' }}
        >
          <RefreshCw size={13} className={loading || triggerLoading ? 'animate-spin' : ''} />
        </button>
      </div>
      {loading && <Skeleton lines={2} />}
      {!loading && triggerHistory && (
        <TriggerHistoryPanel history={triggerHistory} t={t} onChanged={() => void loadEvents()} />
      )}
      {!loading && runs.length > 0 && (
        <div className="space-y-1.5">
          {visibleRuns.map((run) => (
            <RunDetailsCardItem
              key={run.runId}
              run={run}
              sessionId={sid}
              t={t}
              expanded={visibleExpandedRun === run.runId}
              onToggleRun={toggleRun}
            />
          ))}
        </div>
      )}
      {!loading && events.length === 0 && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>{t('events.empty')}</div>
      )}
      <div className="space-y-1">
        {visibleEvents.map((evt) => (
          <EventRow
            key={evt.id}
            position={evt.position}
            summary={evt.summary}
            iconKind={evt.iconKind}
          />
        ))}
      </div>
    </div>
  )
}

const RunDetailsCardItem = memo(function RunDetailsCardItem({ run, sessionId, t, expanded, onToggleRun }: { run: ReturnType<typeof buildRunDetails>[number]; sessionId: string; t: Translate; expanded: boolean; onToggleRun: (runId: string) => void }) {
  const handleToggle = useCallback(() => onToggleRun(run.runId), [onToggleRun, run.runId])
  return (
    <RunDetailsCard
      run={run}
      sessionId={sessionId}
      t={t}
      expanded={expanded}
      onToggle={handleToggle}
    />
  )
})

type EventRowModel = {
  id: string
  position: number
  summary: string
  iconKind: ReturnType<typeof eventIconKind>
}

const EventRow = memo(function EventRow({
  position,
  summary,
  iconKind,
}: Omit<EventRowModel, 'id'>) {
  return (
    <div className="flex items-center gap-2 px-2 py-1 rounded text-xs" style={{ background: 'var(--bg3)' }}>
      {eventIcon(iconKind)}
      <span className="flex-1 truncate" style={{ color: 'var(--text2)' }}>{summary}</span>
      <span className="shrink-0" style={{ color: 'var(--text2)', fontFamily: 'var(--font-mono)', fontSize: '10px' }}>
        #{position}
      </span>
    </div>
  )
})

function eventIcon(kind: EventRowModel['iconKind']) {
  switch (kind) {
    case 'tool': return <Wrench size={10} />
    case 'message': return <MessageSquare size={10} />
    case 'error': return <AlertCircle size={10} style={{ color: 'var(--red)' }} />
    case 'report': return <FileText size={10} style={{ color: 'var(--accent)' }} />
    case 'task': return <Activity size={10} style={{ color: 'var(--accent)' }} />
    default: return <Zap size={10} style={{ color: 'var(--accent)' }} />
  }
}

export default memo(EventsTab)
