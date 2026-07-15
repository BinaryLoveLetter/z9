import { AlertTriangle, CheckCircle, Clock, Play, Rocket, Server, ShieldCheck, XCircle } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { useTranslation, type Locale, type TranslationKey } from '../../../i18n'
import type { ReleaseHealthMatrixItem, ReleasePreflightCheckStatus, ReleasePreflightRerunItem, ReleasePreflightSummary, ReleaseRun, ReleaseStatus } from '../../../types/release'

interface ReleaseChecklistPanelProps {
  runs: ReleaseRun[]
  preflight: ReleasePreflightSummary | null
  runningId: string
  onRunAll: () => void
  onRunOne: (id: string) => void
}

type Translate = (key: TranslationKey, fallback?: string) => string

export default function ReleaseChecklistPanel({ runs, preflight, runningId, onRunAll, onRunOne }: ReleaseChecklistPanelProps) {
  const { t, locale } = useTranslation()
  const counts = runs.reduce<Record<ReleaseStatus, number>>((acc, run) => {
    acc[run.status] += 1
    return acc
  }, { pending: 0, running: 0, passed: 0, failed: 0, skipped: 0 })
  const failedRuns = runs.filter((run) => run.status === 'failed')
  const nextStep = releaseNextStep(counts, runningId, runs.length, t)

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--text)' }}>
          <Rocket size={12} />
          {t('release.title')}
        </div>
        <button
          type="button"
          onClick={onRunAll}
          disabled={runningId !== '' || runs.length === 0}
          className="flex items-center gap-1 text-xs px-2 py-0.5 rounded transition-opacity disabled:opacity-60"
          style={{ background: runningId ? 'var(--bg3)' : 'var(--accent)', color: runningId ? 'var(--text2)' : '#fff' }}
        >
          <Play size={10} />{runningId === 'all' ? t('release.running') : t('release.runAll')}
        </button>
      </div>

      <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)' }}>
        <div className="grid grid-cols-4 gap-1.5">
          <CountBadge label={t('release.pending')} value={counts.pending} />
          <CountBadge label={t('release.passed')} value={counts.passed} color="var(--green)" />
          <CountBadge label={t('release.failed')} value={counts.failed} color="var(--red)" />
          <CountBadge label={t('release.skipped')} value={counts.skipped} />
        </div>
        <div style={{ color: counts.failed > 0 ? 'var(--orange)' : 'var(--text2)', fontSize: 11 }}>
          {nextStep}
        </div>
      </div>

      <PreflightSummaryPanel preflight={preflight} running={runningId !== ''} t={t} />

      {failedRuns.length > 0 && (
        <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg3)' }}>
          <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--red)' }}>
            <XCircle size={12} />
            {t('release.failedFirst')}
          </div>
          {failedRuns.slice(0, 3).map((run) => (
            <div key={run.definition.id} className="rounded p-1.5" style={{ background: 'var(--bg)' }}>
              <div className="truncate font-medium" style={{ color: 'var(--text)' }}>{run.definition.title}</div>
              <div className="mt-0.5" style={{ color: 'var(--text2)', fontSize: 10 }}>
                {shortSummary(run.summary) || run.definition.command || run.definition.description}
              </div>
            </div>
          ))}
        </div>
      )}

      {runs.length === 0 ? (
        <div className="rounded p-2" style={{ color: 'var(--text2)', background: 'var(--bg3)' }}>
          {t('release.empty')}
        </div>
      ) : (
        <div className="space-y-1">
          {runs.map((run) => (
            <ReleaseCheckRow
              key={run.definition.id}
              run={run}
              running={runningId === run.definition.id}
              disabled={runningId !== ''}
              t={t}
              locale={locale}
              onRun={() => onRunOne(run.definition.id)}
            />
          ))}
        </div>
      )}
    </div>
  )
}

