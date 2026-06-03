import { memo, useMemo } from 'react'
import {
  deliveryStatusColor,
  deliveryStatusLabel,
  statusColor,
  validationLabel,
} from './runDetailsHelpers'
import type { BlockedReasonGroup, DeliverySummaryData, Translate } from './runDetailsTypes'

interface DeliveryChip {
  id: string
  color: string
  label: string
  value: number | string
}

const EMPTY_STRINGS: string[] = []
const EMPTY_BLOCKED_REASON_GROUPS: BlockedReasonGroup[] = []

export const RunDeliverySummary = memo(function RunDeliverySummary({ summary, t }: { summary: DeliverySummaryData | null; t: Translate }) {
  const hasSummary = Boolean(summary)
  const validationStatus = summary?.validation_status
  const evidenceStatus = summary?.evidence_status
  const runnerMode = summary?.runner_mode
  const cloudStatus = summary?.cloud_status
  const cloudManifestStatus = summary?.cloud_manifest_status
  const cloudReviewStatus = summary?.cloud_review_status
  const cloudAdapterReadinessStatus = summary?.cloud_adapter_readiness_status
  const cloudApprovalPreviewStatus = summary?.cloud_approval_preview_status
  const cloudRequestEnvelopeStatus = summary?.cloud_request_envelope_status
  const handshakeStatus = summary?.handshake_status
  const diffFiles = summary?.diff_files
  const overallStatus = useMemo(() => {
    const status = summary?.overall_status || ''
    return {
      color: deliveryStatusColor(status),
      label: deliveryStatusLabel(status, t),
    }
  }, [summary?.overall_status, t])

  const chips = useMemo(() => {
    if (!hasSummary) return []
    return buildDeliveryChips({
      validationStatus,
      evidenceStatus,
      runnerMode,
      cloudStatus,
      cloudManifestStatus,
      cloudReviewStatus,
      cloudAdapterReadinessStatus,
      cloudApprovalPreviewStatus,
      cloudRequestEnvelopeStatus,
      handshakeStatus,
      diffFiles,
      t,
    })
  }, [
    hasSummary,
    validationStatus,
    evidenceStatus,
    runnerMode,
    cloudStatus,
    cloudManifestStatus,
    cloudReviewStatus,
    cloudAdapterReadinessStatus,
    cloudApprovalPreviewStatus,
    cloudRequestEnvelopeStatus,
    handshakeStatus,
    diffFiles,
    t,
  ])
  const missingEvidence = summary?.missing_evidence || EMPTY_STRINGS
  const blockedReasonGroups = summary?.blocked_reason_groups || EMPTY_BLOCKED_REASON_GROUPS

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

function buildDeliveryChips({
  validationStatus,
  evidenceStatus,
  runnerMode,
  cloudStatus,
  cloudManifestStatus,
  cloudReviewStatus,
  cloudAdapterReadinessStatus,
  cloudApprovalPreviewStatus,
  cloudRequestEnvelopeStatus,
  handshakeStatus,
  diffFiles,
  t,
}: {
  validationStatus?: string
  evidenceStatus?: string
  runnerMode?: string
  cloudStatus?: string
  cloudManifestStatus?: string
  cloudReviewStatus?: string
  cloudAdapterReadinessStatus?: string
  cloudApprovalPreviewStatus?: string
  cloudRequestEnvelopeStatus?: string
  handshakeStatus?: string
  diffFiles?: number
  t: Translate
}): DeliveryChip[] {
  const chips: DeliveryChip[] = []
  if (validationStatus) {
    chips.push({ id: 'validation', color: statusColor(validationStatus), label: t('events.validation'), value: validationLabel(validationStatus, t) })
  }
  if (evidenceStatus) {
    chips.push({ id: 'evidence', color: statusColor(evidenceStatus), label: t('events.evidence'), value: evidenceStatus })
  }
  if (runnerMode) {
    chips.push({ id: 'runner', color: 'var(--text2)', label: t('events.runnerMode'), value: runnerMode })
  }
  if (cloudStatus) {
    chips.push({ id: 'cloud', color: statusColor(cloudStatus), label: t('events.cloud'), value: cloudStatus })
  }
  if (cloudManifestStatus) {
    chips.push({ id: 'cloud_manifest', color: statusColor(cloudManifestStatus), label: t('events.cloudManifest'), value: cloudManifestStatus })
  }
  if (cloudReviewStatus) {
    chips.push({ id: 'cloud_review', color: statusColor(cloudReviewStatus), label: t('events.cloudReview'), value: cloudReviewStatus })
  }
  if (cloudAdapterReadinessStatus) {
    chips.push({ id: 'cloud_adapter_readiness', color: statusColor(cloudAdapterReadinessStatus), label: t('events.adapterReadiness'), value: cloudAdapterReadinessStatus })
  }
  if (cloudApprovalPreviewStatus) {
    chips.push({ id: 'cloud_approval_preview', color: statusColor(cloudApprovalPreviewStatus), label: t('events.approvalPreview'), value: cloudApprovalPreviewStatus })
  }
  if (cloudRequestEnvelopeStatus) {
    chips.push({ id: 'cloud_request_envelope', color: statusColor(cloudRequestEnvelopeStatus), label: t('events.requestEnvelope'), value: cloudRequestEnvelopeStatus })
  }
  if (handshakeStatus) {
    chips.push({ id: 'handshake', color: statusColor(handshakeStatus), label: t('events.handshake'), value: handshakeStatus })
  }
  if (typeof diffFiles === 'number') {
    chips.push({ id: 'diff_files', color: 'var(--text2)', label: t('events.diffFiles'), value: diffFiles })
  }
  return chips
}
