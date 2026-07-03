import { memo, useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { Activity, ChevronRight, FileText, GitBranch, ListChecks, RefreshCw } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation, type TranslationKey } from '../../i18n'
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
export type WorkflowActionId = 'changes' | 'diagnostics' | 'events' | 'snapshot'
type WorkflowTranslate = (key: TranslationKey, params?: Record<string, string | number> | string) => string

interface WorkflowSummaryProps {
  activeTab: string
  onOpenTab: (tab: WorkflowActionId) => void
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
    } catch (err) {
      setError(err instanceof Error ? err.message : t('workflow.loadFailed'))
      setLoading(false)
      return
    }
    setLoading(false)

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
  const initialLoading = loading && changes.length === 0 && events.length === 0

  const gitValue = changeSummary.total === 0
    ? t('workflow.clean')
    : t('workflow.changedFiles', { count: changeSummary.total })
  const validationValue = validationLabel(validationStatus, t)
  const validationDetail = validationCommand || t('workflow.validationDetail')
  const eventValue = latestEvent?.summary || t('workflow.noSessionEvents')
  const eventDetail = latestEvent ? t('workflow.eventPosition', { position: latestEvent.position }) : t('workflow.eventDetail')
  const primaryAction = pickWorkflowPrimaryAction(changeSummary, validationStatus, Boolean(latestEvent))
  const primaryActionLabel = workflowPrimaryActionLabel(primaryAction, changeSummary.total, t)
  const compactStatusText = workflowCompactStatusText(changeSummary, validationValue, latestEvent ? eventDetail : t('workflow.noSessionEvents'), t)
  const compactDetailText = workflowCompactDetailText(changeSummary, validationCommand || validationDetail, t)
  const summaryItems = useMemo(() => [
    {
      id: 'changes' as const,
      icon: <GitBranch size={12} />,
      label: t('workflow.git'),
      value: gitValue,
      detail: changeSummary.total === 0 ? t('workflow.cleanDetail') : t('workflow.changeShort', {
        additions: changeSummary.additions,
        deletions: changeSummary.deletions,
      }),
      tone: changeSummary.total === 0 ? 'var(--green)' : 'var(--accent)',
      monoDetail: false,
    },
    {
      id: 'diagnostics' as const,
      icon: <ListChecks size={12} />,
      label: t('workflow.validation'),
      value: validationValue,
      detail: validationDetail,
      tone: statusColor(validationStatus),
      monoDetail: Boolean(validationCommand),
    },
    {
      id: 'events' as const,
      icon: <Activity size={12} />,
      label: t('workflow.timeline'),
      value: latestEvent ? eventDetail : t('workflow.noSessionEvents'),
      detail: latestEvent ? eventValue : t('workflow.eventDetail'),
      tone: latestEvent ? 'var(--accent)' : 'var(--text2)',
      monoDetail: false,
    },
    {
      id: 'snapshot' as const,
      icon: <FileText size={12} />,
      label: t('workflow.snapshot'),
      value: t('workflow.snapshotValue'),
      detail: t('workflow.snapshotDetail'),
      tone: 'var(--orange)',
      monoDetail: false,
    },
  ], [changeSummary, eventDetail, eventValue, gitValue, latestEvent, t, validationCommand, validationDetail, validationStatus, validationValue])

  return (
    <section className="shrink-0 border-b px-2 py-1 text-xs" style={{ borderColor: 'var(--border)', background: 'var(--bg2)' }}>
      <div className="mb-1 flex min-h-7 items-center justify-between gap-2">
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

      {initialLoading && <Skeleton lines={1} />}
      {error && (
        <div className="rounded px-2 py-1.5 leading-relaxed" style={{ background: 'var(--bg)', color: 'var(--red)' }}>
          {error}
        </div>
      )}

      {!initialLoading && !error && (
        <div className="rounded-md border px-2 py-1.5" style={{ background: 'var(--bg)', borderColor: 'color-mix(in srgb, var(--border) 70%, transparent)' }}>
          <button
            type="button"
            onClick={() => onOpenTab(primaryAction)}
            className="ui-focus-ring flex min-h-8 w-full items-center justify-between gap-2 rounded-md text-left transition-[background-color,transform] hover:bg-[var(--bg3)] active:scale-[0.99]"
            style={{ color: 'var(--text)' }}
          >
            <span className="min-w-0 flex-1">
              <span className="block truncate font-semibold">{compactStatusText}</span>
              <span className="block truncate text-[10px]" style={{ color: 'var(--text2)' }}>{compactDetailText}</span>
            </span>
            <span className="flex shrink-0 items-center gap-1 rounded px-1.5 py-1 text-[10px]" style={{ background: 'var(--bg2)', color: 'var(--accent)' }}>
              {primaryActionLabel}
              <ChevronRight size={12} />
            </span>
          </button>
          <div className="mt-1 flex gap-1 overflow-x-auto">
            {summaryItems.map((item) => (
              <WorkflowStatusChip
                key={item.id}
                active={activeTab === item.id}
                icon={item.icon}
                label={item.label}
                value={item.value}
                detail={item.detail}
                tone={item.tone}
                monoDetail={item.monoDetail}
                onClick={() => onOpenTab(item.id)}
              />
            ))}
          </div>
        </div>
      )}
    </section>
  )
}

