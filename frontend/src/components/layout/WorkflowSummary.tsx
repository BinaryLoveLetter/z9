import { memo, useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { Activity, FileText, GitBranch, ListChecks, RefreshCw } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation } from '../../i18n'
import { useSessionStore } from '../../store/sessionStore'
import Skeleton from '../common/Skeleton'
import { buildRunDetails, type SessionEvent } from '../inspector/runDetailsData'
import { buildEventRowModels, statusColor, validationLabel } from '../inspector/runDetailsHelpers'
import type { RunDetails } from '../inspector/runDetailsTypes'

export interface WorkflowChange {
  file: string
  kind?: string
  additions?: number
  deletions?: number
}

export interface WorkflowChangeSummary {
  total: number
  added: number
  modified: number
  deleted: number
  additions: number
  deletions: number
}

type WorkflowRunLike = Pick<RunDetails, 'report' | 'validationEvidence' | 'latestStatus'>

interface WorkflowSummaryProps {
  activeTab: string
  onOpenTab: (tab: string) => void
}

function WorkflowSummary({ activeTab, onOpenTab }: WorkflowSummaryProps) {
  const { t } = useTranslation()
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const [changes, setChanges] = useState<WorkflowChange[]>([])
  const [events, setEvents] = useState<SessionEvent[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const loadSummary = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const changesData = await api.get<{ files?: WorkflowChange[] }>('/git/diff?source=all')
      setChanges(changesData.files || [])
      if (!sid) {
        setEvents([])
        return
      }
      try {
        const eventsData = await api.get<{ events?: SessionEvent[] }>(`/session/events?session_id=${encodeURIComponent(sid)}&limit=80`)
        setEvents(eventsData.events || [])
      } catch (err) {
        console.warn('[WorkflowSummary] 最近任务事件加载失败', err)
        setEvents([])
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : t('workflow.loadFailed'))
    } finally {
      setLoading(false)
    }
  }, [sid, t])

  useEffect(() => {
    const timer = setTimeout(() => { void loadSummary() }, 0)
    return () => clearTimeout(timer)
  }, [loadSummary])

  useEffect(() => {
    const handler = () => { void loadSummary() }
    window.addEventListener('alaric-refresh-changes', handler)
    return () => window.removeEventListener('alaric-refresh-changes', handler)
  }, [loadSummary])

  const changeSummary = useMemo(() => summarizeWorkflowChanges(changes), [changes])
  const latestRun = useMemo(() => buildRunDetails(events)[0], [events])
  const validationStatus = useMemo(() => workflowValidationStatus(latestRun), [latestRun])
  const validationCommand = useMemo(() => workflowValidationCommand(latestRun), [latestRun])
  const latestEvent = useMemo(() => buildEventRowModels(events, t, 1)[0], [events, t])

  const gitValue = changeSummary.total === 0
    ? t('workflow.clean')
    : t('workflow.changedFiles', { count: changeSummary.total })
  const gitDetail = changeSummary.total === 0
    ? t('workflow.cleanDetail')
    : t('workflow.changeDetail', {
        added: changeSummary.added,
        modified: changeSummary.modified,
        deleted: changeSummary.deleted,
        additions: changeSummary.additions,
        deletions: changeSummary.deletions,
      })
  const validationValue = validationLabel(validationStatus, t)
  const validationDetail = validationCommand || t('workflow.validationDetail')
  const eventValue = latestEvent?.summary || t('workflow.noSessionEvents')
  const eventDetail = latestEvent ? t('workflow.eventPosition', { position: latestEvent.position }) : t('workflow.eventDetail')

  return (
    <section className="shrink-0 border-b p-2 text-xs" style={{ borderColor: 'var(--border)', background: 'var(--bg2)' }}>
      <div className="mb-2 flex items-center justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2 font-medium" style={{ color: 'var(--text)' }}>
          <Activity size={13} style={{ color: 'var(--accent)' }} />
          <span className="truncate">{t('workflow.title')}</span>
        </div>
        <button
          type="button"
          onClick={() => void loadSummary()}
          disabled={loading}
          title={t('workflow.refresh')}
          aria-label={t('workflow.refresh')}
          className="ui-icon-button ui-focus-ring !min-h-7 !min-w-7 disabled:opacity-40"
          style={{ color: 'var(--text2)' }}
        >
          <RefreshCw size={13} className={loading ? 'animate-spin' : ''} />
        </button>
      </div>

      {loading && <Skeleton lines={2} />}
      {error && (
        <div className="rounded px-2 py-1.5 leading-relaxed" style={{ background: 'var(--bg)', color: 'var(--red)' }}>
          {error}
        </div>
      )}

      {!loading && !error && (
        <div className="grid grid-cols-1 gap-1.5">
          <WorkflowSummaryAction
            active={activeTab === 'changes'}
            icon={<GitBranch size={12} />}
            label={t('workflow.git')}
            value={gitValue}
            detail={gitDetail}
            tone={changeSummary.total === 0 ? 'var(--green)' : 'var(--accent)'}
            onClick={() => onOpenTab('changes')}
          />
          <WorkflowSummaryAction
            active={activeTab === 'diagnostics'}
            icon={<ListChecks size={12} />}
            label={t('workflow.validation')}
            value={validationValue}
            detail={validationDetail}
            tone={statusColor(validationStatus)}
            monoDetail={Boolean(validationCommand)}
            onClick={() => onOpenTab('diagnostics')}
          />
          <WorkflowSummaryAction
            active={activeTab === 'events'}
            icon={<Activity size={12} />}
            label={t('workflow.timeline')}
            value={eventValue}
            detail={eventDetail}
            tone={latestEvent ? 'var(--accent)' : 'var(--text2)'}
            onClick={() => onOpenTab('events')}
          />
          <WorkflowSummaryAction
            active={activeTab === 'snapshot'}
            icon={<FileText size={12} />}
            label={t('workflow.snapshot')}
            value={t('workflow.snapshotValue')}
            detail={t('workflow.snapshotDetail')}
            tone="var(--orange)"
            onClick={() => onOpenTab('snapshot')}
          />
        </div>
      )}
    </section>
  )
}

