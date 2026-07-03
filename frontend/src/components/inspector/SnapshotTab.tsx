import { useCallback, useEffect, useMemo, useState } from 'react'
import { Activity, AlertTriangle, CheckCircle2, Clock, FileText, LockKeyhole, RefreshCw, RotateCcw, Shield, Target, Zap } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation, type TranslationKey } from '../../i18n'
import { useSessionStore } from '../../store/sessionStore'
import Skeleton from '../common/Skeleton'
import { CompactMetric, EmptyState, KeyValue, Section, StatCard } from './healthCommon'

type Translate = (key: TranslationKey, params?: Record<string, string | number> | string) => string

interface SessionSnapshot {
  schema_version?: number
  generated_at?: number
  status?: string
  failure_category?: string
  session?: {
    id?: string
    title?: string
    model_id?: string
    message_count?: number
    prompt_tokens?: number
    completion_tokens?: number
    cost?: number
    created_at?: number
    updated_at?: number
  }
  runtime?: {
    message_count?: number
    tool_call_count?: number
    event_count?: number
  }
  latest_event?: {
    type?: string
    position?: number
    data_keys?: string[]
    data_key_count?: number
    stores_data?: boolean
  }
  permission_audit?: {
    count?: number
    recent_count?: number
    replay_checked?: number
    replay_drift_count?: number
  }
  goals?: Array<{
    id?: string
    description?: string
    status?: string
    step_count?: number
    has_checkpoint?: boolean
  }>
  sensitive_policy?: {
    stores_secret_value?: boolean
    stores_full_output?: boolean
    stores_diff_content?: boolean
    stores_file_content?: boolean
    stores_event_data?: boolean
    stores_audit_input?: boolean
    read_only?: boolean
  }
}

interface SessionRevertPlanGroup {
  id?: string
  area?: string
  count?: number
  validation_command?: string
  decision?: {
    decision?: string
    validation_status?: string
  }
}

export interface SessionRevertPlan {
  status?: string
  failure_category?: string
  markdown_path?: string
  snapshot?: {
    fingerprint_match?: boolean
  }
  worktree?: {
    sensitive_path_count?: number
    untracked_file_count?: number
  }
  review_plan?: {
    group_count?: number
    pending_group_count?: number
    groups?: SessionRevertPlanGroup[]
  }
  blocked_reasons?: Array<{
    code?: string
    message?: string
  }>
  revert_plan?: {
    available?: boolean
    next_action?: string
    executes_revert?: boolean
    destructive_command_generated?: boolean
  }
  sensitive_policy?: {
    read_only?: boolean
    stores_diff_content?: boolean
    stores_file_content?: boolean
    stores_full_output?: boolean
    stores_audit_input?: boolean
    executes_revert?: boolean
    destructive_command_generated?: boolean
  }
}

