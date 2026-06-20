import { memo, useCallback, useMemo, useState } from 'react'
import { api } from '../../services/api'
import { useSessionStore } from '../../store/sessionStore'
import { appConfirm } from '../common/AppDialog'
import type { Translate } from './runDetailsTypes'

export interface TriggerEventData {
  id?: string
  source?: string
  event_type?: string
  dedupe_key?: string
  payload_summary?: Record<string, unknown>
  status?: string
  status_reason?: string
  received_at?: string
  created_at?: string
  updated_at?: string
}

export interface TriggerHistorySummary {
  total?: number
  received?: number
  ready?: number
  converted?: number
  skipped?: number
  failed?: number
  next_action?: string
}

export interface TriggerHistoryResponse {
  ok?: boolean
  summary?: TriggerHistorySummary
  events?: TriggerEventData[]
}

interface TriggerTaskCandidate {
  id?: string
  title?: string
  source?: string
  event_type?: string
  dedupe_key?: string
  prompt?: string
  summary?: Record<string, unknown>
}

interface TriggerStartPreviewResponse {
  ok?: boolean
  dry_run?: boolean
  confirm?: boolean
  retry?: boolean
  original_status?: string
  original_status_reason?: string
  request_id?: string
  run_id?: string
  session_id?: string
  task?: TriggerTaskCandidate
  remote_write?: boolean
}

const TRIGGER_STATUS_KEYS = ['received', 'ready', 'converted', 'skipped', 'failed'] as const