const WorkflowSummaryAction = memo(function WorkflowSummaryAction({
  active,
  icon,
  label,
  value,
  detail,
  tone,
  monoDetail,
  onClick,
}: {
  active: boolean
  icon: ReactNode
  label: string
  value: string
  detail: string
  tone: string
  monoDetail?: boolean
  onClick: () => void
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className="ui-focus-ring flex min-h-[46px] w-full items-start gap-2 rounded-md border px-2 py-1.5 text-left transition-colors hover:bg-[var(--bg3)]"
      style={{
        background: active ? 'var(--bg3)' : 'var(--bg)',
        borderColor: active ? 'var(--accent)' : 'var(--border)',
        color: 'var(--text)',
      }}
    >
      <span className="mt-0.5 shrink-0" style={{ color: tone }}>{icon}</span>
      <span className="min-w-0 flex-1">
        <span className="flex min-w-0 items-center justify-between gap-2">
          <span className="shrink-0" style={{ color: 'var(--text2)', fontSize: 10 }}>{label}</span>
          <span className="min-w-0 truncate text-right font-medium" style={{ color: tone }}>{value}</span>
        </span>
        <span
          className={`mt-0.5 block truncate ${monoDetail ? 'font-mono' : ''}`}
          style={{ color: 'var(--text2)', fontSize: 10 }}
        >
          {detail}
        </span>
      </span>
    </button>
  )
})

export function summarizeWorkflowChanges(changes: WorkflowChange[]): WorkflowChangeSummary {
  return changes.reduce<WorkflowChangeSummary>((summary, change) => {
    summary.total += 1
    summary.additions += safeCount(change.additions)
    summary.deletions += safeCount(change.deletions)
    const kind = normalizeWorkflowChangeKind(change.kind)
    if (kind === 'added') summary.added += 1
    else if (kind === 'deleted') summary.deleted += 1
    else summary.modified += 1
    return summary
  }, { total: 0, added: 0, modified: 0, deleted: 0, additions: 0, deletions: 0 })
}

export function workflowValidationStatus(run: WorkflowRunLike | undefined | null) {
  const explicitStatus = normalizeWorkflowStatus(run?.report?.validation?.status || run?.validationEvidence?.status)
  if (explicitStatus) return explicitStatus
  if (hasStatus(run?.validationEvidence?.executed, 'failed') || hasStatus(run?.report?.validation?.results, 'failed')) return 'failed'
  if (hasStatus(run?.validationEvidence?.executed, 'running') || hasStatus(run?.report?.validation?.results, 'running')) return 'running'
  if (hasStatus(run?.validationEvidence?.executed, 'passed') || hasStatus(run?.report?.validation?.results, 'passed')) return 'passed'
  return 'not_run'
}

export function workflowValidationCommand(run: WorkflowRunLike | undefined | null) {
  const reportResults = run?.report?.validation?.results || []
  const executed = run?.validationEvidence?.executed || []
  const recommended = run?.validationEvidence?.recommended || []
  return firstCommand(executed, 'failed') ||
    firstCommand(reportResults, 'failed') ||
    firstCommand(executed) ||
    firstCommand(reportResults) ||
    firstCommand(recommended) ||
    ''
}

function firstCommand(items: Array<{ command?: string; status?: string }> | undefined, status?: string) {
  return (items || []).find((item) => {
    if (!item.command) return false
    return status ? normalizeWorkflowStatus(item.status) === status : true
  })?.command || ''
}

function hasStatus(items: Array<{ status?: string }> | undefined, status: string) {
  return (items || []).some((item) => normalizeWorkflowStatus(item.status) === status)
}

function normalizeWorkflowChangeKind(kind: string | undefined) {
  const normalized = (kind || '').trim().toLowerCase()
  if (normalized === 'added' || normalized === 'add' || normalized === 'create' || normalized === 'created') return 'added'
  if (normalized === 'deleted' || normalized === 'delete' || normalized === 'removed' || normalized === 'remove') return 'deleted'
  return 'modified'
}

function normalizeWorkflowStatus(status: string | undefined) {
  return (status || '').trim().toLowerCase()
}

function safeCount(value: number | undefined) {
  return typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : 0
}

export default memo(WorkflowSummary)
