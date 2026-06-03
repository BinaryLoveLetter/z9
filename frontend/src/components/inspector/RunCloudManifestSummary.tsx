import { memo, useMemo } from 'react'
import { Cloud, FileCheck2, ShieldCheck } from 'lucide-react'
import {
  remainingText,
  statusColor,
  validationLabel,
} from './runDetailsHelpers'
import type { CloudRunnerApprovalPreviewItemData, CloudRunnerAuditData, CloudRunnerManifestFileData, Translate } from './runDetailsTypes'

const EMPTY_MANIFEST_FILES: CloudRunnerManifestFileData[] = []
const EMPTY_APPROVAL_ITEMS: CloudRunnerApprovalPreviewItemData[] = []
const EMPTY_STRINGS: string[] = []

export const RunCloudManifestSummary = memo(function RunCloudManifestSummary({ cloudRunner, t }: { cloudRunner?: CloudRunnerAuditData; t: Translate }) {
  const manifest = cloudRunner?.manifest
  const summary = manifest?.summary
  const status = cloudRunner?.package_manifest_status || summary?.status
  const decision = cloudRunner?.review_decision
  const readiness = cloudRunner?.adapter_readiness
  const approval = cloudRunner?.approval_preview
  const envelope = cloudRunner?.provider_request_envelope
  const handshakeHealth = cloudRunner?.handshake_health
  const noUpload = cloudRunner?.package_manifest_no_upload
  const envPresence = useMemo(() => Object.entries(cloudRunner?.required_env_present || {}).slice(0, 3), [cloudRunner?.required_env_present])
  const manifestStats = useMemo(() => ({
    allowedCount: typeof summary?.allowed_files === 'number' ? summary.allowed_files : manifest?.allowed_files?.length,
    deniedCount: typeof summary?.denied_files === 'number' ? summary.denied_files : manifest?.denied_files?.length,
    totalBytesText: typeof summary?.total_bytes === 'number' ? formatBytes(summary.total_bytes) : '',
  }), [manifest?.allowed_files?.length, manifest?.denied_files?.length, summary?.allowed_files, summary?.denied_files, summary?.total_bytes])
  const denied = manifest?.denied_files || EMPTY_MANIFEST_FILES
  const statusMeta = useMemo(() => {
    if (!status) return null
    return {
      color: statusColor(status),
      label: manifestStatusLabel(status, t),
    }
  }, [status, t])
  const approvalItems = approval?.items || EMPTY_APPROVAL_ITEMS
  const visibleApprovalItems = useMemo(() => approvalItems.slice(0, 3).map((item, index) => ({
    key: item.id || item.status || `approval-${index}`,
    label: item.id || t('events.approvalItems'),
    status: item.status || t('status.unknown'),
    color: statusColor(item.status),
  })), [approvalItems, t])
  const approvalItemLabels = useMemo(() => approvalItems.map((item) => [item.id, item.risk].filter(Boolean).join(': ')).filter(Boolean), [approvalItems])
  const envelopeTags = useMemo(() => [envelope?.provider, envelope?.endpoint_host, envelope?.workspace_template, envelope?.network_policy].filter(Boolean).slice(0, 4), [envelope?.endpoint_host, envelope?.network_policy, envelope?.provider, envelope?.workspace_template])

  if (!cloudRunner) return null
  const { allowedCount, deniedCount, totalBytesText } = manifestStats
  if (!status && !decision?.status && !readiness?.status && !approval?.status && !envelope?.status && !handshakeHealth?.status && typeof noUpload !== 'boolean' && typeof allowedCount !== 'number' && typeof deniedCount !== 'number') return null

  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
          <Cloud size={12} />{t('events.cloudManifest')}
        </span>
        {statusMeta && (
          <span className="shrink-0" style={{ color: statusMeta.color }}>
            {statusMeta.label}
          </span>
        )}
      </div>
      <div className="flex flex-wrap gap-1">
        {typeof noUpload === 'boolean' && (
          <span className="inline-flex items-center gap-1 rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: noUpload ? 'var(--green)' : 'var(--orange)' }}>
            <ShieldCheck size={10} />{noUpload ? t('events.manifestNoUpload') : t('events.manifestUploadPossible')}
          </span>
        )}
        {typeof allowedCount === 'number' && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
            {t('events.manifestAllowed')}: {allowedCount}
          </span>
        )}
        {typeof deniedCount === 'number' && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: deniedCount > 0 ? 'var(--orange)' : 'var(--text2)' }}>
            {t('events.manifestDenied')}: {deniedCount}
          </span>
        )}
        {totalBytesText && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
            {totalBytesText}
          </span>
        )}
        {summary?.truncated && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--orange)' }}>
            {t('events.truncated')}
          </span>
        )}
        {envPresence.map(([name, present]) => (
          <span key={name} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: present ? 'var(--green)' : 'var(--orange)' }}>
            {name}: {present ? t('events.envPresent') : t('events.envMissing')}
          </span>
        ))}
      </div>
      <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
        {t('events.manifestDryRunOnly')}
      </div>
      {handshakeHealth?.status && (
        <div className="rounded px-1.5 py-1 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)' }}>{t('events.handshakeHealth')}</span>
            <span className="shrink-0" style={{ color: statusColor(handshakeHealth.status) }}>{validationLabel(handshakeHealth.status, t)}</span>
          </div>
          <div className="flex flex-wrap gap-1">
            {handshakeHealth.category && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: 'var(--text2)' }}>
                {handshakeHealth.category}
              </span>
            )}
            {handshakeHealth.reason && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: statusColor(handshakeHealth.status) }}>
                {handshakeHealth.reason}
              </span>
            )}
          </div>
          {handshakeHealth.next_action && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)' }}>{handshakeHealth.next_action}</div>
          )}
        </div>
      )}
      {decision?.status && (
        <div className="rounded px-1.5 py-1 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)' }}>{t('events.reviewDecision')}</span>
            <span className="shrink-0" style={{ color: statusColor(decision.status) }}>{validationLabel(decision.status, t)}</span>
          </div>
          <div className="flex flex-wrap gap-1">
            {typeof decision.no_upload_confirmed === 'boolean' && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: decision.no_upload_confirmed ? 'var(--green)' : 'var(--orange)' }}>
                {t('events.noUploadConfirmed')}: {decision.no_upload_confirmed ? t('common.yes') : t('common.no')}
              </span>
            )}
            {decision.readiness_gate && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: statusColor(decision.readiness_gate) }}>
                {t('events.cloud')}: {decision.readiness_gate}
              </span>
            )}
          </div>
          {decision.next_action && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)' }}>{decision.next_action}</div>
          )}
          <DecisionList label={t('events.blockedReasons')} items={decision.reasons || EMPTY_STRINGS} color="var(--orange)" />
          <DecisionList label={t('events.requiredActions')} items={decision.required_actions || EMPTY_STRINGS} color="var(--text2)" />
        </div>
      )}
      {readiness?.status && (
        <div className="rounded px-1.5 py-1 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)' }}>{t('events.adapterReadiness')}</span>
            <span className="shrink-0" style={{ color: statusColor(readiness.status) }}>{validationLabel(readiness.status, t)}</span>
          </div>
          {typeof readiness.contract_version === 'number' && (
            <div style={{ color: 'var(--text2)' }}>{t('events.contractVersion')}: {readiness.contract_version}</div>
          )}
          {readiness.next_action && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)' }}>{readiness.next_action}</div>
          )}
          <DecisionList label={t('events.blockedReasons')} items={readiness.blocked_reasons || EMPTY_STRINGS} color="var(--orange)" />
          <DecisionList label={t('events.approvalRequired')} items={readiness.approval_required || EMPTY_STRINGS} color="var(--text2)" />
        </div>
      )}
      {approval?.status && (
        <div className="rounded px-1.5 py-1 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)' }}>{t('events.approvalPreview')}</span>
            <span className="shrink-0" style={{ color: statusColor(approval.status) }}>{validationLabel(approval.status, t)}</span>
          </div>
          <div className="flex flex-wrap gap-1">
            {typeof approval.preview_only === 'boolean' && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: approval.preview_only ? 'var(--green)' : 'var(--orange)' }}>
                {t('events.previewOnly')}: {approval.preview_only ? t('common.yes') : t('common.no')}
              </span>
            )}
            {visibleApprovalItems.map((item) => (
              <span key={item.key} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: item.color }}>
                {item.label}: {item.status}
              </span>
            ))}
          </div>
          {approval.next_action && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)' }}>{approval.next_action}</div>
          )}
          <DecisionList label={t('events.blockedReasons')} items={approval.blocked_reasons || EMPTY_STRINGS} color="var(--orange)" />
          <DecisionList label={t('events.approvalItems')} items={approvalItemLabels} color="var(--text2)" />
        </div>
      )}
      {envelope?.status && (
        <div className="rounded px-1.5 py-1 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)' }}>{t('events.requestEnvelope')}</span>
            <span className="shrink-0" style={{ color: statusColor(envelope.status) }}>{validationLabel(envelope.status, t)}</span>
          </div>
          <div className="flex flex-wrap gap-1">
            {typeof envelope.no_upload === 'boolean' && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: envelope.no_upload ? 'var(--green)' : 'var(--orange)' }}>
                {t('events.manifestNoUpload')}: {envelope.no_upload ? t('common.yes') : t('common.no')}
              </span>
            )}
            {typeof envelope.remote_write === 'boolean' && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: envelope.remote_write ? 'var(--orange)' : 'var(--green)' }}>
                remote_write: {envelope.remote_write ? t('common.yes') : t('common.no')}
              </span>
            )}
            {envelopeTags.map((item) => (
              <span key={item} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: 'var(--text2)' }}>
                {item}
              </span>
            ))}
          </div>
          {envelope.next_action && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)' }}>{envelope.next_action}</div>
          )}
          <DecisionList label={t('events.blockedReasons')} items={envelope.blocked_reasons || EMPTY_STRINGS} color="var(--orange)" />
        </div>
      )}
      {summary?.next_action && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {summary.next_action}
        </div>
      )}
      <DeniedFiles files={denied} t={t} />
    </div>
  )
})

