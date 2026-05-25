import { useCallback, useEffect, useMemo, useState } from 'react'
import { Activity, AlertCircle, CheckCircle2, ChevronDown, ChevronRight, FileText, MessageSquare, RefreshCw, RotateCcw, Wrench, XCircle, Zap } from 'lucide-react'
import { api } from '../../services/api'
import Skeleton from '../common/Skeleton'

import { useSessionStore } from '../../store/sessionStore'

interface SessionEvent {
  id: string
  type: string
  thread_id?: string
  position: number
  data?: unknown
  created_at?: string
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
  validation?: {
    status?: string
    message?: string
    counts?: Record<string, number>
    results?: Array<{ id?: string; title?: string; status?: string; command?: string; summary?: string }>
  }
  changed_files?: Array<{ path?: string; kind?: string; summary?: string; truncated?: boolean }>
  remaining_risks?: string[]
  next_steps?: string[]
}

interface RunDetails {
  runId: string
  latestStatus: string
  taskEvents: TaskRunData[]
  report?: FinalReportData
}

export default function EventsTab() {
  const [events, setEvents] = useState<SessionEvent[]>([])
  const [loading, setLoading] = useState(false)
  const [expandedRun, setExpandedRun] = useState<string | null | undefined>(undefined)
  const sid = useSessionStore((s) => s.currentSessionId) || ''

  const loadEvents = useCallback(async (quiet = false) => {
    if (!sid) {
      setEvents([])
      return
    }
    if (!quiet) setLoading(true)
    try {
      const data = await api.get<{ events?: SessionEvent[] }>(`/session/events?session_id=${sid}&limit=80`)
      setEvents(data.events || [])
    } catch {
      if (!quiet) setEvents([])
    } finally {
      if (!quiet) setLoading(false)
    }
  }, [sid])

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
        <div className="font-medium" style={{ color: 'var(--text)' }}>事件时间线</div>
        <button
          type="button"
          onClick={() => void loadEvents()}
          disabled={loading || !sid}
          title="刷新事件"
          className="p-1 rounded transition-opacity disabled:opacity-40 hover:opacity-80"
          style={{ color: 'var(--text2)' }}
        >
          <RefreshCw size={13} className={loading ? 'animate-spin' : ''} />
        </button>
      </div>
      {loading && <Skeleton lines={2} />}
      {!loading && runs.length > 0 && (
        <div className="space-y-1.5">
          {runs.slice(0, 3).map((run) => (
            <RunDetailsCard
              key={run.runId}
              run={run}
              expanded={visibleExpandedRun === run.runId}
              onToggle={() => setExpandedRun(visibleExpandedRun === run.runId ? null : run.runId)}
            />
          ))}
        </div>
      )}
      {!loading && events.length === 0 && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>暂无事件</div>
      )}
      <div className="space-y-1">
        {events.slice(0, 30).map((evt) => (
          <div key={evt.id} className="flex items-center gap-2 px-2 py-1 rounded text-xs" style={{ background: 'var(--bg3)' }}>
            {eventIcon(evt.type)}
            <span className="flex-1 truncate" style={{ color: 'var(--text2)' }}>{eventSummary(evt)}</span>
            <span className="shrink-0" style={{ color: 'var(--text2)', fontFamily: 'var(--font-mono)', fontSize: '10px' }}>
              #{evt.position}
            </span>
          </div>
        ))}
      </div>
    </div>
  )
}

