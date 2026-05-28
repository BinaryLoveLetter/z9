import { useCallback, useEffect, useMemo, useState } from 'react'
import { Activity, AlertCircle, CheckCircle2, ChevronDown, ChevronRight, Download, FileText, MessageSquare, RefreshCw, RotateCcw, Wrench, XCircle, Zap } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation, type TranslationKey } from '../../i18n'
import Skeleton from '../common/Skeleton'
import { appConfirm } from '../common/AppDialog'

import { useSessionStore } from '../../store/sessionStore'

interface SessionEvent {
  id: string
  type: string
  thread_id?: string
  position: number
  data?: unknown
  created_at?: string
}

interface TriggerEventData {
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

interface TriggerHistorySummary {
  total?: number
  received?: number
  ready?: number
  converted?: number
  skipped?: number
  failed?: number
  next_action?: string
}

interface TriggerHistoryResponse {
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

interface TaskRunData {
  run_id?: string
  status?: string
  message?: string
  timestamp_ms?: number
}

interface FinalReportData {
  run_id?: string
  status?: string
  summary?: string
  retry_count?: number
  capability_status?: Record<string, string>
  policy_snapshot?: PolicySnapshotData
  runner_environment?: RunnerEnvironmentData
  runner_plan?: RunnerPlanData
  cloud_runner?: CloudRunnerAuditData
  evidence_gate?: {
    status?: string
    missing?: string[]
  }
  validation?: {
    status?: string
    message?: string
    counts?: Record<string, number>
    results?: Array<{ id?: string; title?: string; status?: string; command?: string; summary?: string }>
  }
  changed_files?: RunDiffSummaryFile[]
  remaining_risks?: string[]
  next_steps?: string[]
}

interface DeliverySummaryData {
  overall_status?: string
  validation_status?: string
  evidence_status?: string
  diff_files?: number
  runner_mode?: string
  cloud_status?: string
  cloud_readiness_gate?: string
  handshake_status?: string
  handshake_reason?: string
  missing_evidence?: string[]
  blocked_reason_groups?: BlockedReasonGroup[]
  recommended_next_action?: string
}

interface BlockedReasonGroup {
  id: string
  label: string
  items: string[]
}

type EvidenceTabId = 'timeline' | 'files' | 'diff'

interface CloudRunnerAuditData {
  status?: string
  readiness_gate?: string
  missing?: string[]
  blocked_reasons?: string[]
  next_action?: string
  handshake_status?: string
  handshake_reason?: string
  handshake_message?: string
  handshake_next_action?: string
}

interface PolicySnapshotData {
  permission_mode?: string
  sandbox?: {
    enabled?: boolean
    level?: string
    driver?: string
    network_allowed?: boolean
    protect_sensitive?: boolean
  }
  execution_policy?: {
    allowed?: string[]
    ask?: string[]
    deny?: string[]
  }
  sensitive_rules?: {
    deny_paths?: string[]
    content_patterns?: string[]
    secret_scanning?: boolean
  }
}

interface RunnerEnvironmentData {
  version?: number
  repository?: {
    working_dir?: string
    branch?: string
    dirty_files?: number
  }
  profile?: {
    id?: string
    name?: string
    sandbox_level?: string
    network_allowed?: boolean
    package_managers?: string[]
  }
  allowed_commands?: string[]
  denied_commands?: string[]
  validation?: Array<{ category?: string; label?: string; command?: string; working_dir?: string }>
}

interface RunnerPlanData {
  target_kind?: string
  execution_mode?: string
  environment_package_version?: number
  fallback_to?: string
  fallback_reason?: string
}

interface RunTimelineItem {
  kind?: string
  name?: string
  status?: string
  target?: string
  summary?: string
  call_id?: string
  test_status?: string
  test_command?: string
  timestamp_ms?: number
  is_error?: boolean
}

interface RunArtifactData {
  run_id?: string
  artifact_type?: string
  summary?: string
  items?: RunTimelineItem[]
  files?: RunDiffSummaryFile[] | RunUnifiedDiffFile[]
}

interface RunDiffSummaryFile {
  path?: string
  kind?: string
  summary?: string
  source?: string
  truncated?: boolean
  blocked_reason?: string
}

interface RunUnifiedDiffLine {
  type?: 'context' | 'add' | 'remove' | 'meta' | string
  text?: string
}

interface RunUnifiedDiffFile extends RunDiffSummaryFile {
  added?: number
  removed?: number
  lines?: RunUnifiedDiffLine[]
}

interface RunDetails {
  runId: string
  latestStatus: string
  taskEvents: TaskRunData[]
  report?: FinalReportData
  timeline?: RunTimelineItem[]
  diffSummary?: RunDiffSummaryFile[]
  unifiedDiff?: RunUnifiedDiffFile[]
}

type Translate = (key: TranslationKey, fallback?: string) => string

export default function EventsTab() {
  const { t } = useTranslation()
  const [events, setEvents] = useState<SessionEvent[]>([])
  const [triggerHistory, setTriggerHistory] = useState<TriggerHistoryResponse | null>(null)
  const [loading, setLoading] = useState(false)
  const [triggerLoading, setTriggerLoading] = useState(false)
  const [expandedRun, setExpandedRun] = useState<string | null | undefined>(undefined)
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
      setEvents([])
    } else {
      if (!quiet) setLoading(true)
      try {
        const data = await api.get<{ events?: SessionEvent[] }>(`/session/events?session_id=${sid}&limit=80`)
        setEvents(data.events || [])
      } catch {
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
    const timer = setInterval(() => { void loadEvents(true) }, 5000)
    return () => {
      clearTimeout(initialTimer)
      clearInterval(timer)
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

function TriggerHistoryPanel({ history, t, onChanged }: { history: TriggerHistoryResponse; t: Translate; onChanged: () => void }) {
  const summary = history.summary || {}
  const triggers = history.events || []
  const [previewingId, setPreviewingId] = useState('')
  const [startingId, setStartingId] = useState('')
  const [preview, setPreview] = useState<TriggerStartPreviewResponse | null>(null)
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const setCurrentSession = useSessionStore((s) => s.setCurrentSession)
  if ((summary.total || 0) === 0 && triggers.length === 0) return null

  const previewTrigger = async (eventId: string) => {
    if (!eventId || previewingId) return
    setPreviewingId(eventId)
    try {
      const data = await api.post<TriggerStartPreviewResponse>('/triggers/start', { event_id: eventId, confirm: false })
      setPreview(data)
    } catch {
      setPreview(null)
    } finally {
      setPreviewingId('')
    }
  }

  const startTrigger = async (eventId: string, title: string, retry: boolean) => {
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
    } catch {
      toast(t('events.trigger.startFailed'))
    } finally {
      setStartingId('')
    }
  }

  return (
    <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)', border: '1px solid var(--border)' }}>
      <div className="flex items-center justify-between gap-2">
        <div className="font-medium" style={{ color: 'var(--text)' }}>{t('events.triggers')}</div>
        <span className="rounded px-1.5 py-0.5" style={{ color: triggerNextActionColor(summary.next_action || ''), background: 'var(--bg)', fontSize: '10px' }}>
          {triggerNextActionLabel(summary.next_action, t)}
        </span>
      </div>
      <div className="grid grid-cols-5 gap-1">
        {([
          ['received', summary.received],
          ['ready', summary.ready],
          ['converted', summary.converted],
          ['skipped', summary.skipped],
          ['failed', summary.failed],
        ] as Array<[string, number | undefined]>).map(([status, count]) => (
          <div key={status} className="rounded px-1.5 py-1 min-w-0" style={{ background: 'var(--bg)' }}>
            <div className="truncate" style={{ color: 'var(--text2)', fontSize: '10px' }}>{triggerStatusLabel(status, t)}</div>
            <div className="font-mono" style={{ color: triggerStatusColor(status), fontSize: '11px' }}>{count || 0}</div>
          </div>
        ))}
      </div>
      {triggers.length > 0 && (
        <div className="space-y-1">
          {triggers.slice(0, 4).map((trigger) => (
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
}

function TriggerPreviewBlock({ preview, t, starting, onStart }: { preview: TriggerStartPreviewResponse | null; t: Translate; starting: boolean; onStart: () => void }) {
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
}

function RunDetailsCard({ run, sessionId, t, expanded, onToggle }: { run: RunDetails; sessionId: string; t: Translate; expanded: boolean; onToggle: () => void }) {
  const [exporting, setExporting] = useState(false)
  const [evidenceTab, setEvidenceTab] = useState<EvidenceTabId>('timeline')
  const report = run.report
  const validation = report?.validation
  const latest = run.taskEvents[run.taskEvents.length - 1]
  const risks = report?.remaining_risks || []
  const nextSteps = report?.next_steps || []
  const changedFiles = (run.diffSummary && run.diffSummary.length > 0) ? run.diffSummary : (report?.changed_files || [])
  const results = validation?.results || []
  const timeline = run.timeline || []
  const unifiedDiff = run.unifiedDiff || []
  const validationCounts = validationCountsSummary(validation?.counts, t)
  const canExport = Boolean(sessionId && run.runId)
  const contextGroups = runContextGroups(report, t)
  const deliverySummary = buildDeliverySummary(report, run.diffSummary, t)
  const evidenceTabs = evidenceTabOptions(timeline, changedFiles, unifiedDiff, t)
  const activeEvidenceTab = evidenceTabs.some((tab) => tab.id === evidenceTab) ? evidenceTab : evidenceTabs[0]?.id

  const exportAudit = async () => {
    if (!canExport || exporting) return
    setExporting(true)
    try {
      const response = await api.get<{ export?: unknown }>(
        `/audit/export?session_id=${encodeURIComponent(sessionId)}&run_id=${encodeURIComponent(run.runId)}`,
      )
      const body = JSON.stringify(response.export || response, null, 2)
      const blob = new Blob([body], { type: 'application/json' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `alaric-audit-${safeFilePart(run.runId)}.json`
      a.click()
      URL.revokeObjectURL(url)
      toast(t('events.auditExported'))
    } catch {
      toast(t('events.auditExportFailed'))
    } finally {
      setExporting(false)
    }
  }

  return (
    <div className="rounded overflow-hidden" style={{ background: 'var(--bg3)', border: '1px solid var(--border)' }}>
      <button
        type="button"
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-2 py-2 text-left hover:opacity-90"
      >
        {expanded ? <ChevronDown size={13} /> : <ChevronRight size={13} />}
        {statusIcon(run.latestStatus)}
        <span className="flex-1 min-w-0 truncate" style={{ color: 'var(--text)' }}>
          {report?.summary || latest?.message || statusLabel(run.latestStatus, t)}
        </span>
        <span className="shrink-0 rounded px-1.5 py-0.5" style={{ color: statusColor(run.latestStatus), background: 'var(--bg)' }}>
          {statusLabel(run.latestStatus, t)}
        </span>
      </button>

      {expanded && (
        <div className="px-2 pb-2 space-y-2" style={{ color: 'var(--text2)' }}>
          <div className="flex items-center justify-between gap-2 font-mono" style={{ fontSize: '10px' }}>
            <span className="truncate">{run.runId}</span>
            <div className="shrink-0 flex items-center gap-1">
              {typeof report?.retry_count === 'number' && report.retry_count > 0 && (
                <span className="flex items-center gap-1"><RotateCcw size={10} />{report.retry_count}</span>
              )}
              <button
                type="button"
                onClick={exportAudit}
                disabled={!canExport || exporting}
                title={t('events.auditExport')}
                className="p-1 rounded transition-opacity disabled:opacity-40 hover:opacity-80"
                style={{ color: 'var(--text2)', background: 'var(--bg)' }}
              >
                <Download size={11} className={exporting ? 'animate-pulse' : ''} />
              </button>
            </div>
          </div>

          <div className="flex flex-wrap gap-1">
            {run.taskEvents.map((item, index) => (
              <span key={`${item.status}-${index}`} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: statusColor(item.status || '') }}>
                {statusLabel(item.status || '', t)}
              </span>
            ))}
          </div>

          {deliverySummary && (
            <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
              <div className="flex items-center justify-between gap-2">
                <span style={{ color: 'var(--text)' }}>{t('events.deliverySummary')}</span>
                <span className="shrink-0 rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: deliveryStatusColor(deliverySummary.overall_status || '') }}>
                  {deliveryStatusLabel(deliverySummary.overall_status, t)}
                </span>
              </div>
              <div className="flex flex-wrap gap-1">
                {deliverySummary.validation_status && (
                  <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(deliverySummary.validation_status) }}>
                    {t('events.validation')}: {validationLabel(deliverySummary.validation_status, t)}
                  </span>
                )}
                {deliverySummary.evidence_status && (
                  <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(deliverySummary.evidence_status) }}>
                    {t('events.evidence')}: {deliverySummary.evidence_status}
                  </span>
                )}
                {deliverySummary.runner_mode && (
                  <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
                    {t('events.runnerMode')}: {deliverySummary.runner_mode}
                  </span>
                )}
                {deliverySummary.cloud_status && (
                  <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(deliverySummary.cloud_status) }}>
                    {t('events.cloud')}: {deliverySummary.cloud_status}
                  </span>
                )}
                {deliverySummary.handshake_status && (
                  <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(deliverySummary.handshake_status) }}>
                    {t('events.handshake')}: {deliverySummary.handshake_status}
                  </span>
                )}
                {typeof deliverySummary.diff_files === 'number' && (
                  <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
                    {t('events.diffFiles')}: {deliverySummary.diff_files}
                  </span>
                )}
              </div>
              {(deliverySummary.missing_evidence || []).length > 0 && (
                <div className="leading-relaxed break-words" style={{ color: 'var(--orange)' }}>
                  {t('events.missingEvidence')}: {(deliverySummary.missing_evidence || []).join(', ')}
                </div>
              )}
              {(deliverySummary.blocked_reason_groups || []).length > 0 && (
                <div className="space-y-1">
                  <div style={{ color: 'var(--text)' }}>{t('events.blockedReasons')}</div>
                  {(deliverySummary.blocked_reason_groups || []).map((group) => (
                    <div key={group.id} className="flex items-start gap-1.5">
                      <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)', fontSize: '10px' }}>
                        {group.label}
                      </span>
                      <div className="flex flex-wrap gap-1 min-w-0">
                        {group.items.map((item) => (
                          <span key={item} className="rounded px-1.5 py-0.5 break-words" style={{ background: 'var(--bg2)', color: 'var(--orange)' }}>
                            {item}
                          </span>
                        ))}
                      </div>
                    </div>
                  ))}
                </div>
              )}
              {deliverySummary.recommended_next_action && (
                <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
                  {deliverySummary.recommended_next_action}
                </div>
              )}
            </div>
          )}

          {typeof report?.retry_count === 'number' && report.retry_count > 0 && (
            <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
              <div className="flex items-center justify-between gap-2">
                <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
                  <RotateCcw size={12} />{t('events.retrySummary')}
                </span>
                <span className="shrink-0 rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(report.status || '') }}>
                  {statusLabel(report.status || '', t)}
                </span>
              </div>
              <div className="flex flex-wrap gap-1">
                <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
                  {t('events.retryCount')}: {report.retry_count}
                </span>
                {validation?.status && (
                  <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(validation.status) }}>
                    {t('events.validation')}: {validationLabel(validation.status, t)}
                  </span>
                )}
              </div>
              <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
                {retrySummaryText(report.retry_count, report.status, validation?.status, t)}
              </div>
            </div>
          )}