export const TriggerHistoryPanel = memo(function TriggerHistoryPanel({ history, t, onChanged }: { history: TriggerHistoryResponse; t: Translate; onChanged: () => void }) {
  const summary = useMemo(() => history.summary || {}, [history.summary])
  const triggers = useMemo(() => history.events || [], [history.events])
  const [previewingId, setPreviewingId] = useState('')
  const [startingId, setStartingId] = useState('')
  const [preview, setPreview] = useState<TriggerStartPreviewResponse | null>(null)
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const setCurrentSession = useSessionStore((s) => s.setCurrentSession)
  const nextActionMeta = useMemo(() => ({
    color: triggerNextActionColor(summary.next_action || ''),
    label: triggerNextActionLabel(summary.next_action, t),
  }), [summary.next_action, t])
  const statusCounts = useMemo(
    () => TRIGGER_STATUS_KEYS.map((status) => ({
      color: triggerStatusColor(status),
      count: summary[status] || 0,
      label: triggerStatusLabel(status, t),
      status,
    })),
    [summary, t],
  )
  const visibleTriggers = useMemo(() => triggers.slice(0, 4), [triggers])

  const previewTrigger = useCallback(async (eventId: string) => {
    if (!eventId || previewingId) return
    setPreviewingId(eventId)
    try {
      const data = await api.post<TriggerStartPreviewResponse>('/triggers/start', { event_id: eventId, confirm: false })
      setPreview(data)
    } catch (err) {
      console.warn('[TriggerHistoryPanel] trigger 预览失败', err)
      setPreview(null)
    } finally {
      setPreviewingId('')
    }
  }, [previewingId])

  const startTrigger = useCallback(async (eventId: string, title: string, retry: boolean) => {
    if (!eventId || startingId) return
    const confirmed = await appConfirm(
      (retry ? t('events.trigger.confirmRetry') : t('events.trigger.confirmStart')).replace('{title}', title || eventId),
      retry ? t('events.trigger.confirmRetryTitle') : t('events.trigger.confirmTitle'),
    )
    if (!confirmed) return
    setStartingId(eventId)
    try {
      const data = await api.post<TriggerStartPreviewResponse>('/triggers/start', {
        event_id: eventId,
        session_id: sid,
        confirm: true,
      })
      if (data.session_id) setCurrentSession(data.session_id)
      toast(t('events.trigger.started'))
      setPreview(null)
      onChanged()
    } catch (err) {
      console.warn('[TriggerHistoryPanel] trigger 确认启动失败', err)
      toast(t('events.trigger.startFailed'))
    } finally {
      setStartingId('')
    }
  }, [onChanged, setCurrentSession, sid, startingId, t])

  if ((summary.total || 0) === 0 && triggers.length === 0) return null

  return (
    <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)', border: '1px solid var(--border)' }}>
      <div className="flex items-center justify-between gap-2">
        <div className="font-medium" style={{ color: 'var(--text)' }}>{t('events.triggers')}</div>
        <span className="rounded px-1.5 py-0.5" style={{ color: nextActionMeta.color, background: 'var(--bg)', fontSize: '10px' }}>
          {nextActionMeta.label}
        </span>
      </div>
      <div className="grid grid-cols-5 gap-1">
        {statusCounts.map((item) => (
          <TriggerStatusCount key={item.status} item={item} />
        ))}
      </div>
      {triggers.length > 0 && (
        <div className="space-y-1">
          {visibleTriggers.map((trigger) => (
            <div key={trigger.id || `${trigger.source}-${trigger.received_at}`} className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg)' }}>
              <div className="flex items-start gap-2">
                <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: triggerStatusColor(trigger.status || ''), fontSize: '10px' }}>
                  {triggerStatusLabel(trigger.status || '', t)}
                </span>
                <div className="flex-1 min-w-0">
                  <div className="truncate" style={{ color: 'var(--text)' }}>
                    {trigger.source || t('events.triggerUnknown')} / {trigger.event_type || t('events.triggerUnknown')}
                  </div>
                  <div className="font-mono truncate" style={{ color: 'var(--text2)', fontSize: '10px' }}>
                    {trigger.received_at ? formatEventTime(trigger.received_at) : trigger.id}
                  </div>
                </div>
                {trigger.id && (
                  <button
                    type="button"
                    aria-busy={previewingId === trigger.id}
                    aria-expanded={preview?.task?.id === trigger.id}
                    onClick={() => void previewTrigger(trigger.id || '')}
                    disabled={Boolean(previewingId)}
                    className="shrink-0 rounded px-1.5 py-0.5 transition-opacity disabled:opacity-50 hover:opacity-80"
                    style={{ background: 'var(--bg2)', color: triggerRetryable(trigger.status) ? 'var(--orange)' : 'var(--accent)', fontSize: '10px' }}
                  >
                    {previewingId === trigger.id ? t('events.trigger.previewing') : triggerRetryable(trigger.status) ? t('events.trigger.retryPreview') : t('events.trigger.preview')}
                  </button>
                )}
              </div>
              {trigger.status_reason && (
                <div className="leading-relaxed break-words" style={{ color: 'var(--orange)' }}>
                  {t('events.trigger.reason')}: {trigger.status_reason}
                </div>
              )}
              {trigger.payload_summary && (
                <div className="font-mono break-words" style={{ color: 'var(--text2)', fontSize: '10px' }}>
                  {payloadSummaryText(trigger.payload_summary)}
                </div>
              )}
              {preview?.task?.id === trigger.id && (
                <TriggerPreviewBlock
                  preview={preview}
                  t={t}
                  starting={startingId === trigger.id}
                  onStart={() => void startTrigger(trigger.id || '', preview?.task?.title || '', Boolean(preview?.retry))}
                />
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  )
})

const TriggerStatusCount = memo(function TriggerStatusCount({
  item,
}: {
  item: { color: string; count: number; label: string; status: string }
}) {
  return (
    <div className="rounded px-1.5 py-1 min-w-0" style={{ background: 'var(--bg)' }}>
      <div className="truncate" style={{ color: 'var(--text2)', fontSize: '10px' }}>{item.label}</div>
      <div className="font-mono" style={{ color: item.color, fontSize: '11px' }}>{item.count}</div>
    </div>
  )
})

const TriggerPreviewBlock = memo(function TriggerPreviewBlock({ preview, t, starting, onStart }: { preview: TriggerStartPreviewResponse | null; t: Translate; starting: boolean; onStart: () => void }) {
  const task = preview?.task
  if (!task) return null

  return (
    <div className="pt-1 space-y-1" style={{ borderTop: '1px solid var(--border)' }}>
      <div className="flex items-start gap-1.5">
        <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--green)', fontSize: '10px' }}>
          {preview?.retry ? t('events.trigger.retryDryRun') : t('events.trigger.dryRun')}
        </span>
        <span className="min-w-0 flex-1 break-words" style={{ color: 'var(--text)' }}>
          {task.title || t('events.trigger.task')}
        </span>
        <span className="shrink-0" style={{ color: preview?.remote_write ? 'var(--orange)' : 'var(--text2)', fontSize: '10px' }}>
          {t('events.trigger.remoteWrite')}: {booleanLabel(Boolean(preview?.remote_write), t)}
        </span>
      </div>
      {preview?.retry && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--orange)' }}>
          {t('events.trigger.originalStatus')}: {triggerStatusLabel(preview.original_status, t)}
          {preview.original_status_reason ? ` / ${preview.original_status_reason}` : ''}
        </div>
      )}
      {task.prompt && (
        <div className="font-mono break-words" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          {t('events.trigger.prompt')}: {clampText(task.prompt, 220)}
        </div>
      )}
      <div className="flex justify-end">
        <button
          type="button"
          aria-busy={starting}
          onClick={onStart}
          disabled={starting}
          className="rounded px-2 py-1 transition-opacity disabled:opacity-50 hover:opacity-80"
          style={{ background: 'var(--accent)', color: '#fff', fontSize: '10px' }}
        >
          {starting ? t('events.trigger.starting') : preview?.retry ? t('events.trigger.retryStart') : t('events.trigger.start')}
        </button>
      </div>
    </div>
  )
})

