import { memo, useCallback, useMemo, useState } from 'react'
import { Activity, AlertCircle, CheckCircle2, ChevronDown, ChevronRight, Download, RotateCcw, XCircle } from 'lucide-react'
import { api } from '../../services/api'
import { RunCloudManifestSummary } from './RunCloudManifestSummary'
import { RunDeliverySummary } from './RunDeliverySummary'
import { RunEditLoopSummary } from './RunEditLoopSummary'
import { RunEvidenceTabs } from './RunEvidenceTabs'
import { RunOutcomeOverview } from './RunOutcomeOverview'
import { RunResearchAssessment } from './RunResearchAssessment'
import { RunRetryPolicySummary } from './RunRetryPolicySummary'
import { RunValidationEvidence } from './RunValidationEvidence'
import { RunValidationSummary } from './RunValidationSummary'
import {
  buildDeliverySummary,
  buildEditLoopSummary,
  buildRunRecoveryPlan,
  retrySummaryText,
  runContextGroups,
} from './runDetailsHelpers'
import type { BlockedReasonGroup, RunDetails, RunDiffSummaryFile, RunRecoveryPlanData, RunTimelineItem, RunUnifiedDiffFile, Translate } from './runDetailsTypes'

interface TaskEventChip {
  id: string
  color: string
  label: string
}

const EMPTY_STRINGS: string[] = []
const EMPTY_DIFF_FILES: RunDiffSummaryFile[] = []
const EMPTY_TIMELINE: RunTimelineItem[] = []
const EMPTY_UNIFIED_DIFF: RunUnifiedDiffFile[] = []
const EMPTY_CONTEXT_GROUPS: BlockedReasonGroup[] = []
const EMPTY_TASK_EVENT_CHIPS: TaskEventChip[] = []

export const RunDetailsCard = memo(function RunDetailsCard({ run, sessionId, t, expanded, onToggle }: { run: RunDetails; sessionId: string; t: Translate; expanded: boolean; onToggle: () => void }) {
  const [exporting, setExporting] = useState(false)
  const report = run.report
  const validation = report?.validation
  const latest = run.taskEvents[run.taskEvents.length - 1]
  const risks = report?.remaining_risks || EMPTY_STRINGS
  const nextSteps = report?.next_steps || EMPTY_STRINGS
  const changedFiles = useMemo(() => (
    run.diffSummary && run.diffSummary.length > 0 ? run.diffSummary : (report?.changed_files || EMPTY_DIFF_FILES)
  ), [report?.changed_files, run.diffSummary])
  const timeline = run.timeline || EMPTY_TIMELINE
  const unifiedDiff = run.unifiedDiff || EMPTY_UNIFIED_DIFF
  const canExport = Boolean(sessionId && run.runId)
  const contextGroups = useMemo(() => expanded ? runContextGroups(report, t) : EMPTY_CONTEXT_GROUPS, [expanded, report, t])
  const deliverySummary = useMemo(() => expanded ? buildDeliverySummary(report, run.diffSummary, t) : null, [expanded, report, run.diffSummary, t])
  const editLoopSummary = useMemo(() => expanded ? buildEditLoopSummary(report, run.diffSummary, run.validationEvidence, t) : null, [expanded, report, run.diffSummary, run.validationEvidence, t])
  const recoveryPlan = useMemo(() => expanded ? buildRunRecoveryPlan(report, run.diffSummary, run.validationEvidence, t) : null, [expanded, report, run.diffSummary, run.validationEvidence, t])
  const headerStatus = useMemo(() => ({
    color: statusColor(run.latestStatus),
    label: statusLabel(run.latestStatus, t),
  }), [run.latestStatus, t])
  const taskEventChips = useMemo(() => {
    if (!expanded) return EMPTY_TASK_EVENT_CHIPS
    return run.taskEvents.map((item, index) => {
      const status = item.status || ''
      return {
        id: `${status}-${index}`,
        color: statusColor(status),
        label: statusLabel(status, t),
      }
    })
  }, [expanded, run.taskEvents, t])

  const exportAudit = useCallback(async () => {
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
    } catch (err) {
      console.warn('[RunDetailsCard] 审计导出失败', err)
      toast(t('events.auditExportFailed'))
    } finally {
      setExporting(false)
    }
  }, [canExport, exporting, run.runId, sessionId, t])

  return (
    <div className="rounded overflow-hidden" style={{ background: 'var(--bg3)', border: '1px solid var(--border)' }}>
      <button
        type="button"
        onClick={onToggle}
        aria-expanded={expanded}
        className="w-full flex items-center gap-2 px-2 py-2 text-left hover:opacity-90"
      >
        {expanded ? <ChevronDown size={13} /> : <ChevronRight size={13} />}
        {statusIcon(run.latestStatus)}
        <span className="flex-1 min-w-0 truncate" style={{ color: 'var(--text)' }}>
          {report?.summary || latest?.message || headerStatus.label}
        </span>
        <span className="shrink-0 rounded px-1.5 py-0.5" style={{ color: headerStatus.color, background: 'var(--bg)' }}>
          {headerStatus.label}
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
                aria-label={t('events.auditExport')}
                aria-busy={exporting}
                className="p-1 rounded transition-opacity disabled:opacity-40 hover:opacity-80"
                style={{ color: 'var(--text2)', background: 'var(--bg)' }}
              >
                <Download size={11} className={exporting ? 'animate-pulse' : ''} />
              </button>
            </div>
          </div>

          <div className="flex flex-wrap gap-1">
            {taskEventChips.map((chip) => <TaskEventStatusChip key={chip.id} chip={chip} />)}
          </div>

          <RunDeliverySummary summary={deliverySummary} t={t} />
          <RunResearchAssessment assessment={report?.research_assessment} t={t} />
          <RunEditLoopSummary summary={editLoopSummary} sessionId={sessionId} runId={run.runId} t={t} />
          <RunRecoveryPlan summary={recoveryPlan} t={t} />
          <RunOutcomeOverview
            changedFiles={changedFiles}
            risks={risks}
            nextSteps={nextSteps}
            validationEvidence={run.validationEvidence}
            validationStatus={validation?.status}
            validationResults={validation?.results}
            timeline={timeline}
            cloudRunner={report?.cloud_runner}
            t={t}
          />
          <RunRetryPolicySummary report={report} taskEvents={run.taskEvents} t={t} />

          <RetrySummaryBlock report={report} validationStatus={validation?.status} t={t} />

          <RunValidationSummary validation={validation} t={t} />
          <RunValidationEvidence evidence={run.validationEvidence} t={t} />
          <RunCloudManifestSummary cloudRunner={report?.cloud_runner} t={t} />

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

          <RunEvidenceTabs timeline={timeline} files={changedFiles} diff={unifiedDiff} t={t} />
        </div>
      )}
    </div>
  )
})