          {validation && (
            <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
              <div className="flex items-center justify-between">
                <span style={{ color: 'var(--text)' }}>{t('events.validation')}</span>
                <span style={{ color: statusColor(validation.status || '') }}>{validationLabel(validation.status || '', t)}</span>
              </div>
              {validationCounts && (
                <div className="rounded px-1.5 py-1" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
                  {validationCounts}
                </div>
              )}
              {validation.message && (
                <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)' }}>
                  {validation.message}
                </div>
              )}
              {results.slice(0, 4).map((item) => (
                <div key={item.id || item.title} className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
                  <div className="flex items-start gap-2">
                    <span className="flex-1 min-w-0 break-words" style={{ color: 'var(--text)' }}>{item.title || item.id}</span>
                    <span className="shrink-0" style={{ color: statusColor(item.status || '') }}>{validationLabel(item.status || '', t)}</span>
                  </div>
                  {item.command && (
                    <div className="font-mono break-words" style={{ color: 'var(--text2)', fontSize: '10px' }}>
                      {item.command}
                    </div>
                  )}
                  {item.summary && (
                    <div className="leading-relaxed break-words" style={{ color: 'var(--text2)' }}>
                      {item.summary}
                    </div>
                  )}
                </div>
              ))}
              {results.length > 4 && (
                <div style={{ color: 'var(--text2)' }}>{remainingText(results.length - 4, 'events.moreValidation', t)}</div>
              )}
            </div>
          )}