const DeniedFiles = memo(function DeniedFiles({ files, t }: { files: CloudRunnerManifestFileData[]; t: Translate }) {
  const visibleFiles = useMemo(() => files.slice(0, 3), [files])
  if (files.length === 0) return null
  return (
    <div className="space-y-1">
      <div className="flex items-center gap-1" style={{ color: 'var(--text)', fontSize: 10 }}>
        <FileCheck2 size={10} />{t('events.manifestDenied')}
      </div>
      {visibleFiles.map((file, index) => (
        <div key={`${file.path || 'denied'}-${index}`} className="rounded px-1.5 py-1" style={{ background: 'var(--bg2)' }}>
          <div className="truncate" style={{ color: 'var(--text)' }}>{file.path || file.kind || t('events.files')}</div>
          {file.reason && (
            <div className="mt-0.5 leading-relaxed" style={{ color: 'var(--orange)' }}>
              {file.reason}
            </div>
          )}
        </div>
      ))}
      {files.length > 3 && (
        <div style={{ color: 'var(--text2)' }}>{remainingText(files.length - 3, 'events.moreFiles', t)}</div>
      )}
    </div>
  )
})

const DecisionList = memo(function DecisionList({ label, items, color }: { label: string; items: string[]; color: string }) {
  const visibleItems = useMemo(() => items.slice(0, 3), [items])
  if (items.length === 0) return null
  return (
    <div className="flex flex-wrap gap-1">
      <span style={{ color: 'var(--text2)' }}>{label}:</span>
      {visibleItems.map((item) => (
        <span key={item} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color }}>
          {item}
        </span>
      ))}
    </div>
  )
})

function manifestStatusLabel(status: string, t: Translate) {
  switch (status) {
    case 'dry_run_only':
      return t('events.manifestDryRun')
    default:
      return validationLabel(status, t)
  }
}

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  const kib = bytes / 1024
  if (kib < 1024) return `${kib.toFixed(1)} KiB`
  return `${(kib / 1024).toFixed(1)} MiB`
}
