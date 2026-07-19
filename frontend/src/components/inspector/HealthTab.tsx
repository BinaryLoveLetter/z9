import { useMemo, useState } from 'react'
import { Activity, AlertCircle, AlertTriangle, CheckCircle2, Cpu, Database, DollarSign, GitBranch, PlayCircle, RotateCcw, Wrench } from 'lucide-react'
import Skeleton from '../common/Skeleton'
import ReleaseChecklistPanel from './release/ReleaseChecklistPanel'
import DesktopPanel from './DesktopStatus'
import HealthOverview from './HealthOverview'
import VisionPanel from './VisionStatus'
import { CompactMetric, EmptyState, KeyValue, Section, StatCard } from './healthCommon'
import { useHealthStatus } from './useHealthStatus'
import { buildHealthSummary, buildReleaseSummary, gitDirtyCount, gitStagedCount, gitUntrackedCount } from './healthUtils'
import { useTranslation } from '../../i18n'
import { template } from '../../utils/template'
import type { LocalEnvironmentSummary, ProcessHealthSummary } from './healthTypes'

export default function HealthTab() {
  const { t } = useTranslation()
  const {
    data,
    loading,
    cost,
    releaseRuns,
    releasePreflight,
    releaseRunning,
    runReleaseChecks,
    runMaintenance,
  } = useHealthStatus()

  const lsp = data?.lsp
  const git = data?.git
  const stats = data?.session_stats
  const modelRuntime = data?.model_runtime
  const vision = data?.vision
  const desktop = data?.desktop
  const recovery = data?.recovery_summary
  const localEnv = data?.local_environment
  const deepSeekLong = data?.deepseek_long_session
  const processHealth = data?.process_health
  const maintenance = data?.maintenance
  const releaseSummary = useMemo(() => buildReleaseSummary(releaseRuns, t), [releaseRuns, t])
  const healthSummary = useMemo(() => buildHealthSummary(data, releaseSummary, t), [data, releaseSummary, t])
  const [resumingRunId, setResumingRunId] = useState('')
  const interruptedRun = recovery?.interrupted_runs?.[0]

  const resumeInterruptedRun = () => {
    if (!interruptedRun?.can_resume || !interruptedRun.session_id || !interruptedRun.run_id) return
    const confirmed = window.confirm(t('health.resumeConfirm', {
      status: interruptedRun.status,
      run: interruptedRun.run_id,
      reason: interruptedRun.reason || t('health.resumeConfirmDefaultReason'),
    }))
    if (!confirmed) return
    setResumingRunId(interruptedRun.run_id)
    document.dispatchEvent(new CustomEvent('alaric-resume-run', {
      detail: { sessionId: interruptedRun.session_id, runId: interruptedRun.run_id },
    }))
    window.setTimeout(() => setResumingRunId(''), 1200)
  }

  if (loading) return <div className="p-2"><Skeleton lines={5} /></div>

  return (
    <div className="p-2 space-y-3 text-xs">
      <HealthOverview
        summary={healthSummary}
        cost={cost}
        lsp={lsp}
        git={git}
        stats={stats}
        release={releaseSummary}
      />

      {recovery && (
        <Section title={t('health.recovery')} icon={<RotateCcw size={12} />}>
          <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)' }}>
            <div className="flex items-start justify-between gap-2">
              <div className="min-w-0">
                <div className="font-medium" style={{ color: recovery.status === 'attention' ? 'var(--orange)' : 'var(--text)' }}>
                  {recovery.summary || t('health.recoveryReady')}
                </div>
                <div className="mt-0.5" style={{ color: 'var(--text2)', fontSize: 11 }}>{recovery.next_action}</div>
              </div>
              <span className="shrink-0" style={{ color: recovery.status === 'attention' ? 'var(--orange)' : 'var(--green)', fontSize: 11 }}>
                {recovery.status}
              </span>
            </div>
            <div className="grid grid-cols-3 gap-2">
              <StatCard label={t('health.recoveryRuns')} value={recovery.interrupted_runs?.length || 0} color={recovery.interrupted_runs?.length ? 'var(--orange)' : 'var(--green)'} />
              <StatCard label={t('health.recoveryGoals')} value={recovery.resumable_goals?.length || 0} color={recovery.resumable_goals?.length ? 'var(--accent)' : 'var(--green)'} />
              <StatCard label={t('health.recoveryAutomations')} value={recovery.automation?.enabled || 0} color="var(--text2)" />
            </div>
            {recovery.latest_session && (
              <KeyValue
                label={t('health.recoveryLatestSession')}
                value={`${recovery.latest_session.title || recovery.latest_session.id} · ${recovery.latest_session.message_count}`}
              />
            )}
            {recovery.last_abnormal_exit_at ? (
              <KeyValue label={t('health.recoveryLastAbnormalExit')} value={formatTime(recovery.last_abnormal_exit_at)} valueColor="var(--orange)" />
            ) : null}
            {interruptedRun && (
              <div className="flex items-center justify-between gap-2">
                <div className="min-w-0 flex-1">
                  <KeyValue
                    label={t('health.recoveryInterruptedRun')}
                    value={`${interruptedRun.status} · ${interruptedRun.run_id}`}
                    valueColor="var(--orange)"
                  />
                  {interruptedRun.workspace_state?.status && (
                    <div className="mt-1" style={{ color: workspaceStateColor(interruptedRun.workspace_state.status), fontSize: 11 }}>
                      {workspaceStateLabel(interruptedRun.workspace_state.status, t)}
                    </div>
                  )}
                </div>
                {interruptedRun.can_resume && (
                  <button
                    type="button"
                    className="ui-focus-ring inline-flex shrink-0 items-center gap-1 rounded px-2 py-1"
                    style={{ background: 'var(--accent)', color: '#fff', fontSize: 11 }}
                    disabled={resumingRunId === interruptedRun.run_id}
                    onClick={resumeInterruptedRun}
                    title={interruptedRun.reason || t('health.resumeConfirmDefaultReason')}
                  >
                    <PlayCircle size={12} />
                    <span>{resumingRunId === interruptedRun.run_id ? t('health.resumeStartingShort') : t('health.resumeRun')}</span>
                  </button>
                )}
              </div>
            )}
          </div>
        </Section>
      )}

      {localEnv && (
        <Section title={t('health.localEnvironment')} icon={<Wrench size={12} />}>
          <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)' }}>
            <div className="flex items-start justify-between gap-2">
              <div className="min-w-0">
                <div className="font-medium" style={{ color: localEnv.status === 'attention' ? 'var(--orange)' : 'var(--text)' }}>
                  {localEnv.summary}
                </div>
                <div className="mt-0.5" style={{ color: 'var(--text2)', fontSize: 11 }}>{localEnv.next_action}</div>
              </div>
              <span className="shrink-0" style={{ color: localEnv.status === 'attention' ? 'var(--orange)' : 'var(--green)', fontSize: 11 }}>
                {localEnv.status}
              </span>
            </div>
            <div className="grid grid-cols-5 gap-1.5">
              {localEnv.tools.map((tool) => (
                <div key={tool.name} className="rounded p-1.5 text-center" style={{ background: 'var(--bg)' }} title={tool.message}>
                  <div className="flex justify-center mb-0.5" style={{ color: tool.found ? 'var(--green)' : tool.required ? 'var(--orange)' : 'var(--text2)' }}>
                    {tool.found ? <CheckCircle2 size={12} /> : <AlertTriangle size={12} />}
                  </div>
                  <div style={{ color: 'var(--text)', fontFamily: 'var(--font-mono)', fontSize: 11 }}>{tool.name}</div>
                </div>
              ))}
            </div>
            <KeyValue
              label={t('health.providerEnv')}
              value={providerEnvSummary(localEnv)}
              valueColor={localEnv.provider_envs.some((env) => env.current && !env.loaded) ? 'var(--orange)' : 'var(--text)'}
            />
            {localEnv.missing && localEnv.missing.length > 0 && (
              <KeyValue label={t('health.missing')} value={localEnv.missing.join(', ')} valueColor="var(--orange)" />
            )}
          </div>
        </Section>
      )}

      {deepSeekLong && (
        <Section title={t('health.deepseekLongSession')} icon={<Activity size={12} />}>
          <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)' }}>
            <div className="flex items-start justify-between gap-2">
              <div className="min-w-0">
                <div className="font-medium" style={{ color: deepSeekLong.status === 'attention' ? 'var(--orange)' : deepSeekLong.active ? 'var(--text)' : 'var(--text2)' }}>
                  {deepSeekLong.summary}
                </div>
                <div className="mt-0.5" style={{ color: 'var(--text2)', fontSize: 11 }}>{deepSeekLong.next_action}</div>
              </div>
              <span className="shrink-0" style={{ color: deepSeekLong.status === 'attention' ? 'var(--orange)' : deepSeekLong.active ? 'var(--green)' : 'var(--text2)', fontSize: 11 }}>
                {deepSeekLong.status}
              </span>
            </div>
            <div className="grid grid-cols-4 gap-2">
              <CompactMetric label={t('health.contextUsage')} value={formatPercent(deepSeekLong.context_used_ratio)} />
              <CompactMetric label={t('health.cacheHit')} value={formatPercent(deepSeekLong.cache_hit_rate)} />
              <StatCard label={t('health.cacheRead')} value={deepSeekLong.cache_read_tokens || 0} color="var(--green)" />
              <StatCard label={t('health.inputTokens')} value={deepSeekLong.input_tokens || 0} color="var(--text2)" />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <KeyValue label={t('health.deepseekModel')} value={deepSeekLong.model || deepSeekLong.provider || '—'} />
              <KeyValue label={t('health.contextWindow')} value={deepSeekLong.context_window ? formatCompactNumber(deepSeekLong.context_window) : '—'} />
            </div>
            {deepSeekLong.recommendations?.length > 0 && (
              <div className="space-y-1">
                {deepSeekLong.recommendations.slice(0, 3).map((item, index) => (
                  <div key={`${item}-${index}`} className="rounded px-2 py-1" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: 11 }}>
                    {item}
                  </div>
                ))}
              </div>
            )}
          </div>
        </Section>
      )}

      {processHealth && (
        <Section title={t('health.processHealth')} icon={<Cpu size={12} />}>
          <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)' }}>
            <div className="flex items-start justify-between gap-2">
              <div className="min-w-0">
                <div className="font-medium" style={{ color: processHealth.status === 'attention' ? 'var(--orange)' : 'var(--text)' }}>
                  {processHealth.summary}
                </div>
                <div className="mt-0.5" style={{ color: 'var(--text2)', fontSize: 11 }}>{processHealth.next_action}</div>
              </div>
              <span className="shrink-0" style={{ color: processHealth.status === 'attention' ? 'var(--orange)' : 'var(--green)', fontSize: 11 }}>
                {processHealth.status}
              </span>
            </div>
            <div className="grid grid-cols-4 gap-2">
              <CompactMetric label={t('health.uptime')} value={formatDuration(processHealth.uptime_seconds)} />
              <StatCard label={t('health.goroutines')} value={processHealth.goroutines} color="var(--purple)" />
              <CompactMetric label={t('health.memory')} value={formatBytes(processHealth.heap_alloc_bytes || processHealth.alloc_bytes)} />
              <StatCard label={t('health.recentErrors')} value={processHealth.recent_error_count} color={processHealth.recent_error_count > 0 ? 'var(--orange)' : 'var(--green)'} />
            </div>
            {processHealth.started_at ? (
              <KeyValue label={t('health.processStartedAt')} value={formatTime(processHealth.started_at)} />
            ) : null}
            {(processHealth.history_count || 0) > 0 ? (
              <KeyValue
                label={t('health.processTrend')}
                value={processHealth.trend_summary || processTrendSummary(processHealth, t)}
                valueColor={processHealth.heap_alloc_delta && processHealth.heap_alloc_delta > 0 ? 'var(--text)' : 'var(--text2)'}
              />
            ) : null}
          </div>
        </Section>
      )}

      {maintenance && (
        <Section title={t('health.maintenance')} icon={<Database size={12} />}>
          <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)' }}>
            <div className="grid grid-cols-4 gap-2">
              <StatCard label={t('health.oldEvents')} value={maintenance.old_low_value_events} color={maintenance.old_low_value_events > 0 ? 'var(--orange)' : 'var(--green)'} />
              <StatCard label={t('health.oldMemory')} value={maintenance.old_low_importance_memory} color={maintenance.old_low_importance_memory > 0 ? 'var(--orange)' : 'var(--green)'} />
              <StatCard label={t('health.oldUsage')} value={maintenance.old_usage_logs || 0} color={(maintenance.old_usage_logs || 0) > 0 ? 'var(--orange)' : 'var(--green)'} />
              <CompactMetric label={t('health.dbSize')} value={formatBytes(maintenance.size_after_bytes || maintenance.size_before_bytes || 0)} />
            </div>
            <KeyValue label={t('health.retention')} value={template(t('health.retentionDays'), { days: String(maintenance.retention_days) })} />
            {(maintenance.deleted_events > 0 || maintenance.deleted_memory > 0 || maintenance.vacuumed) && (
              <KeyValue
                label={t('health.lastMaintenance')}
                value={template(t('health.deletedRows'), { events: String(maintenance.deleted_events), memory: String(maintenance.deleted_memory), usage: String(maintenance.deleted_usage_logs || 0) })}
                valueColor="var(--green)"
              />
            )}
            <div className="flex gap-2">
              <button type="button" className="btn btn-secondary text-xs" onClick={() => { void runMaintenance(false) }}>{t('health.cleanOldData')}</button>
              <button type="button" className="btn btn-secondary text-xs" onClick={() => { void runMaintenance(true) }}>{t('health.cleanAndVacuum')}</button>
            </div>
          </div>
        </Section>
      )}

      <Section title={t('health.lspDiagnostics')} icon={<AlertCircle size={12} />}>
        {lsp ? (
          <div className="grid grid-cols-3 gap-2">
            <StatCard label={t('health.error')} value={lsp.error_count} color={lsp.error_count > 0 ? 'var(--red)' : 'var(--green)'} />
            <StatCard label={t('health.warning')} value={lsp.warning_count} color={lsp.warning_count > 0 ? 'var(--orange)' : 'var(--green)'} />
            <StatCard label={t('health.service')} value={lsp.active_servers} color="var(--accent)" />
          </div>
        ) : (
          <EmptyState text={t('health.noDiagnostics')} />
        )}
      </Section>

      <Section title={t('health.gitStatus')} icon={<GitBranch size={12} />}>
        {git ? (
          <div className="grid grid-cols-3 gap-2">
            <StatCard label={t('health.unstaged')} value={gitDirtyCount(git)} color="var(--orange)" />
            <StatCard label={t('health.staged')} value={gitStagedCount(git)} color="var(--accent)" />
            <StatCard label={t('health.untracked')} value={gitUntrackedCount(git)} color="var(--text2)" />
          </div>
        ) : (
          <EmptyState text={t('health.noGitSummary')} />
        )}
      </Section>

      {stats && (
        <Section title={t('health.sessionStats')} icon={<Activity size={12} />}>
          <div className="grid grid-cols-3 gap-2">
            <StatCard label={t('health.messages')} value={stats.message_count} color="var(--accent)" />
            <StatCard label={t('health.turns')} value={stats.turn_count} color="var(--purple)" />
            <StatCard label="Token" value={stats.tokens_used} color="var(--text2)" />
          </div>
        </Section>
      )}

      <Section title={t('health.cost')} icon={<DollarSign size={12} />}>
        <div className="flex gap-2 text-xs" style={{ color: 'var(--text2)' }}>
          <span>{template(t('health.costSession'), { cost: cost.session.toFixed(4) })}</span>
          <span>/</span>
          <span>{template(t('health.costToday'), { cost: cost.today.toFixed(4) })}</span>
          <span>/</span>
          <span>{template(t('health.costMonth'), { cost: cost.month.toFixed(4) })}</span>
        </div>
      </Section>

      {vision && <VisionPanel vision={vision} modelRuntime={modelRuntime} />}
      {desktop && <DesktopPanel desktop={desktop} />}

      <ReleaseChecklistPanel
        runs={releaseRuns}
        preflight={releasePreflight}
        runningId={releaseRunning}
        onRunAll={() => runReleaseChecks()}
        onRunOne={(id) => runReleaseChecks([id])}
      />

      {data?.diagnostics && data.diagnostics.length > 0 && (
        <Section title={template(t('health.pendingIssues'), { count: String(data.diagnostics.length) })} icon={<AlertTriangle size={12} />}>
          <div className="space-y-1">
            {data.diagnostics.slice(0, 5).map((d, i) => (
              <div key={i} className="flex items-start gap-1.5 py-1" style={{ borderBottom: '1px solid var(--border)' }}>
                {d.severity === 'error'
                  ? <AlertCircle size={10} style={{ color: 'var(--red)', marginTop: 1 }} />
                  : <AlertTriangle size={10} style={{ color: 'var(--orange)', marginTop: 1 }} />
                }
                <div className="flex-1 min-w-0">
                  <div className="truncate" style={{ color: 'var(--text)', fontSize: '11px' }}>{d.message}</div>
                  <div style={{ color: 'var(--text2)', fontSize: '10px' }}>{d.file}:{d.line}</div>
                </div>
              </div>
            ))}
          </div>
        </Section>
      )}
    </div>
  )
}

