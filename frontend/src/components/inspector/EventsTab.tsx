import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Activity, AlertCircle, FileText, MessageSquare, RefreshCw, Wrench, Zap } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation } from '../../i18n'
import Skeleton from '../common/Skeleton'
import { RunDetailsCard } from './RunDetailsCard'
import { asRecord, buildRunDetails, sessionEventsSignature, stringValue, type SessionEvent } from './runDetailsData'
import { TriggerHistoryPanel, type TriggerHistoryResponse } from './TriggerHistoryPanel'
import type { Translate } from './runDetailsTypes'

import { useSessionStore } from '../../store/sessionStore'
import { onPageVisible, shouldRunForegroundRefresh } from '../../utils/visibility'

export default function EventsTab() {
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
    } catch {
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
      } catch {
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
  const visibleExpandedRun = expandedRun === undefined
    ? runs[0]?.runId || null
    : expandedRun && runs.some((run) => run.runId === expandedRun) ? expandedRun : null

  const eventIcon = (type: string) => {
    if (type.includes('tool')) return <Wrench size={10} />
    if (type.includes('message')) return <MessageSquare size={10} />
    if (type.includes('error')) return <AlertCircle size={10} style={{ color: 'var(--red)' }} />
    if (type === 'run.report') return <FileText size={10} style={{ color: 'var(--accent)' }} />
    if (type === 'task.run') return <Activity size={10} style={{ color: 'var(--accent)' }} />
    return <Zap size={10} style={{ color: 'var(--accent)' }} />
  }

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
          {runs.slice(0, 3).map((run) => (
            <RunDetailsCard
              key={run.runId}
              run={run}
              sessionId={sid}
              t={t}
              expanded={visibleExpandedRun === run.runId}
              onToggle={() => setExpandedRun(visibleExpandedRun === run.runId ? null : run.runId)}
            />
          ))}
        </div>
      )}
      {!loading && events.length === 0 && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>{t('events.empty')}</div>
      )}
      <div className="space-y-1">
        {events.slice(0, 30).map((evt) => (
          <div key={evt.id} className="flex items-center gap-2 px-2 py-1 rounded text-xs" style={{ background: 'var(--bg3)' }}>
            {eventIcon(evt.type)}
            <span className="flex-1 truncate" style={{ color: 'var(--text2)' }}>{eventSummary(evt, t)}</span>
            <span className="shrink-0" style={{ color: 'var(--text2)', fontFamily: 'var(--font-mono)', fontSize: '10px' }}>
              #{evt.position}
            </span>
          </div>
        ))}
      </div>
    </div>
  )
}

function eventSummary(evt: SessionEvent, t: Translate) {
  const data = asRecord(evt.data)
  if (evt.type === 'task.run') {
    return `${statusLabel(stringValue(data.status), t)}${data.message ? `: ${stringValue(data.message)}` : ''}`
  }
  if (evt.type === 'run.report') return stringValue(data.summary) || t('events.finalReport')
  if (evt.type === 'run.artifact') return stringValue(data.summary) || t('events.timeline')
  if (data.summary) return stringValue(data.summary)
  if (data.message) return stringValue(data.message)
  if (data.status) return `${evt.type}: ${stringValue(data.status)}`
  return evt.type
}

function statusLabel(status: string, t: Translate) {
  switch (status) {
    case 'planning': return t('status.planning')
    case 'executing': return t('status.executing')
    case 'validating': return t('status.validating')
    case 'retrying': return t('status.retrying')
    case 'done': return t('status.done')
    case 'failed': return t('status.failed')
    case 'aborted': return t('status.aborted')
    case 'passed': return t('status.passed')
    case 'skipped': return t('status.skipped')
    case 'not_run': return t('status.notRun')
    case 'pending': return t('status.pending')
    default: return status || t('status.unknown')
  }
}