export default function SnapshotTab() {
  const { t } = useTranslation()
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const [snapshot, setSnapshot] = useState<SessionSnapshot | null>(null)
  const [revertPlan, setRevertPlan] = useState<SessionRevertPlan | null>(null)
  const [revertPlanError, setRevertPlanError] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const loadSnapshot = useCallback(async () => {
    setLoading(true)
    setError('')
    setRevertPlanError('')
    try {
      const query = sid ? `?session_id=${encodeURIComponent(sid)}` : ''
      const [snapshotResult, revertPlanResult] = await Promise.allSettled([
        api.get<SessionSnapshot>(`/session/snapshot${query}`),
        api.get<SessionRevertPlan>('/session/revert-plan'),
      ])
      if (snapshotResult.status === 'fulfilled') {
        setSnapshot(snapshotResult.value)
      } else {
        setSnapshot(null)
        setError(snapshotResult.reason instanceof Error ? snapshotResult.reason.message : t('snapshot.loadFailed'))
      }
      if (revertPlanResult.status === 'fulfilled') {
        setRevertPlan(revertPlanResult.value)
      } else {
        console.warn('[SnapshotTab] 加载 session revert plan 失败', revertPlanResult.reason)
        setRevertPlan(null)
        setRevertPlanError(revertPlanResult.reason instanceof Error ? revertPlanResult.reason.message : t('snapshot.revertLoadFailed'))
      }
    } catch (err) {
      console.warn('[SnapshotTab] 加载 session snapshot 失败', err)
      setSnapshot(null)
      setRevertPlan(null)
      setError(err instanceof Error ? err.message : t('snapshot.loadFailed'))
    } finally {
      setLoading(false)
    }
  }, [sid, t])

  useEffect(() => {
    const timer = setTimeout(() => { void loadSnapshot() }, 0)
    return () => clearTimeout(timer)
  }, [loadSnapshot])

  const eventKeys = useMemo(() => snapshot?.latest_event?.data_keys || [], [snapshot])
  const goals = snapshot?.goals || []
  const policy = snapshot?.sensitive_policy
  const session = snapshot?.session
  const runtime = snapshot?.runtime
  const audit = snapshot?.permission_audit
  const revertGroups = useMemo(() => revertPlan?.review_plan?.groups || [], [revertPlan])
  const validationGroups = useMemo(
    () => revertGroups.filter((group) => group.validation_command).slice(0, 3),
    [revertGroups],
  )
  const blockedReasons = revertPlan?.blocked_reasons || []

  return (
    <div className="p-3 text-xs space-y-3">
      <SnapshotHeader snapshot={snapshot} loading={loading} onRefresh={() => void loadSnapshot()} />

      {loading && <SnapshotLoading />}
      {!loading && error && <EmptyState text={error} />}
      {!loading && !error && !snapshot && <EmptyState text={t('snapshot.empty')} />}

      {!loading && !error && snapshot && (
        <>
          <div className="grid grid-cols-2 gap-2">
            <StatCard label={t('snapshot.messages')} value={session?.message_count || runtime?.message_count || 0} color="var(--accent)" />
            <StatCard label={t('snapshot.auditDecisions')} value={audit?.count || 0} color="var(--green)" />
            <StatCard label={t('snapshot.eventKeys')} value={snapshot.latest_event?.data_key_count || eventKeys.length} color="var(--purple)" />
            <StatCard label={t('snapshot.goalCount')} value={goals.length} color="var(--orange)" />
          </div>

          <Section title={t('snapshot.session')} icon={<FileText size={12} />}>
            <div className="space-y-1.5">
              <KeyValue label={t('snapshot.sessionId')} value={session?.id || '—'} />
              <KeyValue label={t('snapshot.titleLabel')} value={session?.title || '—'} />
              <KeyValue label={t('snapshot.model')} value={session?.model_id || '—'} />
              <KeyValue label={t('snapshot.updatedAt')} value={formatUnixTime(session?.updated_at)} />
            </div>
          </Section>

          <Section title={t('snapshot.runtime')} icon={<Activity size={12} />}>
            <div className="grid grid-cols-2 gap-2">
              <CompactMetric label={t('snapshot.promptTokens')} value={formatNumber(session?.prompt_tokens)} />
              <CompactMetric label={t('snapshot.completionTokens')} value={formatNumber(session?.completion_tokens)} />
              <CompactMetric label={t('snapshot.tools')} value={formatNumber(runtime?.tool_call_count)} />
              <CompactMetric label={t('snapshot.cost')} value={`$${(session?.cost || 0).toFixed(4)}`} />
            </div>
          </Section>

          <Section title={t('snapshot.latestEvent')} icon={<Zap size={12} />}>
            {snapshot.latest_event ? (
              <div className="space-y-1.5">
                <KeyValue label={t('snapshot.eventType')} value={snapshot.latest_event.type || '—'} />
                <KeyValue label={t('snapshot.eventPosition')} value={formatNumber(snapshot.latest_event.position)} />
                <div className="flex flex-wrap gap-1 pt-1">
                  {eventKeys.length === 0 ? (
                    <span style={{ color: 'var(--text2)' }}>{t('snapshot.noEventKeys')}</span>
                  ) : eventKeys.slice(0, 8).map((key) => (
                    <span key={key} className="rounded-md px-1.5 py-0.5 font-mono" style={{ background: 'var(--bg)', border: '1px solid var(--border)', color: 'var(--text2)', fontSize: 10 }}>
                      {key}
                    </span>
                  ))}
                </div>
              </div>
            ) : <EmptyState text={t('snapshot.noLatestEvent')} />}
          </Section>

          <Section title={t('snapshot.permissionAudit')} icon={<Shield size={12} />}>
            <div className="grid grid-cols-2 gap-2">
              <CompactMetric label={t('snapshot.auditRecent')} value={formatNumber(audit?.recent_count)} />
              <CompactMetric label={t('snapshot.auditReplayChecked')} value={formatNumber(audit?.replay_checked)} />
              <CompactMetric label={t('snapshot.auditReplayDrift')} value={formatNumber(audit?.replay_drift_count)} />
              <CompactMetric label={t('snapshot.readOnly')} value={policy?.read_only ? t('common.yes') : t('common.no')} />
            </div>
          </Section>

          <Section title={t('snapshot.goals')} icon={<Target size={12} />}>
            {goals.length === 0 ? (
              <EmptyState text={t('snapshot.noGoals')} />
            ) : (
              <div className="space-y-1">
                {goals.slice(0, 3).map((goal) => (
                  <div key={goal.id || goal.description} className="ui-compact-metric p-2">
                    <div className="truncate font-medium" style={{ color: 'var(--text)' }}>{goal.description || goal.id || 'Goal'}</div>
                    <div className="mt-1 flex items-center justify-between gap-2" style={{ color: 'var(--text2)', fontSize: 10 }}>
                      <span className="truncate">{goal.status || '—'}</span>
                      <span className="shrink-0 tabular-nums">{t('snapshot.goalSteps')}: {goal.step_count || 0}</span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </Section>

          <Section title={t('snapshot.revert')} icon={<RotateCcw size={12} />}>
            <RevertPlanPanel
              plan={revertPlan}
              error={revertPlanError}
              blockedReasons={blockedReasons}
              validationGroups={validationGroups}
            />
          </Section>

          <Section title={t('snapshot.policy')} icon={<Shield size={12} />}>
            <div className="space-y-1">
              <PolicyRow label={t('snapshot.noSecretValue')} ok={!policy?.stores_secret_value} />
              <PolicyRow label={t('snapshot.noEventData')} ok={!policy?.stores_event_data} />
              <PolicyRow label={t('snapshot.noAuditInput')} ok={!policy?.stores_audit_input} />
              <PolicyRow label={t('snapshot.noDiffFileContent')} ok={!policy?.stores_diff_content && !policy?.stores_file_content} />
            </div>
          </Section>
        </>
      )}
    </div>
  )
}

function SnapshotHeader({
  snapshot,
  loading,
  onRefresh,
}: {
  snapshot: SessionSnapshot | null
  loading: boolean
  onRefresh: () => void
}) {
  const { t } = useTranslation()
  const status = snapshot?.status || (loading ? 'loading' : 'unknown')
  const statusColor = getSnapshotStatusColor(status)
  return (
    <div
      className="rounded-lg p-3"
      style={{
        background: 'linear-gradient(135deg, color-mix(in srgb, var(--bg2) 88%, var(--accent) 12%), var(--bg2))',
        border: '1px solid var(--border)',
        boxShadow: 'inset 0 1px 0 color-mix(in srgb, white 26%, transparent)',
      }}
    >
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0 space-y-1">
          <div className="flex items-center gap-2">
            <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md" style={{ background: 'var(--bg)', color: 'var(--accent)' }}>
              <FileText size={15} />
            </span>
            <div className="min-w-0">
              <div className="truncate text-sm font-semibold text-balance" style={{ color: 'var(--text)' }}>
                {t('snapshot.title')}
              </div>
              <div className="mt-0.5 flex min-w-0 flex-wrap items-center gap-1.5" style={{ color: 'var(--text2)', fontSize: 10 }}>
                <SnapshotStatusPill status={status} color={statusColor} />
                <span className="inline-flex min-w-0 items-center gap-1 truncate">
                  <Clock size={10} />
                  <span className="truncate">{formatUnixTime(snapshot?.generated_at || snapshot?.session?.updated_at)}</span>
                </span>
              </div>
            </div>
          </div>
          <div className="flex items-start gap-1.5 text-pretty" style={{ color: 'var(--text2)', lineHeight: 1.45 }}>
            <LockKeyhole size={12} className="mt-0.5 shrink-0" style={{ color: 'var(--green)' }} />
            <span>{t('snapshot.safePreview')}</span>
          </div>
        </div>
        <button
          type="button"
          onClick={onRefresh}
          disabled={loading}
          title={t('snapshot.refresh')}
          aria-label={t('snapshot.refresh')}
          className="ui-icon-button ui-focus-ring shrink-0 disabled:opacity-40"
          style={{ color: loading ? 'var(--accent)' : 'var(--text2)' }}
        >
          <RefreshCw size={14} className={loading ? 'animate-spin' : ''} />
        </button>
      </div>
    </div>
  )
}

function SnapshotStatusPill({ status, color }: { status: string; color: string }) {
  const { t } = useTranslation()
  const Icon = status === 'ready' || status === 'ok' || status === 'available' ? CheckCircle2 : status.startsWith('blocked') || status === 'error' ? AlertTriangle : Clock
  return (
    <span className="ui-status-pill" style={{ color, background: 'var(--bg)', border: '1px solid color-mix(in srgb, var(--border) 70%, transparent)' }}>
      <Icon size={11} />
      {formatSnapshotStatus(status, t)}
    </span>
  )
}

function SnapshotLoading() {
  return (
    <div className="space-y-3">
      <div className="grid grid-cols-2 gap-2">
        <Skeleton lines={1} />
        <Skeleton lines={1} />
      </div>
      <Skeleton lines={4} />
    </div>
  )
}

function RevertPlanPanel({
  plan,
  error,
  blockedReasons,
  validationGroups,
}: {
  plan: SessionRevertPlan | null
  error: string
  blockedReasons: Array<{ code?: string; message?: string }>
  validationGroups: SessionRevertPlanGroup[]
}) {
  const { t } = useTranslation()
  if (error) {
    return (
      <div className="ui-compact-metric space-y-1.5 p-2">
        <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--orange)' }}>
          <AlertTriangle size={12} />
          {t('snapshot.revertUnavailable')}
        </div>
        <div className="text-pretty" style={{ color: 'var(--text2)' }}>{error}</div>
      </div>
    )
  }
  if (!plan) {
    return (
      <div className="ui-compact-metric space-y-1.5 p-2">
        <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--orange)' }}>
          <AlertTriangle size={12} />
          {t('snapshot.revertUnavailable')}
        </div>
        <div className="text-pretty" style={{ color: 'var(--text2)' }}>{t('snapshot.revertReadOnly')}</div>
      </div>
    )
  }
  const status = plan.status || 'unknown'
  const statusColor = getRevertStatusColor(status)
  const StatusIcon = plan.revert_plan?.available ? CheckCircle2 : AlertTriangle
  const nonDestructive = isRevertPlanNonDestructive(plan)
  return (
    <div className="ui-compact-metric space-y-2 p-2">
      <div className="flex items-start justify-between gap-2">
        <div className="min-w-0">
          <div className="truncate font-medium" style={{ color: statusColor }}>{formatRevertStatus(status)}</div>
          <div className="truncate" style={{ color: 'var(--text2)', fontSize: 10 }}>
            {plan.failure_category || 'none'}
          </div>
        </div>
        <span className="ui-status-pill shrink-0" style={{ color: statusColor, background: 'var(--bg2)', border: '1px solid var(--border)' }}>
          <StatusIcon size={11} />
          {plan.revert_plan?.available ? t('snapshot.revertReviewReady') : t('snapshot.revertBlocked')}
        </span>
      </div>

      <div className="grid grid-cols-2 gap-2">
        <CompactMetric label={t('snapshot.revertGroups')} value={formatNumber(plan.review_plan?.group_count)} />
        <CompactMetric label={t('snapshot.revertPending')} value={formatNumber(plan.review_plan?.pending_group_count)} />
        <CompactMetric label={t('snapshot.revertSensitive')} value={formatNumber(plan.worktree?.sensitive_path_count)} />
        <CompactMetric label={t('snapshot.revertUntracked')} value={formatNumber(plan.worktree?.untracked_file_count)} />
      </div>

      <div className="grid grid-cols-2 gap-2">
        <CompactMetric label={t('snapshot.revertFingerprint')} value={plan.snapshot?.fingerprint_match ? t('common.yes') : t('common.no')} />
        <CompactMetric label={t('snapshot.readOnly')} value={plan.sensitive_policy?.read_only ? t('common.yes') : t('common.no')} />
        <CompactMetric label={t('snapshot.revertNoExecuteMetric')} value={nonDestructive ? t('common.yes') : t('common.no')} />
      </div>

      {blockedReasons.length > 0 && (
        <div className="space-y-1">
          <div className="font-medium" style={{ color: 'var(--text2)', fontSize: 10 }}>{t('snapshot.revertBlockedReasons')}</div>
          {blockedReasons.slice(0, 3).map((reason, index) => (
            <div key={`${reason.code || 'reason'}-${index}`} className="rounded-md px-2 py-1 text-pretty" style={{ background: 'var(--bg2)', border: '1px solid var(--border)', color: 'var(--text2)', fontSize: 10 }}>
              <span className="font-mono" style={{ color: statusColor }}>{reason.code || 'blocked'}</span>
              {reason.message ? `: ${reason.message}` : ''}
            </div>
          ))}
        </div>
      )}

      {validationGroups.length > 0 && (
        <div className="space-y-1">
          <div className="font-medium" style={{ color: 'var(--text2)', fontSize: 10 }}>{t('snapshot.revertValidation')}</div>
          {validationGroups.map((group) => (
            <div key={group.id || group.area} className="rounded-md px-2 py-1" style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }}>
              <div className="flex items-center justify-between gap-2" style={{ color: 'var(--text)' }}>
                <span className="truncate font-medium">{group.area || group.id || 'group'}</span>
                <span className="ui-status-pill shrink-0" style={{ color: 'var(--text2)', background: 'var(--bg)' }}>{group.decision?.validation_status || 'not_recorded'}</span>
              </div>
              <div className="truncate font-mono tabular-nums" style={{ color: 'var(--text2)', fontSize: 10 }}>{group.validation_command}</div>
            </div>
          ))}
        </div>
      )}

      <div className="text-pretty" style={{ color: 'var(--text2)' }}>{plan.revert_plan?.next_action || t('snapshot.revertReadOnly')}</div>
      <div className="flex items-start gap-1.5 text-pretty" style={{ color: 'var(--text2)', fontSize: 10 }}>
        <LockKeyhole size={11} className="mt-0.5 shrink-0" style={{ color: nonDestructive ? 'var(--green)' : 'var(--red)' }} />
        <span>{nonDestructive ? t('snapshot.revertNoExecute') : t('snapshot.revertPolicyViolation')}</span>
      </div>
    </div>
  )
}

export function isRevertPlanNonDestructive(plan: SessionRevertPlan | null | undefined) {
  if (!plan) return true
  return plan.revert_plan?.executes_revert !== true &&
    plan.revert_plan?.destructive_command_generated !== true &&
    plan.sensitive_policy?.executes_revert !== true &&
    plan.sensitive_policy?.destructive_command_generated !== true
}

function PolicyRow({ label, ok }: { label: string; ok: boolean }) {
  const Icon = ok ? CheckCircle2 : AlertTriangle
  return (
    <div className="ui-compact-metric flex items-center justify-between gap-2 px-2 py-1.5">
      <span className="min-w-0 text-pretty" style={{ color: 'var(--text2)' }}>{label}</span>
      <span className="ui-status-pill shrink-0" style={{ color: ok ? 'var(--green)' : 'var(--red)', background: 'var(--bg2)' }}>
        <Icon size={11} />
        {ok ? 'OK' : 'REVIEW'}
      </span>
    </div>
  )
}

function formatNumber(value: number | undefined) {
  return typeof value === 'number' && Number.isFinite(value) ? value.toLocaleString() : '0'
}

function formatUnixTime(value: number | undefined) {
  if (!value) return '—'
  return new Date(value * 1000).toLocaleString()
}

function getSnapshotStatusColor(status: string) {
  if (status === 'ready' || status === 'ok' || status === 'available') return 'var(--green)'
  if (status === 'loading') return 'var(--accent)'
  if (status.startsWith('blocked') || status === 'error' || status === 'failed') return 'var(--red)'
  if (status === 'unavailable' || status === 'skipped') return 'var(--orange)'
  return 'var(--text2)'
}

function formatSnapshotStatus(status: string, translate: Translate) {
  if (status === 'loading') return translate('snapshot.statusLoading')
  if (status === 'ready' || status === 'ok' || status === 'available') return translate('snapshot.statusReady')
  if (status.startsWith('blocked')) return translate('snapshot.statusBlocked')
  if (status === 'unavailable' || status === 'skipped') return translate('snapshot.statusUnavailable')
  if (status === 'unknown') return translate('snapshot.statusUnknown')
  return status.replace(/_/g, ' ')
}

function getRevertStatusColor(status: string) {
  if (status === 'ready_for_review') return 'var(--green)'
  if (status.startsWith('blocked')) return 'var(--red)'
  if (status === 'unavailable') return 'var(--orange)'
  return 'var(--text2)'
}

function formatRevertStatus(status: string) {
  return status.replace(/_/g, ' ')
}
