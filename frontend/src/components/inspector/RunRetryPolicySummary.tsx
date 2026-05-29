import { RotateCcw } from 'lucide-react'
import {
  booleanText,
  retryDecisionLabel,
  statusColor,
  validationLabel,
} from './runDetailsHelpers'
import type { FinalReportData, RetryPolicyData, TaskRunData, Translate } from './runDetailsTypes'

export function RunRetryPolicySummary({ report, taskEvents, t }: { report?: FinalReportData; taskEvents: TaskRunData[]; t: Translate }) {
  const policy = report?.plan_review?.retry_policy || latestTaskRetryPolicy(taskEvents)
  const retryStarts = taskEvents.filter((item) => item.retry_policy).length
  const validation = report?.validation
  if (!policy && retryStarts === 0) return null

  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
          <RotateCcw size={12} />{t('events.retryPolicy')}
        </span>
        {policy?.decision && (
          <span className="shrink-0 rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(policyDecisionStatus(policy)) }}>
            {retryDecisionLabel(policy.decision, t)}
          </span>
        )}
      </div>

      <div className="flex flex-wrap gap-1">
        {policy?.cause && <Chip label={t('events.retryCause')} value={policy.cause} />}
        {policy?.source_item && <Chip label={t('events.retrySourceItem')} value={policy.source_item} />}
        {typeof policy?.auto_retry_allowed === 'boolean' && (
          <Chip label={t('events.autoRetryAllowed')} value={booleanText(policy.auto_retry_allowed, t)} />
        )}
        {retryStarts > 0 && <Chip label={t('events.retryRunSource')} value="retry_policy" />}
        {retryStarts > 0 && <Chip label={t('events.retryPolicyRuns')} value={String(retryStarts)} />}
        {validation?.status && <Chip label={t('events.validation')} value={validationLabel(validation.status, t)} tone={statusColor(validation.status)} />}
      </div>

      {policy?.reason && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {policy.reason}
        </div>
      )}
      {policy?.next_action && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {policy.next_action}
        </div>
      )}
      {validation?.message && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: statusColor(validation.status) }}>
          {t('events.finalValidation')}: {validation.message}
        </div>
      )}
    </div>
  )
}

function latestTaskRetryPolicy(taskEvents: TaskRunData[]): RetryPolicyData | undefined {
  for (let i = taskEvents.length - 1; i >= 0; i -= 1) {
    if (taskEvents[i].retry_policy) return taskEvents[i].retry_policy
  }
  return undefined
}

function policyDecisionStatus(policy: RetryPolicyData) {
  if (policy.decision === 'retry_validation' && policy.auto_retry_allowed) return 'running'
  if (policy.decision === 'manual_review' || policy.decision === 'replan') return 'review'
  return policy.decision || ''
}

function Chip({ label, value, tone }: { label: string; value: string; tone?: string }) {
  return (
    <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: tone || 'var(--text2)' }}>
      {label}: {value}
    </span>
  )
}