function PreflightSummaryPanel({ preflight, running, t }: { preflight: ReleasePreflightSummary | null; running: boolean; t: Translate }) {
  if (!preflight) {
    const { color, Icon } = preflightStatusMeta(running ? 'running' : 'missing', t)
    return (
      <div className="rounded p-2" style={{ background: 'var(--bg3)' }}>
        <div className="flex items-start gap-2">
          <Icon size={13} style={{ color, marginTop: 1 }} />
          <div className="min-w-0">
            <div className="font-medium" style={{ color: 'var(--text)' }}>{t('release.preflight.title')}</div>
            <div className="mt-0.5" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {running ? t('release.preflight.waiting') : t('release.preflight.unavailable')}
            </div>
          </div>
        </div>
      </div>
    )
  }

  const displayStatus = running ? 'running' : preflight.overall_status
  const { color, label, Icon } = preflightStatusMeta(displayStatus, t)
  const failed = preflight.failed || []
  const cloudStatus = safeText(preflight.cloud_runner?.status)
  const cloudGate = safeText(preflight.cloud_runner?.readiness_gate)
  const cloudDisplayStatus = cloudGate || cloudStatus
  const localStatus = preflight.local_runner?.status
  const secretStatus = preflight.secret_scan?.status
  const advisory = preflightAdvisory(preflight, running, t)
  return (
    <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)' }}>
      <div className="flex items-start gap-2">
        <Icon size={13} style={{ color, marginTop: 1 }} />
        <div className="min-w-0 flex-1">
          <div className="flex items-center justify-between gap-2">
            <span className="font-medium" style={{ color: 'var(--text)' }}>{t('release.preflight.title')}</span>
            <span className="shrink-0" style={{ color, fontSize: 10 }}>{label}</span>
          </div>
          <div className="mt-0.5" style={{ color: 'var(--text2)', fontSize: 10 }}>
            {running ? t('release.preflight.waiting') : preflight.recommended_next_action || t('release.preflight.noAction')}
          </div>
        </div>
      </div>

      <div className="grid grid-cols-2 gap-1.5">
        <MiniStatus label={t('release.preflight.required')} value={statusLabel(preflight.required_status, t)} color={statusColor(preflight.required_status)} />
        <MiniStatus label={t('release.preflight.checklist')} value={statusLabel(preflight.checklist_status, t)} color={statusColor(preflight.checklist_status)} />
        <MiniStatus label={t('release.preflight.localRunner')} value={checkStatusLabel(preflight.local_runner, t)} color={statusColor(localStatus)} />
        <MiniStatus label={t('release.preflight.cloudRunner')} value={cloudStatusLabel(cloudDisplayStatus, t)} color={statusColor(cloudDisplayStatus)} />
        <MiniStatus label={t('release.preflight.secretScan')} value={checkStatusLabel(preflight.secret_scan, t)} color={statusColor(secretStatus)} />
        <MiniStatus label={t('release.preflight.failed')} value={String(failed.length)} color={failed.length > 0 ? 'var(--red)' : 'var(--green)'} />
      </div>

      {advisory && (
        <div className="rounded p-1.5" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: 10 }}>
          {advisory}
        </div>
      )}

      <CloudManifestReview cloudRunner={preflight.cloud_runner} t={t} />

      <ReleaseHealthMatrix matrix={preflight.release_health_matrix} t={t} />

      <PreflightRerunPlan plan={preflight.rerun_plan} t={t} />

      {failed.length > 0 && (
        <div className="space-y-1">
          {failed.slice(0, 3).map((item) => (
            <div key={item.id} className="rounded p-1.5" style={{ background: 'var(--bg)' }}>
              <div className="truncate font-medium" style={{ color: 'var(--text)', fontSize: 11 }}>{item.title || item.id}</div>
              <div className="truncate" style={{ color: 'var(--text2)', fontSize: 10 }}>
                {item.summary || statusLabel(item.status, t)}
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

function CloudManifestReview({ cloudRunner, t }: { cloudRunner?: Record<string, unknown>; t: Translate }) {
  if (!cloudRunner) return null
  const manifest = asRecord(cloudRunner.manifest)
  const summary = asRecord(manifest.summary)
  const status = safeText(cloudRunner.package_manifest_status) || safeText(summary.status)
  const decision = asRecord(cloudRunner.review_decision)
  const readiness = asRecord(cloudRunner.adapter_readiness)
  const approval = asRecord(cloudRunner.approval_preview)
  const envelope = asRecord(cloudRunner.provider_request_envelope)
  const envPresence = boolRecord(cloudRunner.required_env_present)
  const handshakeHealth = asRecord(cloudRunner.handshake_health)
  const handshakeHealthStatus = safeText(handshakeHealth.status)
  const handshakeHealthCategory = safeText(handshakeHealth.category)
  const handshakeHealthReason = safeText(handshakeHealth.reason)
  const handshakeHealthNextAction = safeText(handshakeHealth.next_action)
  const handshakeStatus = safeText(cloudRunner.handshake_status)
  const handshakeReason = safeText(cloudRunner.handshake_reason)
  const handshakeMessage = safeText(cloudRunner.handshake_message)
  const handshakeNextAction = safeText(cloudRunner.handshake_next_action)
  const handshakeCapabilities = stringList(cloudRunner.handshake_capabilities)
  const decisionStatus = safeText(decision.status)
  const readinessStatus = safeText(readiness.status)
  const approvalStatus = safeText(approval.status)
  const envelopeStatus = safeText(envelope.status)
  const noUpload = typeof cloudRunner.package_manifest_no_upload === 'boolean' ? cloudRunner.package_manifest_no_upload : undefined
  const decisionNoUpload = typeof decision.no_upload_confirmed === 'boolean' ? decision.no_upload_confirmed : undefined
  const allowed = numberValue(summary.allowed_files, Array.isArray(manifest.allowed_files) ? manifest.allowed_files.length : undefined)
  const denied = numberValue(summary.denied_files, Array.isArray(manifest.denied_files) ? manifest.denied_files.length : undefined)
  const nextAction = safeText(summary.next_action)
  const decisionNextAction = safeText(decision.next_action)
  const readinessNextAction = safeText(readiness.next_action)
  const decisionReasons = stringList(decision.reasons)
  const decisionActions = stringList(decision.required_actions)
  const readinessReasons = stringList(readiness.blocked_reasons)
  const readinessApprovals = stringList(readiness.approval_required)
  const approvalReasons = stringList(approval.blocked_reasons)
  const approvalItems = recordList(approval.items)
  const approvalNextAction = safeText(approval.next_action)
  const approvalPreviewOnly = typeof approval.preview_only === 'boolean' ? approval.preview_only : undefined
  const envelopeNoUpload = typeof envelope.no_upload === 'boolean' ? envelope.no_upload : undefined
  const envelopeRemoteWrite = typeof envelope.remote_write === 'boolean' ? envelope.remote_write : undefined
  const envelopeReasons = stringList(envelope.blocked_reasons)
  const envelopeNextAction = safeText(envelope.next_action)
  const envelopeMeta = [safeText(envelope.provider), safeText(envelope.endpoint_host), safeText(envelope.workspace_template), safeText(envelope.network_policy)].filter(Boolean)
  if (!status && !handshakeStatus && !handshakeHealthStatus && !decisionStatus && !readinessStatus && !approvalStatus && !envelopeStatus && typeof noUpload !== 'boolean' && typeof allowed !== 'number' && typeof denied !== 'number') return null
  const { color, label } = manifestStatusMeta(status, t)
  return (
    <div className="rounded p-1.5 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="font-medium" style={{ color: 'var(--text)', fontSize: 11 }}>{t('release.preflight.cloudManifest')}</span>
        <span className="shrink-0" style={{ color, fontSize: 10 }}>{label}</span>
      </div>
      <div className="flex flex-wrap gap-1">
        {typeof noUpload === 'boolean' && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: noUpload ? 'var(--green)' : 'var(--orange)', fontSize: 10 }}>
            {noUpload ? t('release.preflight.cloudManifestNoUpload') : t('release.preflight.cloudManifestUploadPossible')}
          </span>
        )}
        {typeof allowed === 'number' && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)', fontSize: 10 }}>
            {t('release.preflight.cloudManifestAllowed')}: {allowed}
          </span>
        )}
        {typeof denied === 'number' && (
          <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: denied > 0 ? 'var(--orange)' : 'var(--text2)', fontSize: 10 }}>
            {t('release.preflight.cloudManifestDenied')}: {denied}
          </span>
        )}
        {Object.entries(envPresence).slice(0, 2).map(([name, present]) => (
          <span key={name} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: present ? 'var(--green)' : 'var(--orange)', fontSize: 10 }}>
            {name}: {present ? t('release.preflight.envPresent') : t('release.preflight.envMissing')}
          </span>
        ))}
      </div>
      <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
        {t('release.preflight.cloudManifestDryRun')}
      </div>
      {handshakeHealthStatus && (
        <div className="rounded p-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)', fontSize: 10 }}>{t('release.preflight.handshakeHealth')}</span>
            <span className="shrink-0" style={{ color: statusColor(handshakeHealthStatus), fontSize: 10 }}>{statusLabel(handshakeHealthStatus, t)}</span>
          </div>
          <div className="flex flex-wrap gap-1">
            {handshakeHealthCategory && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: 10 }}>
                {handshakeHealthCategory}
              </span>
            )}
            {handshakeHealthReason && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: statusColor(handshakeHealthStatus), fontSize: 10 }}>
                {handshakeHealthReason}
              </span>
            )}
          </div>
          {handshakeHealthNextAction && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {handshakeHealthNextAction}
            </div>
          )}
        </div>
      )}
      {handshakeStatus && (
        <div className="rounded p-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)', fontSize: 10 }}>{t('release.preflight.handshake')}</span>
            <span className="shrink-0" style={{ color: statusColor(handshakeStatus), fontSize: 10 }}>{statusLabel(handshakeStatus, t)}</span>
          </div>
          <div className="flex flex-wrap gap-1">
            {handshakeReason && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: statusColor(handshakeStatus), fontSize: 10 }}>
                {handshakeReason}
              </span>
            )}
            {handshakeCapabilities.slice(0, 2).map((capability) => (
              <span key={capability} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: 10 }}>
                {capability}
              </span>
            ))}
          </div>
          <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
            {t('release.preflight.handshakeDryRun')}
          </div>
          {(handshakeMessage || handshakeNextAction) && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {handshakeNextAction || handshakeMessage}
            </div>
          )}
        </div>
      )}
      {nextAction && (
        <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
          {nextAction}
        </div>
      )}
      {decisionStatus && (
        <div className="rounded p-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)', fontSize: 10 }}>{t('release.preflight.reviewDecision')}</span>
            <span className="shrink-0" style={{ color: statusColor(decisionStatus), fontSize: 10 }}>{statusLabel(decisionStatus, t)}</span>
          </div>
          <div className="flex flex-wrap gap-1">
            {typeof decisionNoUpload === 'boolean' && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: decisionNoUpload ? 'var(--green)' : 'var(--orange)', fontSize: 10 }}>
                {t('release.preflight.noUploadConfirmed')}: {decisionNoUpload ? t('common.yes') : t('common.no')}
              </span>
            )}
            {decisionReasons.slice(0, 2).map((reason) => (
              <span key={reason} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: 'var(--orange)', fontSize: 10 }}>
                {reason}
              </span>
            ))}
          </div>
          {decisionNextAction && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {decisionNextAction}
            </div>
          )}
          {decisionActions.length > 0 && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {t('release.preflight.requiredActions')}: {decisionActions.slice(0, 2).join(' / ')}
            </div>
          )}
        </div>
      )}
      {readinessStatus && (
        <div className="rounded p-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)', fontSize: 10 }}>{t('release.preflight.adapterReadiness')}</span>
            <span className="shrink-0" style={{ color: statusColor(readinessStatus), fontSize: 10 }}>{statusLabel(readinessStatus, t)}</span>
          </div>
          <div className="flex flex-wrap gap-1">
            {readinessReasons.slice(0, 2).map((reason) => (
              <span key={reason} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: 'var(--orange)', fontSize: 10 }}>
                {reason}
              </span>
            ))}
          </div>
          {readinessNextAction && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {readinessNextAction}
            </div>
          )}
          {readinessApprovals.length > 0 && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {t('release.preflight.approvalRequired')}: {readinessApprovals.slice(0, 2).join(' / ')}
            </div>
          )}
        </div>
      )}
      {approvalStatus && (
        <div className="rounded p-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)', fontSize: 10 }}>{t('release.preflight.approvalPreview')}</span>
            <span className="shrink-0" style={{ color: statusColor(approvalStatus), fontSize: 10 }}>{statusLabel(approvalStatus, t)}</span>
          </div>
          <div className="flex flex-wrap gap-1">
            {typeof approvalPreviewOnly === 'boolean' && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: approvalPreviewOnly ? 'var(--green)' : 'var(--orange)', fontSize: 10 }}>
                {t('release.preflight.previewOnly')}: {approvalPreviewOnly ? t('common.yes') : t('common.no')}
              </span>
            )}
            {approvalReasons.slice(0, 2).map((reason) => (
              <span key={reason} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: 'var(--orange)', fontSize: 10 }}>
                {reason}
              </span>
            ))}
          </div>
          {approvalNextAction && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {approvalNextAction}
            </div>
          )}
          {approvalItems.length > 0 && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {t('release.preflight.approvalItems')}: {approvalItems.slice(0, 2).map((item) => safeText(item.id) || safeText(item.status)).filter(Boolean).join(' / ')}
            </div>
          )}
        </div>
      )}
      {envelopeStatus && (
        <div className="rounded p-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text)', fontSize: 10 }}>{t('release.preflight.requestEnvelope')}</span>
            <span className="shrink-0" style={{ color: statusColor(envelopeStatus), fontSize: 10 }}>{statusLabel(envelopeStatus, t)}</span>
          </div>
          <div className="flex flex-wrap gap-1">
            {typeof envelopeNoUpload === 'boolean' && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: envelopeNoUpload ? 'var(--green)' : 'var(--orange)', fontSize: 10 }}>
                {t('release.preflight.cloudManifestNoUpload')}: {envelopeNoUpload ? t('common.yes') : t('common.no')}
              </span>
            )}
            {typeof envelopeRemoteWrite === 'boolean' && (
              <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: envelopeRemoteWrite ? 'var(--orange)' : 'var(--green)', fontSize: 10 }}>
                remote_write: {envelopeRemoteWrite ? t('common.yes') : t('common.no')}
              </span>
            )}
            {envelopeMeta.slice(0, 3).map((item) => (
              <span key={item} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: 10 }}>
                {item}
              </span>
            ))}
            {envelopeReasons.slice(0, 2).map((reason) => (
              <span key={reason} className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: 'var(--orange)', fontSize: 10 }}>
                {reason}
              </span>
            ))}
          </div>
          {envelopeNextAction && (
            <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {envelopeNextAction}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

function ReleaseHealthMatrix({ matrix, t }: { matrix?: ReleasePreflightSummary['release_health_matrix']; t: Translate }) {
  if (!matrix) return null
  const items = matrix.items || []
  if (!matrix.next_action && items.length === 0) return null
  const { color, label } = preflightStatusMeta(matrix.status || 'review', t)
  const visible = items.filter((item) => item.status !== 'ready' || item.blocking).slice(0, 4)
  return (
    <div className="rounded p-1.5 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="font-medium" style={{ color: 'var(--text)', fontSize: 11 }}>{t('release.preflight.healthMatrix')}</span>
        <span className="shrink-0" style={{ color, fontSize: 10 }}>{label}</span>
      </div>
      {matrix.next_action && (
        <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
          {matrix.next_action}
        </div>
      )}
      {visible.length > 0 && (
        <div className="space-y-1">
          {visible.map((item) => (
            <ReleaseHealthMatrixItemRow key={item.id} item={item} t={t} />
          ))}
        </div>
      )}
    </div>
  )
}

function ReleaseHealthMatrixItemRow({ item, t }: { item: ReleaseHealthMatrixItem; t: Translate }) {
  const reasons = item.reasons || []
  const evidence = item.evidence || []
  return (
    <div className="rounded p-1.5" style={{ background: 'var(--bg2)' }}>
      <div className="flex items-start gap-1.5">
        <span className="flex-1 min-w-0 truncate" style={{ color: 'var(--text)', fontSize: 11 }}>{item.label || item.id}</span>
        <span className="shrink-0" style={{ color: statusColor(item.status), fontSize: 10 }}>{statusLabel(item.status, t)}</span>
      </div>
      <div className="mt-0.5 flex flex-wrap gap-1">
        {item.blocking && (
          <span className="rounded px-1 py-0.5" style={{ background: 'var(--bg)', color: 'var(--red)', fontSize: 10 }}>
            {t('release.preflight.blocking')}
          </span>
        )}
        {item.execution_scope && (
          <span className="rounded px-1 py-0.5" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: 10 }}>
            {item.execution_scope}
          </span>
        )}
        {reasons.slice(0, 2).map((reason) => (
          <span key={reason} className="rounded px-1 py-0.5" style={{ background: 'var(--bg)', color: 'var(--orange)', fontSize: 10 }}>
            {reason}
          </span>
        ))}
        {evidence.slice(0, 2).map((entry) => (
          <span key={entry} className="rounded px-1 py-0.5" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: 10 }}>
            {entry}
          </span>
        ))}
      </div>
      {item.next_action && (
        <div className="mt-0.5 leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
          {item.next_action}
        </div>
      )}
    </div>
  )
}

