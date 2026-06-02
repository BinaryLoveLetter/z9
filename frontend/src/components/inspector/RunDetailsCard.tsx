import { useMemo, useState } from 'react'
import { Activity, CheckCircle2, ChevronDown, ChevronRight, Download, RotateCcw, XCircle } from 'lucide-react'
import { api } from '../../services/api'
import { RunCloudManifestSummary } from './RunCloudManifestSummary'
import { RunDeliverySummary } from './RunDeliverySummary'
import { RunEvidenceTabs } from './RunEvidenceTabs'
import { RunOutcomeOverview } from './RunOutcomeOverview'
import { RunRetryPolicySummary } from './RunRetryPolicySummary'
import { RunValidationEvidence } from './RunValidationEvidence'
import { RunValidationSummary } from './RunValidationSummary'
import {
  buildDeliverySummary,
  retrySummaryText,
  runContextGroups,
} from './runDetailsHelpers'
import type { RunDetails, Translate } from './runDetailsTypes'

export function RunDetailsCard({ run, sessionId, t, expanded, onToggle }: { run: RunDetails; sessionId: string; t: Translate; expanded: boolean; onToggle: () => void }) {
  const [exporting, setExporting] = useState(false)
  const report = run.report
  const validation = report?.validation
  const latest = run.taskEvents[run.taskEvents.length - 1]
  const risks = report?.remaining_risks || []
  const nextSteps = report?.next_steps || []
  const changedFiles = (run.diffSummary && run.diffSummary.length > 0) ? run.diffSummary : (report?.changed_files || [])
  const timeline = run.timeline || []
  const unifiedDiff = run.unifiedDiff || []
  const canExport = Boolean(sessionId && run.runId)
  const contextGroups = useMemo(() => runContextGroups(report, t), [report, t])
  const deliverySummary = useMemo(() => buildDeliverySummary(report, run.diffSummary, t), [report, run.diffSummary, t])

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

          <RunDeliverySummary summary={deliverySummary} t={t} />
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