const WorkflowStatusChip = memo(function WorkflowStatusChip({
  active,
  icon,
  label,
  value,
  detail,
  tone,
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
      title={`${label} · ${value} · ${detail}`}
      className="ui-focus-ring flex min-h-6 shrink-0 items-center gap-1 rounded border px-1.5 py-0.5 text-left transition-[background-color,border-color,transform] hover:bg-[var(--bg3)] active:scale-[0.98]"
      style={{
        background: active ? 'var(--bg3)' : 'transparent',
        borderColor: active ? 'var(--accent)' : 'transparent',
        color: 'var(--text)',
      }}
    >
      <span className="shrink-0" style={{ color: tone }}>{icon}</span>
      <span className="truncate" style={{ color: 'var(--text2)', fontSize: 10 }}>{label}</span>
      <span className="max-w-[86px] truncate font-semibold tabular-nums" style={{ color: tone }}>{value}</span>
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

export function pickWorkflowPrimaryAction(summary: WorkflowChangeSummary, validationStatus: string, hasLatestEvent: boolean): WorkflowActionId {
  if (summary.total > 0) return 'changes'
  const normalizedStatus = normalizeWorkflowStatus(validationStatus)
  if (normalizedStatus === 'failed' || normalizedStatus === 'not_run' || normalizedStatus === 'pending' || normalizedStatus === 'skipped') return 'diagnostics'
  if (hasLatestEvent) return 'events'
  return 'snapshot'
}

export function workflowCompactStatusText(summary: WorkflowChangeSummary, validationValue: string, eventValue: string, t: WorkflowTranslate) {
  const gitValue = summary.total === 0 ? t('workflow.clean') : t('workflow.changedFiles', { count: summary.total })
  return [gitValue, validationValue, eventValue].filter(Boolean).join(' · ')
}

export function workflowCompactDetailText(summary: WorkflowChangeSummary, validationDetail: string, t: WorkflowTranslate) {
  const gitDetail = summary.total === 0
    ? t('workflow.cleanDetail')
    : t('workflow.changeShort', { additions: summary.additions, deletions: summary.deletions })
  return validationDetail ? `${gitDetail} · ${validationDetail}` : gitDetail
}

function workflowPrimaryActionLabel(action: WorkflowActionId, changedFiles: number, t: WorkflowTranslate) {
  switch (action) {
    case 'changes':
      return t('workflow.actionReviewChanges', { count: changedFiles })
    case 'diagnostics':
      return t('workflow.actionReviewValidation')
    case 'events':
      return t('workflow.actionReviewEvents')
    case 'snapshot':
      return t('workflow.actionReviewSnapshot')
    default:
      return t('workflow.actionReviewSnapshot')
  }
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