function PreflightRerunPlan({ plan, t }: { plan: ReleasePreflightSummary['rerun_plan']; t: Translate }) {
  if (!plan) return null
  const items = plan.items || []
  const reviewItems = plan.review_items || []
  if (!plan.next_action && items.length === 0 && reviewItems.length === 0) return null
  const { color, label } = preflightStatusMeta(plan.status || 'review', t)
  return (
    <div className="rounded p-1.5 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="font-medium" style={{ color: 'var(--text)', fontSize: 11 }}>{t('release.preflight.rerunPlan')}</span>
        <span className="shrink-0" style={{ color, fontSize: 10 }}>{label}</span>
      </div>
      {plan.next_action && (
        <div className="leading-relaxed" style={{ color: 'var(--text2)', fontSize: 10 }}>
          {plan.next_action}
        </div>
      )}
      <RerunItemGroup title={t('release.preflight.rerunItems')} items={items} t={t} />
      <RerunItemGroup title={t('release.preflight.reviewItems')} items={reviewItems} t={t} muted />
    </div>
  )
}

function RerunItemGroup({ title, items, t, muted = false }: { title: string; items: ReleasePreflightRerunItem[]; t: Translate; muted?: boolean }) {
  if (items.length === 0) return null
  return (
    <div className="space-y-1">
      <div style={{ color: 'var(--text2)', fontSize: 10 }}>{title}</div>
      {items.slice(0, 3).map((item) => (
        <div key={`${title}-${item.id}`} className="rounded p-1.5" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-start gap-1.5">
            <span className="flex-1 min-w-0 truncate" style={{ color: 'var(--text)', fontSize: 11 }}>{item.title || item.id}</span>
            <span className="shrink-0" style={{ color: statusColor(item.status), fontSize: 10 }}>{statusLabel(item.status, t)}</span>
          </div>
          {(item.action || item.reason) && (
            <div className="mt-0.5 leading-relaxed" style={{ color: muted ? 'var(--text2)' : 'var(--orange)', fontSize: 10 }}>
              {item.action || item.reason}
            </div>
          )}
        </div>
      ))}
    </div>
  )
}