function triggerStatusLabel(status: string | undefined, t: Translate) {
  switch (status) {
    case 'received': return t('events.trigger.received')
    case 'ready': return t('events.trigger.ready')
    case 'converted': return t('events.trigger.converted')
    case 'skipped': return t('events.trigger.skipped')
    case 'failed': return t('events.trigger.failed')
    default: return status || t('status.unknown')
  }
}

function triggerRetryable(status: string | undefined) {
  return status === 'failed' || status === 'skipped'
}

function triggerStatusColor(status: string) {
  switch (status) {
    case 'converted':
      return 'var(--green)'
    case 'failed':
      return 'var(--red)'
    case 'skipped':
      return 'var(--orange)'
    default:
      return 'var(--text2)'
  }
}

function triggerNextActionLabel(action: string | undefined, t: Translate) {
  switch (action) {
    case 'review_failed_triggers': return t('events.trigger.next.failed')
    case 'review_pending_triggers': return t('events.trigger.next.pending')
    case 'wait_for_next_trigger': return t('events.trigger.next.wait')
    default: return action || t('events.trigger.next.wait')
  }
}

function triggerNextActionColor(action: string) {
  switch (action) {
    case 'review_failed_triggers':
      return 'var(--orange)'
    case 'review_pending_triggers':
      return 'var(--accent)'
    default:
      return 'var(--text2)'
  }
}

function payloadSummaryText(payload: Record<string, unknown>) {
  const parts = Object.entries(payload)
    .slice(0, 4)
    .map(([key, value]) => `${key}: ${compactValue(value)}`)
  return parts.join(' / ')
}

function compactValue(value: unknown): string {
  if (typeof value === 'string') return value.length > 60 ? `${value.slice(0, 60)}...` : value
  if (typeof value === 'number' || typeof value === 'boolean') return String(value)
  if (Array.isArray(value)) return `[${value.length}]`
  if (value && typeof value === 'object') return '{...}'
  return ''
}

function clampText(value: string, maxLength: number) {
  return value.length > maxLength ? `${value.slice(0, maxLength)}...` : value
}

function formatEventTime(value: string) {
  const time = new Date(value)
  return Number.isNaN(time.getTime()) ? value : time.toLocaleString()
}

function booleanLabel(value: boolean, t: Translate) {
  return value ? t('common.yes') : t('common.no')
}

function toast(message: string) {
  try { document.dispatchEvent(new CustomEvent('alaric-toast', { detail: message })) } catch { /* ignore */ }
}
