import { memo, useMemo } from 'react'
import {
  deliveryStatusColor,
  deliveryStatusLabel,
} from './runDetailsHelpers'
import type { DeliverySummaryData, Translate } from './runDetailsTypes'

interface DeliveryChip {
  id: string
  color: string
  label: string
  value: number | string
}

export const RunDeliverySummary = memo(function RunDeliverySummary({ summary, t }: { summary: DeliverySummaryData | null; t: Translate }) {
  const overallStatus = useMemo(() => {
    const status = summary?.overall_status || ''
    return {
      color: deliveryStatusColor(status),
      label: deliveryStatusLabel(status, t),
    }
  }, [summary?.overall_status, t])

  const chips = useMemo(() => {
    if (!summary) return []
    return buildDeliveryChips(summary, t)
  }, [summary, t])
  const missingEvidence = summary?.missing_evidence || []
  const blockedReasonGroups = summary?.blocked_reason_groups || []

  if (!summary) return null

  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span style={{ color: 'var(--text)' }}>{t('events.deliverySummary')}</span>
        <span className="shrink-0 rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: overallStatus.color }}>
          {overallStatus.label}
        </span>
      </div>
      <div className="flex flex-wrap gap-1">
        {chips.map((chip) => <DeliveryChip key={chip.id} chip={chip} />)}
      </div>
      {missingEvidence.length > 0 && (
        <div className="leading-relaxed break-words" style={{ color: 'var(--orange)' }}>
          {t('events.missingEvidence')}: {missingEvidence.join(', ')}
        </div>
      )}
      {blockedReasonGroups.length > 0 && (
        <div className="space-y-1">
          <div style={{ color: 'var(--text)' }}>{t('events.blockedReasons')}</div>
          {blockedReasonGroups.map((group) => (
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
      {summary.recommended_next_action && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {summary.recommended_next_action}
        </div>
      )}
    </div>
  )
})

const DeliveryChip = memo(function DeliveryChip({ chip }: { chip: DeliveryChip }) {
  return (
    <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: chip.color }}>
      {chip.label}: {chip.value}
    </span>
  )
})

function buildDeliveryChips(summary: DeliverySummaryData, t: Translate): DeliveryChip[] {
  const chips: DeliveryChip[] = []
  if (summary.validation_status) {
    chips.push({ id: 'validation', color: statusColor(summary.validation_status), label: t('events.validation'), value: validationLabel(summary.validation_status, t) })
  }
  if (summary.evidence_status) {
    chips.push({ id: 'evidence', color: statusColor(summary.evidence_status), label: t('events.evidence'), value: summary.evidence_status })
  }
  if (summary.runner_mode) {
    chips.push({ id: 'runner', color: 'var(--text2)', label: t('events.runnerMode'), value: summary.runner_mode })
  }
  if (summary.cloud_status) {
    chips.push({ id: 'cloud', color: statusColor(summary.cloud_status), label: t('events.cloud'), value: summary.cloud_status })
  }
  if (summary.cloud_manifest_status) {
    chips.push({ id: 'cloud_manifest', color: statusColor(summary.cloud_manifest_status), label: t('events.cloudManifest'), value: summary.cloud_manifest_status })
  }
  if (summary.cloud_review_status) {
    chips.push({ id: 'cloud_review', color: statusColor(summary.cloud_review_status), label: t('events.cloudReview'), value: summary.cloud_review_status })
  }
  if (summary.cloud_adapter_readiness_status) {
    chips.push({ id: 'cloud_adapter_readiness', color: statusColor(summary.cloud_adapter_readiness_status), label: t('events.adapterReadiness'), value: summary.cloud_adapter_readiness_status })
  }
  if (summary.cloud_approval_preview_status) {
    chips.push({ id: 'cloud_approval_preview', color: statusColor(summary.cloud_approval_preview_status), label: t('events.approvalPreview'), value: summary.cloud_approval_preview_status })
  }
  if (summary.cloud_request_envelope_status) {
    chips.push({ id: 'cloud_request_envelope', color: statusColor(summary.cloud_request_envelope_status), label: t('events.requestEnvelope'), value: summary.cloud_request_envelope_status })
  }
  if (summary.handshake_status) {
    chips.push({ id: 'handshake', color: statusColor(summary.handshake_status), label: t('events.handshake'), value: summary.handshake_status })
  }
  if (typeof summary.diff_files === 'number') {
    chips.push({ id: 'diff_files', color: 'var(--text2)', label: t('events.diffFiles'), value: summary.diff_files })
  }
  return chips
}

function statusColor(status: string) {
  switch (status) {
    case 'passed':
    case 'done':
    case 'ready':
      return 'var(--green)'
    case 'failed':
    case 'error':
    case 'blocked':
      return 'var(--red)'
    case 'running':
      return 'var(--accent)'
    case 'skipped':
    case 'pending':
      return 'var(--orange)'
    default:
      return 'var(--text2)'
  }
}

function validationLabel(status: string, t: Translate) {
  switch (status) {
    case 'passed':
      return t('status.passed')
    case 'failed':
      return t('status.failed')
    case 'running':
      return t('status.running')
    case 'pending':
      return t('status.pending')
    case 'skipped':
      return t('status.skipped')
    case 'not_run':
      return t('status.notRun')
    default:
      return status || t('status.unknown')
  }
}