function ReleaseCheckRow({ run, running, disabled, t, locale, onRun }: { run: ReleaseRun; running: boolean; disabled: boolean; t: Translate; locale: Locale; onRun: () => void }) {
  const { color, Icon, label } = releaseStatusMeta(running ? 'running' : run.status, t)
  const meta = releaseRunMeta(run, running, t, locale)
  return (
    <div className="rounded p-2" style={{ background: 'var(--bg3)' }}>
      <div className="flex items-start gap-2">
        <Icon size={12} style={{ color, marginTop: 2 }} />
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-1.5">
            <span className="font-medium truncate" style={{ color: 'var(--text)' }}>{run.definition.title}</span>
            <span className="shrink-0" style={{ color, fontSize: 10 }}>{label}</span>
          </div>
          <div className="truncate" style={{ color: 'var(--text2)', fontSize: 10 }}>
            {run.definition.command || run.definition.description}
          </div>
          {meta && (
            <div className="mt-0.5" style={{ color: 'var(--text2)', fontSize: 10 }}>
              {meta}
            </div>
          )}
        </div>
        <button
          type="button"
          onClick={onRun}
          disabled={disabled}
          className="px-1.5 py-0.5 rounded text-xs shrink-0 transition-opacity disabled:opacity-60"
          style={{ background: 'var(--bg)', color: disabled ? 'var(--text2)' : 'var(--accent)' }}
        >
          {t('release.run')}
        </button>
      </div>
      {run.summary && (
        <details className="mt-1.5">
          <summary className="cursor-pointer" style={{ color: 'var(--text2)', fontSize: 10 }}>{t('release.summary')}</summary>
          <pre className="mt-1 p-1.5 rounded overflow-x-auto" style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: 120, fontSize: 10 }}>{run.summary}</pre>
        </details>
      )}
    </div>
  )
}

