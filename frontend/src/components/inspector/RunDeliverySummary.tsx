import {
  deliveryStatusColor,
  deliveryStatusLabel,
} from './runDetailsHelpers'
import type { DeliverySummaryData, Translate } from './runDetailsTypes'

export function RunDeliverySummary({ summary, t }: { summary: DeliverySummaryData | null; t: Translate }) {
  if (!summary) return null

  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span style={{ color: 'var(--text)' }}>{t('events.deliverySummary')}</span>
        <span className="shrink-0 rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: deliveryStatusColor(summary.overall_status || '') }}>
          {deliveryStatusLabel(summary.overall_status, t)}
        </span>
      </div>
      <div className="flex flex-wrap gap-1">
        {summary.validation_status && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(summary.validation_status) }}>
            {t('events.validation')}: {validationLabel(summary.validation_status, t)}
          </span>
        )}
        {summary.evidence_status && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(summary.evidence_status) }}>
            {t('events.evidence')}: {summary.evidence_status}
          </span>
        )}
        {summary.runner_mode && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
            {t('events.runnerMode')}: {summary.runner_mode}
          </span>
        )}
        {summary.cloud_status && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(summary.cloud_status) }}>
            {t('events.cloud')}: {summary.cloud_status}
          </span>
        )}
        {summary.cloud_manifest_status && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(summary.cloud_manifest_status) }}>
            {t('events.cloudManifest')}: {summary.cloud_manifest_status}
          </span>
        )}
        {summary.cloud_review_status && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(summary.cloud_review_status) }}>
            {t('events.cloudReview')}: {summary.cloud_review_status}
          </span>
        )}
        {summary.cloud_adapter_readiness_status && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(summary.cloud_adapter_readiness_status) }}>
            {t('events.adapterReadiness')}: {summary.cloud_adapter_readiness_status}
          </span>
        )}
        {summary.cloud_approval_preview_status && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(summary.cloud_approval_preview_status) }}>
            {t('events.approvalPreview')}: {summary.cloud_approval_preview_status}
          </span>
        )}
        {summary.cloud_request_envelope_status && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(summary.cloud_request_envelope_status) }}>
            {t('events.requestEnvelope')}: {summary.cloud_request_envelope_status}
          </span>
        )}
        {summary.handshake_status && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(summary.handshake_status) }}>
            {t('events.handshake')}: {summary.handshake_status}
          </span>
        )}
        {typeof summary.diff_files === 'number' && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
            {t('events.diffFiles')}: {summary.diff_files}
          </span>
        )}
      </div>
      {(summary.missing_evidence || []).length > 0 && (
        <div className="leading-relaxed break-words" style={{ color: 'var(--orange)' }}>
          {t('events.missingEvidence')}: {(summary.missing_evidence || []).join(', ')}
        </div>
      )}
      {(summary.blocked_reason_groups || []).length > 0 && (
        <div className="space-y-1">
          <div style={{ color: 'var(--text)' }}>{t('events.blockedReasons')}</div>
          {(summary.blocked_reason_groups || []).map((group) => (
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
