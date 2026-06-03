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
  const taskRetryStats = useMemo(() => taskRetryPolicyStats(taskEvents), [taskEvents])
  const policy = report?.plan_review?.retry_policy || taskRetryStats.latestPolicy
  const retryStarts = taskRetryStats.retryStarts
  const validation = report?.validation
  const decision = policy?.decision
  const autoRetryAllowed = policy?.auto_retry_allowed
  const cause = policy?.cause
  const sourceItem = policy?.source_item
  const reason = policy?.reason
  const nextAction = policy?.next_action
  const validationStatus = validation?.status
  const validationMessage = validation?.message
  const decisionMeta = useMemo(() => {
    if (!decision) return null
    return {
      color: statusColor(policyDecisionStatus(decision, autoRetryAllowed)),
      label: retryDecisionLabel(decision, t),
    }
  }, [autoRetryAllowed, decision, t])
  const chips = useMemo(() => buildRetryPolicyChips({
    autoRetryAllowed,
    cause,
    retryStarts,
    sourceItem,
    validationStatus,
    t,
  }), [autoRetryAllowed, cause, retryStarts, sourceItem, validationStatus, t])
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

      {reason && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {reason}
        </div>
      )}
      {nextAction && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {nextAction}
        </div>
      )}
      {validationMessage && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: statusColor(validationStatus) }}>
          {t('events.finalValidation')}: {validationMessage}
        </div>
      )}
    </div>
  )
})

function buildRetryPolicyChips({
  autoRetryAllowed,
  cause,
  retryStarts,
  sourceItem,
  validationStatus,
  t,
}: {
  autoRetryAllowed?: boolean
  cause?: string
  retryStarts: number
  sourceItem?: string
  validationStatus?: string
  t: Translate
}): RetryChip[] {
  const chips: RetryChip[] = []
  if (cause) {
    chips.push({ id: 'cause', label: t('events.retryCause'), value: cause })
  }
  if (sourceItem) {
    chips.push({ id: 'source_item', label: t('events.retrySourceItem'), value: sourceItem })
  }
  if (typeof autoRetryAllowed === 'boolean') {
    chips.push({ id: 'auto_retry_allowed', label: t('events.autoRetryAllowed'), value: booleanText(autoRetryAllowed, t) })
  }
  if (retryStarts > 0) {
    chips.push({ id: 'retry_run_source', label: t('events.retryRunSource'), value: 'retry_policy' })
    chips.push({ id: 'retry_policy_runs', label: t('events.retryPolicyRuns'), value: String(retryStarts) })
  }
  if (validationStatus) {
    chips.push({ id: 'validation', label: t('events.validation'), value: validationLabel(validationStatus, t), tone: statusColor(validationStatus) })
  }
  return chips
}

function taskRetryPolicyStats(taskEvents: TaskRunData[]): { latestPolicy?: RetryPolicyData; retryStarts: number } {
  let latestPolicy: RetryPolicyData | undefined
  let retryStarts = 0
  for (let i = taskEvents.length - 1; i >= 0; i -= 1) {
    if (!taskEvents[i].retry_policy) continue
    retryStarts += 1
    if (!latestPolicy) latestPolicy = taskEvents[i].retry_policy
  }
  return { latestPolicy, retryStarts }
}

function policyDecisionStatus(decision: string, autoRetryAllowed?: boolean) {
  if (decision === 'retry_validation' && autoRetryAllowed) return 'running'
  if (decision === 'manual_review' || decision === 'replan') return 'review'
  return decision || ''
}

const Chip = memo(function Chip({ chip }: { chip: RetryChip }) {
  return (
    <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: chip.tone || 'var(--text2)' }}>
      {chip.label}: {chip.value}
    </span>
  )
})