function RunDetailsCard({ run, expanded, onToggle }: { run: RunDetails; expanded: boolean; onToggle: () => void }) {
  const report = run.report
  const validation = report?.validation
  const latest = run.taskEvents[run.taskEvents.length - 1]
  const risks = report?.remaining_risks || []
  const nextSteps = report?.next_steps || []
  const changedFiles = report?.changed_files || []
  const results = validation?.results || []
  const validationCounts = validationCountsSummary(validation?.counts)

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
          {report?.summary || latest?.message || statusLabel(run.latestStatus)}
        </span>
        <span className="shrink-0 rounded px-1.5 py-0.5" style={{ color: statusColor(run.latestStatus), background: 'var(--bg)' }}>
          {statusLabel(run.latestStatus)}
        </span>
      </button>

      {expanded && (
        <div className="px-2 pb-2 space-y-2" style={{ color: 'var(--text2)' }}>
          <div className="flex items-center justify-between gap-2 font-mono" style={{ fontSize: '10px' }}>
            <span className="truncate">{run.runId}</span>
            {typeof report?.retry_count === 'number' && report.retry_count > 0 && (
              <span className="flex items-center gap-1"><RotateCcw size={10} />{report.retry_count}</span>
            )}
          </div>

          <div className="flex flex-wrap gap-1">
            {run.taskEvents.map((item, index) => (
              <span key={`${item.status}-${index}`} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: statusColor(item.status || '') }}>
                {statusLabel(item.status || '')}
              </span>
            ))}
          </div>

          {validation && (
            <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
              <div className="flex items-center justify-between">
                <span style={{ color: 'var(--text)' }}>验证</span>
                <span style={{ color: statusColor(validation.status || '') }}>{validationLabel(validation.status || '')}</span>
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
                    <span className="shrink-0" style={{ color: statusColor(item.status || '') }}>{validationLabel(item.status || '')}</span>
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
                <div style={{ color: 'var(--text2)' }}>还有 {results.length - 4} 项验证结果未展开</div>
              )}
            </div>
          )}

          {changedFiles.length > 0 && (
            <div className="space-y-1">
              <div style={{ color: 'var(--text)' }}>文件</div>
              {changedFiles.slice(0, 6).map((file) => (
                <div key={file.path} className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg)' }}>
                  <div className="flex items-start gap-2">
                    <span className="flex-1 min-w-0 font-mono break-words" style={{ color: 'var(--text)', fontSize: '10px' }}>
                      {file.path}
                    </span>
                    {(file.kind || file.truncated) && (
                      <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)', fontSize: '10px' }}>
                        {fileKindLabel(file.kind)}{file.truncated ? ' / 已截断' : ''}
                      </span>
                    )}
                  </div>
                  {file.summary && (
                    <div className="leading-relaxed break-words" style={{ color: 'var(--text2)' }}>
                      {file.summary}
                    </div>
                  )}
                </div>
              ))}
              {changedFiles.length > 6 && (
                <div style={{ color: 'var(--text2)' }}>还有 {changedFiles.length - 6} 个文件未展开</div>
              )}
            </div>
          )}

          {risks.length > 0 && (
            <div className="space-y-1">
              <div style={{ color: 'var(--text)' }}>风险</div>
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
              <div style={{ color: 'var(--text)' }}>下一步</div>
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
    if (evt.type !== 'task.run' && evt.type !== 'run.report') continue
    const data = asRecord(evt.data)
    const runId = stringValue(data.run_id || evt.thread_id)
    if (!runId) continue
    const run = runs.get(runId) || { runId, latestStatus: '', taskEvents: [] }
    if (evt.type === 'task.run') {
      const task = data as TaskRunData
      if (task.status) run.latestStatus = task.status
      run.taskEvents.push(task)
    } else {
      const report = data as FinalReportData
      run.report = report
      if (report.status) run.latestStatus = report.status
    }
    runs.set(runId, run)
  }
  return Array.from(runs.values()).reverse()
}

function eventSummary(evt: SessionEvent) {
  const data = asRecord(evt.data)
  if (evt.type === 'task.run') {
    return `${statusLabel(stringValue(data.status))}${data.message ? `：${stringValue(data.message)}` : ''}`
  }
  if (evt.type === 'run.report') return stringValue(data.summary) || '最终报告'
  if (data.summary) return stringValue(data.summary)
  if (data.message) return stringValue(data.message)
  if (data.status) return `${evt.type}：${stringValue(data.status)}`
  return evt.type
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

function statusLabel(status: string) {
  switch (status) {
    case 'planning': return '规划'
    case 'executing': return '执行'
    case 'validating': return '验证'
    case 'retrying': return '重试'
    case 'done': return '完成'
    case 'failed': return '失败'
    case 'aborted': return '中止'
    case 'passed': return '通过'
    case 'skipped': return '跳过'
    case 'not_run': return '未验证'
    default: return status || '未知'
  }
}

function validationLabel(status: string) {
  return statusLabel(status)
}

function validationCountsSummary(counts?: Record<string, number>) {
  if (!counts) return ''
  const parts = [
    ['passed', '通过'],
    ['failed', '失败'],
    ['running', '运行中'],
    ['pending', '等待'],
    ['skipped', '跳过'],
  ]
    .map(([key, label]) => {
      const value = counts[key]
      return typeof value === 'number' && value > 0 ? `${label} ${value}` : ''
    })
    .filter(Boolean)
  return parts.join(' / ')
}

function fileKindLabel(kind?: string) {
  switch (kind) {
    case 'create':
    case 'created':
    case 'added':
      return '新增'
    case 'delete':
    case 'deleted':
    case 'removed':
      return '删除'
    case 'rename':
    case 'renamed':
      return '重命名'
    case 'modify':
    case 'modified':
    case 'update':
    case 'updated':
      return '修改'
    default:
      return kind || '变更'
  }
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