          {contextGroups.length > 0 && (
            <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
              <div style={{ color: 'var(--text)' }}>{t('events.context')}</div>
              <div className="space-y-1">
                {contextGroups.map((group) => (
                  <div key={group.label} className="flex items-start gap-1.5">
                    <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)', fontSize: '10px' }}>
                      {group.label}
                    </span>
                    <div className="flex flex-wrap gap-1 min-w-0">
                      {group.items.map((item) => (
                        <span key={item} className="rounded px-1.5 py-0.5 break-words" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
                          {item}
                        </span>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          {evidenceTabs.length > 0 && (
            <div className="space-y-1.5">
              <div className="flex items-center justify-between gap-2">
                <span style={{ color: 'var(--text)' }}>{t('events.evidenceDetails')}</span>
                <div className="flex gap-1 rounded p-0.5" style={{ background: 'var(--bg)' }}>
                  {evidenceTabs.map((tab) => (
                    <button
                      key={tab.id}
                      type="button"
                      onClick={() => setEvidenceTab(tab.id)}
                      className="rounded px-1.5 py-0.5 transition-opacity hover:opacity-80"
                      style={{
                        background: activeEvidenceTab === tab.id ? 'var(--bg2)' : 'transparent',
                        color: activeEvidenceTab === tab.id ? 'var(--text)' : 'var(--text2)',
                        fontSize: '10px',
                      }}
                    >
                      {tab.label}
                    </button>
                  ))}
                </div>
              </div>

              {activeEvidenceTab === 'timeline' && timeline.length > 0 && (
                <div className="space-y-1">
                  {timeline.slice(0, 6).map((item, index) => (
                    <div key={`${item.kind || 'event'}-${item.call_id || index}`} className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg)' }}>
                      <div className="flex items-start gap-2">
                        <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(item.status || item.test_status || ''), fontSize: '10px' }}>
                          {timelineKindLabel(item.kind, t)}
                        </span>
                        <span className="flex-1 min-w-0 break-words" style={{ color: 'var(--text)' }}>
                          {timelineItemTitle(item)}
                        </span>
                      </div>
                      {(item.target || item.summary || item.test_command) && (
                        <div className="font-mono break-words" style={{ color: 'var(--text2)', fontSize: '10px' }}>
                          {item.target || item.summary || item.test_command}
                        </div>
                      )}
                    </div>
                  ))}
                  {timeline.length > 6 && (
                    <div style={{ color: 'var(--text2)' }}>{remainingText(timeline.length - 6, 'events.moreTimeline', t)}</div>
                  )}
                </div>
              )}

              {activeEvidenceTab === 'files' && changedFiles.length > 0 && (
                <div className="space-y-1">
                  {changedFiles.slice(0, 6).map((file) => (
                    <div key={file.path} className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg)' }}>
                      <div className="flex items-start gap-2">
                        <span className="flex-1 min-w-0 font-mono break-words" style={{ color: 'var(--text)', fontSize: '10px' }}>
                          {file.path}
                        </span>
                        {(file.kind || file.source || file.truncated) && (
                          <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)', fontSize: '10px' }}>
                            {fileKindLabel(file.kind, t)}{file.source ? ` / ${file.source}` : ''}{file.truncated ? ` / ${t('events.truncated')}` : ''}
                          </span>
                        )}
                      </div>
                      {file.summary && (
                        <div className="leading-relaxed break-words" style={{ color: 'var(--text2)' }}>
                          {file.summary}
                        </div>
                      )}
                      {file.blocked_reason && (
                        <div className="leading-relaxed break-words" style={{ color: 'var(--orange)' }}>
                          {file.blocked_reason}
                        </div>
                      )}
                    </div>
                  ))}
                  {changedFiles.length > 6 && (
                    <div style={{ color: 'var(--text2)' }}>{remainingText(changedFiles.length - 6, 'events.moreFiles', t)}</div>
                  )}
                </div>
              )}

              {activeEvidenceTab === 'diff' && unifiedDiff.length > 0 && (
                <div className="space-y-1">
                  {unifiedDiff.slice(0, 3).map((file) => {
                    const lines = file.lines || []
                    return (
                      <div key={file.path} className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg)' }}>
                        <div className="flex items-start gap-2">
                          <span className="flex-1 min-w-0 font-mono break-words" style={{ color: 'var(--text)', fontSize: '10px' }}>
                            {file.path}
                          </span>
                          <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)', fontSize: '10px' }}>
                            +{file.added || 0} / -{file.removed || 0}{file.source ? ` / ${file.source}` : ''}{file.truncated ? ` / ${t('events.truncated')}` : ''}
                          </span>
                        </div>
                        {file.blocked_reason && (
                          <div className="leading-relaxed break-words" style={{ color: 'var(--orange)' }}>
                            {file.blocked_reason}
                          </div>
                        )}
                        {lines.length > 0 && (
                          <div className="rounded overflow-hidden font-mono" style={{ background: 'var(--bg2)', fontSize: '10px' }}>
                            {lines.slice(0, 8).map((line, index) => (
                              <div
                                key={`${file.path}-${index}`}
                                className="px-1 py-0.5 whitespace-pre-wrap break-words"
                                style={{ color: diffLineColor(line.type) }}
                              >
                                {diffLinePrefix(line.type)}{line.text || ''}
                              </div>
                            ))}
                            {lines.length > 8 && (
                              <div className="px-1 py-0.5" style={{ color: 'var(--text2)' }}>
                                {remainingText(lines.length - 8, 'events.moreDiffLines', t)}
                              </div>
                            )}
                          </div>
                        )}
                      </div>
                    )
                  })}
                  {unifiedDiff.length > 3 && (
                    <div style={{ color: 'var(--text2)' }}>{remainingText(unifiedDiff.length - 3, 'events.moreDiffFiles', t)}</div>
                  )}
                </div>
              )}
            </div>
          )}