function releaseNextStep(counts: Record<ReleaseStatus, number>, runningId: string, total: number, t: Translate): string {
  if (runningId) return t('release.next.running')
  if (total === 0) return t('release.next.none')
  if (counts.failed > 0) return t('release.next.failed')
  if (counts.pending > 0) return t('release.next.pending')
  if (counts.running > 0) return t('release.next.unfinished')
  if (counts.passed > 0 && counts.skipped === 0) return t('release.next.passed')
  return t('release.next.skipped')
}

function releaseRunMeta(run: ReleaseRun, running: boolean, t: Translate, locale: Locale): string {
  if (running) return t('release.running')
  if (run.status === 'pending') return ''
  const parts: string[] = []
  if (run.duration > 0) parts.push(formatDuration(run.duration))
  const finished = formatFinishedAt(run.finished_at, locale)
  if (finished) parts.push(finished)
  return parts.join(' / ')
}

function shortSummary(summary?: string): string {
  const text = (summary || '').trim().replace(/\s+/g, ' ')
  if (!text) return ''
  return text.length > 140 ? `${text.slice(0, 140)}...` : text
}

function formatDuration(nanos: number): string {
  const ms = nanos / 1_000_000
  if (ms < 1000) return `${Math.max(1, Math.round(ms))}ms`
  const seconds = ms / 1000
  if (seconds < 60) return `${seconds.toFixed(1)}s`
  return `${Math.floor(seconds / 60)}m ${Math.round(seconds % 60)}s`
}