function formatTime(value: number) {
  if (!value) return '—'
  return new Date(value * 1000).toLocaleString()
}

function formatDuration(seconds: number) {
  if (!Number.isFinite(seconds) || seconds <= 0) return '<1m'
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${minutes}m`
  return `${Math.max(1, minutes)}m`
}

function formatBytes(bytes: number) {
  if (!Number.isFinite(bytes) || bytes <= 0) return '0 MB'
  const mb = bytes / 1024 / 1024
  if (mb < 1024) return `${mb.toFixed(mb >= 10 ? 0 : 1)} MB`
  return `${(mb / 1024).toFixed(1)} GB`
}

function formatPercent(value?: number) {
  if (!Number.isFinite(value || 0) || !value || value <= 0) return '0%'
  return `${Math.round(value * 100)}%`
}

function formatCompactNumber(value: number) {
  if (!Number.isFinite(value) || value <= 0) return '0'
  if (value >= 1000000) return `${(value / 1000000).toFixed(value >= 10000000 ? 0 : 1)}M`
  if (value >= 1000) return `${(value / 1000).toFixed(value >= 10000 ? 0 : 1)}K`
  return String(value)
}

function workspaceStateColor(status: string) {
  switch (status) {
    case 'same':
      return 'var(--green)'
    case 'changed':
    case 'unknown_current':
      return 'var(--orange)'
    default:
      return 'var(--text2)'
  }
}

function workspaceStateLabel(status: string, translate: ReturnType<typeof useTranslation>['t']) {
  switch (status) {
    case 'same':
      return translate('health.workspaceGate.same')
    case 'changed':
      return translate('health.workspaceGate.changed')
    case 'unknown_current':
      return translate('health.workspaceGate.unknown_current')
    case 'unavailable':
      return translate('health.workspaceGate.unavailable')
    case 'unknown':
      return translate('health.workspaceGate.unknown')
    default:
      return status
  }
}

function processTrendSummary(processHealth: ProcessHealthSummary, translate: ReturnType<typeof useTranslation>['t']) {
  return template(translate('health.processTrendFallback'), {
    samples: String(processHealth.history_count || 0),
    goroutines: formatSignedNumber(processHealth.goroutine_delta || 0),
    heap: formatSignedBytes(processHealth.heap_alloc_delta || 0),
  })
}

function formatSignedNumber(value: number) {
  if (!Number.isFinite(value) || value === 0) return '0'
  return value > 0 ? `+${value}` : String(value)
}

function formatSignedBytes(value: number) {
  if (!Number.isFinite(value) || value === 0) return '0 MB'
  return `${value > 0 ? '+' : '-'}${formatBytes(Math.abs(value))}`
}

function providerEnvSummary(env: LocalEnvironmentSummary) {
  const current = env.provider_envs.find((item) => item.current)
  if (current) return `${current.env_var}: ${current.loaded ? 'OK' : 'missing'}`
  const loaded = env.provider_envs.filter((item) => item.loaded).length
  return `${loaded}/${env.provider_envs.length}`
}