          {risks.length > 0 && (
            <div className="space-y-1">
              <div style={{ color: 'var(--text)' }}>{t('events.risks')}</div>
              {risks.slice(0, 3).map((risk) => (
                <div key={risk} className="flex items-start gap-1.5" style={{ color: 'var(--orange)' }}>
                  <AlertCircle size={11} className="shrink-0 mt-0.5" />
                  <span>{risk}</span>
                </div>
              ))}
            </div>
          )}

          {nextSteps.length > 0 && (
            <div className="space-y-1">
              <div style={{ color: 'var(--text)' }}>{t('events.nextSteps')}</div>
              {nextSteps.slice(0, 2).map((step) => (
                <div key={step} className="rounded px-1.5 py-1" style={{ background: 'var(--bg)' }}>{step}</div>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

function buildRunDetails(events: SessionEvent[]): RunDetails[] {
  const runs = new Map<string, RunDetails>()
  for (const evt of events) {
    if (evt.type !== 'task.run' && evt.type !== 'run.report' && evt.type !== 'run.artifact') continue
    const data = asRecord(evt.data)
    const runId = stringValue(data.run_id || evt.thread_id)
    if (!runId) continue
    const run = runs.get(runId) || { runId, latestStatus: '', taskEvents: [] }
    if (evt.type === 'task.run') {
      const task = data as TaskRunData
      if (task.status) run.latestStatus = task.status
      run.taskEvents.push(task)
    } else {
      if (evt.type === 'run.report') {
        const report = data as FinalReportData
        run.report = report
        if (report.status) run.latestStatus = report.status
      } else {
        const artifact = data as RunArtifactData
        if (artifact.artifact_type === 'timeline' && Array.isArray(artifact.items)) {
          run.timeline = artifact.items
        } else if (artifact.artifact_type === 'diff_summary' && Array.isArray(artifact.files)) {
          run.diffSummary = artifact.files as RunDiffSummaryFile[]
        } else if (artifact.artifact_type === 'unified_diff' && Array.isArray(artifact.files)) {
          run.unifiedDiff = artifact.files as RunUnifiedDiffFile[]
        }
      }
    }
    runs.set(runId, run)
  }
  return Array.from(runs.values()).reverse()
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

function statusIcon(status: string) {
  switch (status) {
    case 'done':
    case 'passed':
      return <CheckCircle2 size={13} style={{ color: 'var(--green)' }} />
    case 'failed':
      return <XCircle size={13} style={{ color: 'var(--red)' }} />
    case 'retrying':
      return <RotateCcw size={13} style={{ color: 'var(--orange)' }} />
    default:
      return <Activity size={13} style={{ color: 'var(--accent)' }} />
  }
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

function validationLabel(status: string, t: Translate) {
  return statusLabel(status, t)
}

function validationCountsSummary(counts: Record<string, number> | undefined, t: Translate) {
  if (!counts) return ''
  const parts = [
    ['passed', t('status.passed')],
    ['failed', t('status.failed')],
    ['running', t('status.running')],
    ['pending', t('status.pending')],
    ['skipped', t('status.skipped')],
  ]
    .map(([key, label]) => {
      const value = counts[key]
      return typeof value === 'number' && value > 0 ? `${label} ${value}` : ''
    })
    .filter(Boolean)
  return parts.join(' / ')
}

function retrySummaryText(retryCount: number, reportStatus: string | undefined, validationStatus: string | undefined, t: Translate) {
  const report = (reportStatus || '').trim().toLowerCase()
  const validation = (validationStatus || '').trim().toLowerCase()
  if (report === 'done' && (!validation || validation === 'passed')) {
    return t('events.retrySummaryResolved').replace('{count}', String(retryCount))
  }
  if (report === 'failed' || validation === 'failed') {
    return t('events.retrySummaryFailed').replace('{count}', String(retryCount))
  }
  return t('events.retrySummaryReview').replace('{count}', String(retryCount))
}

function evidenceTabOptions(timeline: RunTimelineItem[], files: RunDiffSummaryFile[], diff: RunUnifiedDiffFile[], t: Translate) {
  const options: Array<{ id: EvidenceTabId; label: string }> = []
  if (timeline.length > 0) options.push({ id: 'timeline', label: t('events.timeline') })
  if (files.length > 0) options.push({ id: 'files', label: t('events.files') })
  if (diff.length > 0) options.push({ id: 'diff', label: t('events.unifiedDiff') })
  return options
}

function fileKindLabel(kind: string | undefined, t: Translate) {
  switch (kind) {
    case 'create':
    case 'created':
    case 'added':
      return t('file.kind.create')
    case 'delete':
    case 'deleted':
    case 'removed':
      return t('file.kind.delete')
    case 'rename':
    case 'renamed':
      return t('file.kind.rename')
    case 'modify':
    case 'modified':
    case 'update':
    case 'updated':
      return t('file.kind.modify')
    default:
      return kind || t('file.kind.change')
  }
}

function timelineKindLabel(kind: string | undefined, t: Translate) {
  switch (kind) {
    case 'tool': return t('events.timeline.tool')
    case 'tool_result': return t('events.timeline.result')
    case 'validation_start': return t('events.timeline.validationStart')
    case 'validation_summary': return t('events.timeline.validation')
    case 'execution_retry': return t('events.timeline.retry')
    case 'error': return t('events.timeline.error')
    case 'abort': return t('events.timeline.abort')
    default: return kind || t('events.timeline.event')
  }
}

function timelineItemTitle(item: RunTimelineItem) {
  return item.name || item.summary || item.status || item.test_status || item.kind || ''
}

function diffLineColor(type: string | undefined) {
  switch (type) {
    case 'add':
      return 'var(--green)'
    case 'remove':
      return 'var(--red)'
    case 'meta':
      return 'var(--accent)'
    default:
      return 'var(--text2)'
  }
}

function diffLinePrefix(type: string | undefined) {
  switch (type) {
    case 'add':
      return '+ '
    case 'remove':
      return '- '
    default:
      return ''
  }
}

function runContextGroups(report: FinalReportData | undefined, t: Translate) {
  if (!report) return []
  const groups: Array<{ label: string; items: string[] }> = []

  const capabilityItems = Object.entries(report.capability_status || {})
    .filter(([capability, status]) => capability && status)
    .slice(0, 4)
    .map(([capability, status]) => `${capability}: ${status}`)
  if (capabilityItems.length > 0) groups.push({ label: t('events.capability'), items: capabilityItems })

  const policy = report.policy_snapshot
  const policyItems = compactStrings([
    labelValue(t('events.permissionMode'), policy?.permission_mode),
    labelValue(t('events.sandbox'), policy?.sandbox?.level || policy?.sandbox?.driver),
    typeof policy?.sandbox?.network_allowed === 'boolean' ? labelValue(t('events.network'), booleanLabel(policy.sandbox.network_allowed, t)) : '',
    typeof policy?.sandbox?.protect_sensitive === 'boolean' ? labelValue(t('events.protected'), booleanLabel(policy.sandbox.protect_sensitive, t)) : '',
  ])
  if (policyItems.length > 0) groups.push({ label: t('events.policy'), items: policyItems })

  const environment = report.runner_environment
  const dirtyFiles = environment?.repository?.dirty_files
  const environmentItems = compactStrings([
    labelValue(t('events.branch'), environment?.repository?.branch),
    typeof dirtyFiles === 'number' ? labelValue(t('events.dirtyFiles'), String(dirtyFiles)) : '',
    labelValue(t('events.profile'), environment?.profile?.name || environment?.profile?.id),
    Array.isArray(environment?.validation) ? labelValue(t('events.validationCommands'), String(environment.validation.length)) : '',
  ])
  if (environmentItems.length > 0) groups.push({ label: t('events.environment'), items: environmentItems })

  const runnerPlan = report.runner_plan
  const runnerItems = compactStrings([
    labelValue(t('events.runnerMode'), runnerPlan?.execution_mode),
    labelValue(t('events.runnerKind'), runnerPlan?.target_kind),
    typeof runnerPlan?.environment_package_version === 'number' ? labelValue(t('events.environmentVersion'), String(runnerPlan.environment_package_version)) : '',
    labelValue(t('events.fallback'), runnerPlan?.fallback_to),
    labelValue(t('events.fallbackReason'), runnerPlan?.fallback_reason),
  ])
  if (runnerItems.length > 0) groups.push({ label: t('events.runner'), items: runnerItems })

  return groups
}

function buildDeliverySummary(report: FinalReportData | undefined, diffSummary: RunDiffSummaryFile[] | undefined, t: Translate): DeliverySummaryData | null {
  if (!report) return null
  const validationStatus = report.validation?.status
  const evidenceStatus = report.evidence_gate?.status
  const missingEvidence = evidenceGateMissing(report)
  const runnerMode = report.runner_plan?.execution_mode
  const cloudRunner = report.cloud_runner
  const summary: DeliverySummaryData = {
    overall_status: deliveryOverallStatus(report.status, validationStatus, missingEvidence),
    validation_status: validationStatus,
    evidence_status: evidenceStatus,
    diff_files: diffSummary?.length || report.changed_files?.length || 0,
    runner_mode: runnerMode,
    cloud_status: cloudRunner?.status,
    cloud_readiness_gate: cloudRunner?.readiness_gate,
    handshake_status: cloudRunner?.handshake_status,
    handshake_reason: cloudRunner?.handshake_reason,
    missing_evidence: missingEvidence,
    blocked_reason_groups: buildBlockedReasonGroups(report, t),
    recommended_next_action: deliveryNextAction(report.status, validationStatus, missingEvidence, t),
  }
  return summary
}

function buildBlockedReasonGroups(report: FinalReportData, t: Translate): BlockedReasonGroup[] {
  const groups: BlockedReasonGroup[] = []
  const validationItems = validationBlockedReasons(report)
  if (validationItems.length > 0) groups.push({ id: 'validation', label: t('events.validation'), items: validationItems })
  const evidenceItems = evidenceGateMissing(report)
  if (evidenceItems.length > 0) groups.push({ id: 'evidence', label: t('events.evidence'), items: evidenceItems })
  const runnerItems = compactStrings([report.runner_plan?.fallback_reason || ''])
  if (runnerItems.length > 0) groups.push({ id: 'runner', label: t('events.runner'), items: runnerItems })
  const cloud = report.cloud_runner
  const cloudItems = uniqueDisplayStrings([
    ...stringArray(cloud?.blocked_reasons),
    ...stringArray(cloud?.missing),
    cloud?.readiness_gate === 'blocked' ? cloud?.next_action || '' : '',
  ])
  if (cloudItems.length > 0) groups.push({ id: 'cloud', label: t('events.cloud'), items: cloudItems })
  const handshakeItems = compactStrings([cloud?.handshake_reason || '', cloud?.handshake_message || '', cloud?.handshake_next_action || ''])
  if (handshakeItems.length > 0) groups.push({ id: 'handshake', label: t('events.handshake'), items: uniqueDisplayStrings(handshakeItems) })
  return groups
}

function validationBlockedReasons(report: FinalReportData): string[] {
  const validation = report.validation
  if (!validation) return []
  const status = (validation.status || '').trim().toLowerCase()
  const items = compactStrings([status === 'failed' || status === 'not_run' || status === 'skipped' ? validation.message || '' : ''])
  for (const result of validation.results || []) {
    const resultStatus = (result.status || '').trim().toLowerCase()
    if (resultStatus !== 'failed' && resultStatus !== 'skipped') continue
    items.push(compactStrings([result.title || result.id || '', result.summary || '']).join(': '))
  }
  return uniqueDisplayStrings(items)
}

function evidenceGateMissing(report: FinalReportData): string[] {
  const missing = report.evidence_gate?.missing
  if (Array.isArray(missing)) {
    return missing.map((item) => stringValue(item)).filter(Boolean).slice(0, 20)
  }
  return []
}

function stringArray(raw: unknown): string[] {
  if (!Array.isArray(raw)) return []
  return raw.map((item) => stringValue(item)).filter(Boolean).slice(0, 20)
}

function uniqueDisplayStrings(values: string[]) {
  const seen = new Set<string>()
  const out: string[] = []
  for (const raw of values) {
    const value = raw.trim()
    if (!value || seen.has(value)) continue
    seen.add(value)
    out.push(value)
  }
  return out
}

function deliveryOverallStatus(reportStatus: string | undefined, validationStatus: string | undefined, missingEvidence: string[]) {
  const report = (reportStatus || '').trim().toLowerCase()
  const validation = (validationStatus || '').trim().toLowerCase()
  if (missingEvidence.length > 0 || validation === 'failed' || report === 'failed' || report === 'aborted' || report === 'error') return 'blocked'
  if (report === 'done' && (!validation || validation === 'passed')) return 'ready'
  return 'review'
}

function deliveryNextAction(reportStatus: string | undefined, validationStatus: string | undefined, missingEvidence: string[], t: Translate) {
  const report = (reportStatus || '').trim().toLowerCase()
  const validation = (validationStatus || '').trim().toLowerCase()
  if (missingEvidence.length > 0) return t('events.deliveryNextEvidence')
  if (validation === 'failed') return t('events.deliveryNextValidationFailed')
  if (validation === 'not_run' || validation === 'skipped') return t('events.deliveryNextValidationMissing')
  if (report && report !== 'done') return t('events.deliveryNextRerun')
  return t('events.deliveryNextReview')
}

function deliveryStatusLabel(status: string | undefined, t: Translate) {
  switch (status) {
    case 'ready': return t('events.deliveryReady')
    case 'blocked': return t('events.deliveryBlocked')
    case 'review': return t('events.deliveryReview')
    default: return status || t('status.unknown')
  }
}

function deliveryStatusColor(status: string) {
  switch (status) {
    case 'ready': return 'var(--green)'
    case 'blocked': return 'var(--red)'
    default: return 'var(--orange)'
  }
}

function compactStrings(values: string[]) {
  return values.filter((value) => value.length > 0)
}

function labelValue(label: string, value: string | undefined) {
  return value ? `${label}: ${value}` : ''
}

function booleanLabel(value: boolean, t: Translate) {
  return value ? t('common.yes') : t('common.no')
}

function remainingText(count: number, key: TranslationKey, t: Translate) {
  const template = t(key)
  return template.includes('{count}') ? template.replace('{count}', String(count)) : `${count} ${template}`
}

function safeFilePart(value: string) {
  return value.replace(/[^a-zA-Z0-9._-]+/g, '-').replace(/^-+|-+$/g, '') || 'run'
}

function toast(message: string) {
  try { document.dispatchEvent(new CustomEvent('alaric-toast', { detail: message })) } catch { /* ignore */ }
}

function statusColor(status: string) {
  switch (status) {
    case 'done':
    case 'passed':
      return 'var(--green)'
    case 'failed':
    case 'aborted':
      return 'var(--red)'
    case 'retrying':
    case 'skipped':
      return 'var(--orange)'
    default:
      return 'var(--text2)'
  }
}

function asRecord(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value) ? value as Record<string, unknown> : {}
}

function stringValue(value: unknown) {
  return typeof value === 'string' ? value : value == null ? '' : String(value)
}
