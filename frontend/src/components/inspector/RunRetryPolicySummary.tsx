import { memo, useMemo } from 'react'
import { RotateCcw } from 'lucide-react'
import {
  booleanText,
  retryDecisionLabel,
  statusColor,
  validationLabel,
} from './runDetailsHelpers'
import type { FinalReportData, RetryPolicyData, TaskRunData, Translate } from './runDetailsTypes'

interface RetryChip {
  id: string
  label: string
  value: string
  tone?: string
}

export const RunRetryPolicySummary = memo(function RunRetryPolicySummary({ report, taskEvents, t }: { report?: FinalReportData; taskEvents: TaskRunData[]; t: Translate }) {
  const policy = useMemo(() => report?.plan_review?.retry_policy || latestTaskRetryPolicy(taskEvents), [report?.plan_review?.retry_policy, taskEvents])
  const retryStarts = useMemo(() => taskEvents.reduce((count, item) => count + (item.retry_policy ? 1 : 0), 0), [taskEvents])
  const validation = report?.validation
  const decisionMeta = useMemo(() => {
    if (!policy?.decision) return null
    return {
      color: statusColor(policyDecisionStatus(policy)),
      label: retryDecisionLabel(policy.decision, t),
    }
  }, [policy, t])
  const chips = useMemo(() => buildRetryPolicyChips(policy, retryStarts, validation, t), [policy, retryStarts, validation, t])
  if (!policy && retryStarts === 0) return null

  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
          <RotateCcw size={12} />{t('events.retryPolicy')}
        </span>
        {decisionMeta && (
          <span className="shrink-0 rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: decisionMeta.color }}>
            {decisionMeta.label}
          </span>
        )}
      </div>

      <div className="flex flex-wrap gap-1">
        {chips.map((chip) => <Chip key={chip.id} chip={chip} />)}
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
})

function buildRetryPolicyChips(
  policy: RetryPolicyData | undefined,
  retryStarts: number,
  validation: FinalReportData['validation'] | undefined,
  t: Translate,
): RetryChip[] {
  const chips: RetryChip[] = []
  if (policy?.cause) {
    chips.push({ id: 'cause', label: t('events.retryCause'), value: policy.cause })
  }
  if (policy?.source_item) {
    chips.push({ id: 'source_item', label: t('events.retrySourceItem'), value: policy.source_item })
  }
  if (typeof policy?.auto_retry_allowed === 'boolean') {
    chips.push({ id: 'auto_retry_allowed', label: t('events.autoRetryAllowed'), value: booleanText(policy.auto_retry_allowed, t) })
  }
  if (retryStarts > 0) {
    chips.push({ id: 'retry_run_source', label: t('events.retryRunSource'), value: 'retry_policy' })
    chips.push({ id: 'retry_policy_runs', label: t('events.retryPolicyRuns'), value: String(retryStarts) })
  }
  if (validation?.status) {
    chips.push({ id: 'validation', label: t('events.validation'), value: validationLabel(validation.status, t), tone: statusColor(validation.status) })
  }
  return chips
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

const Chip = memo(function Chip({ chip }: { chip: RetryChip }) {
  return (
    <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: chip.tone || 'var(--text2)' }}>
      {chip.label}: {chip.value}
    </span>
  )
})