function formatFinishedAt(value: string | undefined, locale: Locale): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleTimeString(locale === 'en' ? 'en-US' : 'zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

function CountBadge({ label, value, color = 'var(--text2)' }: { label: string; value: number; color?: string }) {
  return (
    <div className="rounded p-1.5 text-center" style={{ background: 'var(--bg)' }}>
      <div className="font-semibold" style={{ color }}>{value}</div>
      <div style={{ color: 'var(--text2)', fontSize: 10 }}>{label}</div>
    </div>
  )
}

function MiniStatus({ label, value, color }: { label: string; value: string; color: string }) {
  return (
    <div className="rounded p-1.5 min-w-0" style={{ background: 'var(--bg)' }}>
      <div className="truncate" style={{ color: 'var(--text2)', fontSize: 10 }}>{label}</div>
      <div className="truncate font-medium" style={{ color }}>{value}</div>
    </div>
  )
}

function releaseStatusMeta(status: ReleaseStatus, t: Translate): { color: string; label: string; Icon: LucideIcon } {
  switch (status) {
    case 'passed': return { color: 'var(--green)', label: t('release.passed'), Icon: CheckCircle }
    case 'failed': return { color: 'var(--red)', label: t('release.failed'), Icon: XCircle }
    case 'running': return { color: 'var(--accent)', label: t('release.running'), Icon: Clock }
    case 'skipped': return { color: 'var(--text2)', label: t('release.skipped'), Icon: Clock }
    default: return { color: 'var(--text2)', label: t('release.pending'), Icon: Clock }
  }
}

function preflightStatusMeta(status: string, t: Translate): { color: string; label: string; Icon: LucideIcon } {
  switch (status) {
    case 'ready': return { color: 'var(--green)', label: t('release.preflight.ready'), Icon: ShieldCheck }
    case 'blocked': return { color: 'var(--red)', label: t('release.preflight.blocked'), Icon: XCircle }
    case 'running': return { color: 'var(--accent)', label: t('release.running'), Icon: Clock }
    case 'review': return { color: 'var(--orange)', label: t('release.preflight.review'), Icon: AlertTriangle }
    default: return { color: 'var(--text2)', label: statusLabel(status, t), Icon: Server }
  }
}

function checkStatusLabel(check: ReleasePreflightCheckStatus | undefined, t: Translate): string {
  return statusLabel(check?.status || 'unknown', t)
}

function cloudStatusLabel(status: string, t: Translate): string {
  switch (status) {
    case 'dry_run_ready': return t('release.preflight.cloudDryRunReady')
    case 'not_configured': return t('release.preflight.cloudNotConfigured')
    default: return statusLabel(status || 'unknown', t)
  }
}

function manifestStatusMeta(status: string, t: Translate): { color: string; label: string } {
  if (status === 'dry_run_only') return { color: 'var(--green)', label: t('release.preflight.cloudManifestDryRunStatus') }
  return { color: statusColor(status), label: statusLabel(status || 'unknown', t) }
}

function statusLabel(status: string, t: Translate): string {
  switch (status) {
    case 'ready': return t('release.preflight.ready')
    case 'blocked': return t('release.preflight.blocked')
    case 'unavailable': return t('release.preflight.unavailableShort')
    case 'review': return t('release.preflight.review')
    case 'passed': return t('release.passed')
    case 'failed': return t('release.failed')
    case 'running': return t('release.running')
    case 'pending': return t('release.pending')
    case 'skipped': return t('release.skipped')
    case 'missing': return t('release.preflight.missing')
    case 'dry_run_ready': return t('release.preflight.cloudDryRunReady')
    case 'not_configured': return t('release.preflight.cloudNotConfigured')
    default: return status || t('release.preflight.unknown')
  }
}

function statusColor(status: string | undefined): string {
  switch (status) {
    case 'ready':
    case 'passed':
    case 'dry_run_ready':
      return 'var(--green)'
    case 'blocked':
    case 'failed':
    case 'missing':
    case 'unavailable':
      return 'var(--red)'
    case 'running':
      return 'var(--accent)'
    case 'pending':
    case 'review':
      return 'var(--orange)'
    case 'skipped':
    case 'not_configured':
      return 'var(--text2)'
    default:
      return 'var(--text2)'
  }
}

function preflightAdvisory(preflight: ReleasePreflightSummary, running: boolean, t: Translate): string {
  const localRunnerStatus = safeText(preflight.local_runner?.status).toLowerCase()
  if (running || preflight.required_status === 'running' || localRunnerStatus === 'running') return t('release.preflight.waiting')
  if (preflight.required_status === 'pending') return t('release.preflight.pendingHint')
  if (localRunnerStatus === 'skipped') return t('release.preflight.localSkippedHint')
  const cloudStatus = safeText(preflight.cloud_runner?.status)
  const cloudGate = safeText(preflight.cloud_runner?.readiness_gate)
  if (cloudStatus === 'blocked' || cloudGate === 'blocked') return t('release.preflight.cloudBlockedHint')
  if (preflight.secret_scan?.status === 'failed') return t('release.preflight.secretFailedHint')
  return ''
}

function safeText(value: unknown): string {
  return typeof value === 'string' ? value.trim() : ''
}

function asRecord(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value) ? value as Record<string, unknown> : {}
}

function numberValue(value: unknown, fallback?: number): number | undefined {
  return typeof value === 'number' ? value : fallback
}

function stringList(value: unknown): string[] {
  return Array.isArray(value) ? value.map((item) => safeText(item)).filter(Boolean) : []
}

function recordList(value: unknown): Record<string, unknown>[] {
  return Array.isArray(value) ? value.map((item) => asRecord(item)).filter((item) => Object.keys(item).length > 0) : []
}

function boolRecord(value: unknown): Record<string, boolean> {
  const data = asRecord(value)
  const out: Record<string, boolean> = {}
  for (const [key, raw] of Object.entries(data)) {
    if (typeof raw === 'boolean') out[key] = raw
  }
  return out
}