const RunRecoveryPlan = memo(function RunRecoveryPlan({ summary, t }: { summary: RunRecoveryPlanData | null; t: Translate }) {
  if (!summary) return null
  const tone = summary.status === 'blocked' ? 'var(--red)' : 'var(--orange)'
  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
          <AlertCircle size={12} />{t('events.recoveryPlan')}
        </span>
        <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: tone }}>
          {summary.source_label}
        </span>
      </div>
      <div className="grid grid-cols-2 gap-1.5">
        <RecoveryPlanRow label={t('events.recoveryFailedCount')} value={String(summary.failed_count)} tone={tone} />
        {summary.rerun_command && <RecoveryPlanRow label={t('events.recoveryRerun')} value={summary.rerun_command} mono />}
        {summary.rollback_command && <RecoveryPlanRow label={t('events.recoveryRollback')} value={summary.rollback_command} mono />}
      </div>
      {summary.next_action && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {summary.next_action}
        </div>
      )}
    </div>
  )
})

const RecoveryPlanRow = memo(function RecoveryPlanRow({ label, value, tone, mono }: { label: string; value: string; tone?: string; mono?: boolean }) {
  return (
    <div className="rounded px-1.5 py-1" style={{ background: 'var(--bg2)' }}>
      <div style={{ color: 'var(--text2)', fontSize: 10 }}>{label}</div>
      <div className={mono ? 'font-mono break-words' : 'break-words'} style={{ color: tone || 'var(--text)', fontSize: mono ? 10 : undefined }}>
        {value}
      </div>
    </div>
  )
})

const TaskEventStatusChip = memo(function TaskEventStatusChip({ chip }: { chip: TaskEventChip }) {
  return (
    <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: chip.color }}>
      {chip.label}
    </span>
  )
})

const RetrySummaryBlock = memo(function RetrySummaryBlock({ report, validationStatus, t }: { report?: RunDetails['report']; validationStatus?: string; t: Translate }) {
  const retryCount = report?.retry_count
  const retryStatus = report?.status || ''
  const retryStatusMeta = useMemo(() => ({
    color: statusColor(retryStatus),
    label: statusLabel(retryStatus, t),
  }), [retryStatus, t])
  const validationStatusMeta = useMemo(() => {
    if (!validationStatus) return null
    return {
      color: statusColor(validationStatus),
      label: validationLabel(validationStatus, t),
    }
  }, [validationStatus, t])
  const summaryText = useMemo(() => (
    typeof retryCount === 'number' ? retrySummaryText(retryCount, retryStatus, validationStatus, t) : ''
  ), [retryCount, retryStatus, validationStatus, t])

  if (typeof retryCount !== 'number' || retryCount <= 0) return null

  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
          <RotateCcw size={12} />{t('events.retrySummary')}
        </span>
        <span className="shrink-0 rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: retryStatusMeta.color }}>
          {retryStatusMeta.label}
        </span>
      </div>
      <div className="flex flex-wrap gap-1">
        <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {t('events.retryCount')}: {retryCount}
        </span>
        {validationStatusMeta && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: validationStatusMeta.color }}>
            {t('events.validation')}: {validationStatusMeta.label}
          </span>
        )}
      </div>
      <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
        {summaryText}
      </div>
    </div>
  )
})

function statusIcon(status: string) {
  switch (status) {
    case 'done':
    case 'passed':
      return <CheckCircle2 size={13} style={{ color: 'var(--green)' }} />
    case 'failed':
    case 'blocked':
      return <XCircle size={13} style={{ color: 'var(--red)' }} />
    case 'retrying':
    case 'incomplete':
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
    case 'incomplete': return t('status.incomplete')
    case 'continuing': return t('status.continuing')
    case 'blocked': return t('status.blocked')
    default: return status || t('status.unknown')
  }
}

function validationLabel(status: string, t: Translate) {
  return statusLabel(status, t)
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
    case 'blocked':
      return 'var(--red)'
    case 'retrying':
    case 'skipped':
    case 'incomplete':
      return 'var(--orange)'
    case 'continuing':
      return 'var(--accent)'
    default:
      return 'var(--text2)'
  }
}
