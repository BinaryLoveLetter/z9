import { useMemo } from 'react'
import { Activity, AlertCircle, AlertTriangle, DollarSign, GitBranch } from 'lucide-react'
import Skeleton from '../common/Skeleton'
import ReleaseChecklistPanel from './release/ReleaseChecklistPanel'
import DesktopPanel from './DesktopStatus'
import HealthOverview from './HealthOverview'
import VisionPanel from './VisionStatus'
import { EmptyState, Section, StatCard } from './healthCommon'
import { useHealthStatus } from './useHealthStatus'
import { buildHealthSummary, buildReleaseSummary, gitDirtyCount, gitStagedCount, gitUntrackedCount } from './healthUtils'

export default function HealthTab() {
  const {
    data,
    loading,
    cost,
    releaseRuns,
    releaseRunning,
    runReleaseChecks,
  } = useHealthStatus()

  const lsp = data?.lsp
  const git = data?.git
  const stats = data?.session_stats
  const modelRuntime = data?.model_runtime
  const vision = data?.vision
  const desktop = data?.desktop
  const releaseSummary = useMemo(() => buildReleaseSummary(releaseRuns), [releaseRuns])
  const healthSummary = useMemo(() => buildHealthSummary(data, releaseSummary), [data, releaseSummary])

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

      <Section title="LSP 诊断" icon={<AlertCircle size={12} />}>
        {lsp ? (
          <div className="grid grid-cols-3 gap-2">
            <StatCard label="错误" value={lsp.error_count} color={lsp.error_count > 0 ? 'var(--red)' : 'var(--green)'} />
            <StatCard label="警告" value={lsp.warning_count} color={lsp.warning_count > 0 ? 'var(--orange)' : 'var(--green)'} />
            <StatCard label="服务" value={lsp.active_servers} color="var(--accent)" />
          </div>
        ) : (
          <EmptyState text="暂无诊断数据" />
        )}
      </Section>

      <Section title="Git 状态" icon={<GitBranch size={12} />}>
        {git ? (
          <div className="grid grid-cols-3 gap-2">
            <StatCard label="未暂存" value={gitDirtyCount(git)} color="var(--orange)" />
            <StatCard label="已暂存" value={gitStagedCount(git)} color="var(--accent)" />
            <StatCard label="未跟踪" value={gitUntrackedCount(git)} color="var(--text2)" />
          </div>
        ) : (
          <EmptyState text="暂无 Git 变更概览" />
        )}
      </Section>

      {stats && (
        <Section title="会话统计" icon={<Activity size={12} />}>
          <div className="grid grid-cols-3 gap-2">
            <StatCard label="消息" value={stats.message_count} color="var(--accent)" />
            <StatCard label="轮次" value={stats.turn_count} color="var(--purple)" />
            <StatCard label="Token" value={stats.tokens_used} color="var(--text2)" />
          </div>
        </Section>
      )}

      <Section title="费用" icon={<DollarSign size={12} />}>
        <div className="flex gap-2 text-xs" style={{ color: 'var(--text2)' }}>
          <span>会话 ${cost.session.toFixed(4)}</span>
          <span>/</span>
          <span>今日 ${cost.today.toFixed(4)}</span>
          <span>/</span>
          <span>本月 ${cost.month.toFixed(4)}</span>
        </div>
      </Section>

      {vision && <VisionPanel vision={vision} modelRuntime={modelRuntime} />}
      {desktop && <DesktopPanel desktop={desktop} />}

      <ReleaseChecklistPanel
        runs={releaseRuns}
        runningId={releaseRunning}
        onRunAll={() => runReleaseChecks()}
        onRunOne={(id) => runReleaseChecks([id])}
      />

      {data?.diagnostics && data.diagnostics.length > 0 && (
        <Section title={`待处理问题 (${data.diagnostics.length})`} icon={<AlertTriangle size={12} />}>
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
