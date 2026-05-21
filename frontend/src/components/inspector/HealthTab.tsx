import { useState, useEffect } from 'react'
import { Activity, AlertTriangle, AlertCircle, GitBranch, DollarSign, Rocket, Play, CheckCircle, XCircle, Clock } from 'lucide-react'
import { api } from '../../services/api'
import { useSessionStore } from '../../store/sessionStore'
import Skeleton from '../common/Skeleton'

interface HealthData {
  lsp?: { error_count: number; warning_count: number; active_servers: number }
  git?: { branch: string; dirty: number; staged: number; untracked: number }
  session_stats?: { message_count: number; turn_count: number; tokens_used: number }
  diagnostics?: Array<{ file: string; line: number; column: number; severity: string; message: string }>
}

type ReleaseStatus = 'pending' | 'running' | 'passed' | 'failed' | 'skipped'

interface ReleaseRun {
  definition: {
    id: string
    title: string
    kind: string
    command?: string
    description: string
    required: boolean
  }
  status: ReleaseStatus
  duration: number
  summary?: string
}

interface ReleaseChecklistResponse {
  checklist: { runs: ReleaseRun[] }
  counts?: Partial<Record<ReleaseStatus, number>>
}

export default function HealthTab() {
  const [data, setData] = useState<HealthData | null>(null)
  const [loading, setLoading] = useState(false)
  const [cost, setCost] = useState({ session: 0, today: 0, month: 0 })
  const [releaseRuns, setReleaseRuns] = useState<ReleaseRun[]>([])
  const [releaseRunning, setReleaseRunning] = useState('')
  const sid = useSessionStore((s) => s.currentSessionId) || ''

  useEffect(() => {
    const timer = setTimeout(() => {
      setLoading(true)
      api.get<HealthData>('/status').then(setData).catch(() => {}).finally(() => setLoading(false))
      if (sid) {
        api.get<{ session_cost: number; today_cost: number; month_cost: number }>(`/usage?session_id=${sid}`)
          .then((usage) => setCost({ session: usage.session_cost || 0, today: usage.today_cost || 0, month: usage.month_cost || 0 }))
          .catch(() => {})
      }
      api.get<ReleaseChecklistResponse>('/release/checklist')
        .then((release) => setReleaseRuns(release.checklist?.runs || []))
        .catch(() => {})
    }, 0)
    return () => clearTimeout(timer)
  }, [sid])

  const runReleaseChecks = async (ids?: string[]) => {
    const runningLabel = ids?.length === 1 ? ids[0] : 'all'
    setReleaseRunning(runningLabel)
    try {
      const result = await api.post<ReleaseChecklistResponse>('/release/checklist', ids ? { ids } : { ids: releaseRuns.map((r) => r.definition.id) })
      const nextRuns = result.checklist?.runs || []
      if (ids?.length === 1) {
        const id = ids[0]
        const next = nextRuns.find((run) => run.definition.id === id)
        if (next) {
          setReleaseRuns((prev) => prev.map((run) => run.definition.id === id ? next : run))
        }
      } else {
        setReleaseRuns(nextRuns)
      }
    } catch { /* ignore */ }
    finally { setReleaseRunning('') }
  }

  if (loading) return <div className="p-2"><Skeleton lines={4} /></div>

  const lsp = data?.lsp
  const git = data?.git
  const stats = data?.session_stats
  const healthScore = !data ? 0 : Math.max(0, 100
    - ((lsp?.error_count || 0) * 15)
    - ((lsp?.warning_count || 0) * 3)
    - ((git?.dirty || 0) * 5)
  )

  let grade: string; let gradeColor: string
  if (healthScore >= 90) { grade = 'A'; gradeColor = 'var(--green)' }
  else if (healthScore >= 70) { grade = 'B'; gradeColor = 'var(--accent)' }
  else if (healthScore >= 50) { grade = 'C'; gradeColor = 'var(--orange)' }
  else { grade = 'D'; gradeColor = 'var(--red)' }

  return (
    <div className="p-2 space-y-3 text-xs">
      {/* Health Score */}
      <div className="flex items-center gap-3 p-3 rounded-lg" style={{ background: 'var(--bg3)' }}>
        <div className="text-2xl font-bold" style={{ color: gradeColor, fontFamily: 'var(--font-mono)' }}>
          {grade}
        </div>
        <div className="flex-1">
          <div className="font-medium" style={{ color: 'var(--text)' }}>代码健康分</div>
          <div className="mt-0.5" style={{ color: 'var(--text2)' }}>
            {healthScore}/100
            {healthScore >= 90 ? ' — 优秀' : healthScore >= 70 ? ' — 良好' : healthScore >= 50 ? ' — 一般' : ' — 需要关注'}
          </div>
        </div>
      </div>

      {/* LSP */}
      <div>
        <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
          <AlertCircle size={12} />
          LSP 诊断
        </div>
        {lsp ? (
          <div className="grid grid-cols-3 gap-2">
            <div className="rounded p-2 text-center" style={{ background: 'var(--bg3)' }}>
              <div className="text-lg font-bold" style={{ color: lsp.error_count > 0 ? 'var(--red)' : 'var(--green)' }}>
                {lsp.error_count}
              </div>
              <div style={{ color: 'var(--text2)', fontSize: '10px' }}>错误</div>
            </div>
            <div className="rounded p-2 text-center" style={{ background: 'var(--bg3)' }}>
              <div className="text-lg font-bold" style={{ color: lsp.warning_count > 0 ? 'var(--orange)' : 'var(--green)' }}>
                {lsp.warning_count}
              </div>
              <div style={{ color: 'var(--text2)', fontSize: '10px' }}>警告</div>
            </div>
            <div className="rounded p-2 text-center" style={{ background: 'var(--bg3)' }}>
              <div className="text-lg font-bold" style={{ color: 'var(--accent)' }}>
                {lsp.active_servers}
              </div>
              <div style={{ color: 'var(--text2)', fontSize: '10px' }}>LSP 服务</div>
            </div>
          </div>
        ) : (
          <div style={{ color: 'var(--text2)' }}>无诊断数据</div>
        )}
      </div>

      {/* Git */}
      <div>
        <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
          <GitBranch size={12} />
          Git 状态
        </div>
        {git ? (
          <div className="grid grid-cols-3 gap-2">
            <KVBadge label="未暂存" value={git.dirty} color="var(--orange)" />
            <KVBadge label="已暂存" value={git.staged} color="var(--accent)" />
            <KVBadge label="未追踪" value={git.untracked} color="var(--text2)" />
          </div>
        ) : (
          <div style={{ color: 'var(--text2)' }}>无变更</div>
        )}
      </div>

      {/* Session stats */}
      {stats && (
        <div>
          <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
            <Activity size={12} />
            会话统计
          </div>
          <div className="grid grid-cols-3 gap-2">
            <KVBadge label="消息" value={stats.message_count} color="var(--accent)" />
            <KVBadge label="轮次" value={stats.turn_count} color="var(--purple)" />
            <KVBadge label="Token" value={stats.tokens_used} color="var(--text2)" />
          </div>
        </div>
      )}

      {/* Cost */}
      <div>
        <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
          <DollarSign size={12} />
          费用
        </div>
        <div className="flex gap-2 text-xs" style={{ color: 'var(--text2)' }}>
          <span>会话 ${cost.session.toFixed(4)}</span>
          <span>·</span>
          <span>今日 ${cost.today.toFixed(4)}</span>
          <span>·</span>
          <span>本月 ${cost.month.toFixed(4)}</span>
        </div>
      </div>

      {/* Release checklist */}
      <div>
        <div className="flex items-center justify-between mb-1.5">
          <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--text)' }}>
            <Rocket size={12} />
            发布检查
          </div>
          <button
            onClick={() => runReleaseChecks()}
            disabled={releaseRunning !== '' || releaseRuns.length === 0}
            className="flex items-center gap-1 text-xs px-2 py-0.5 rounded"
            style={{ background: releaseRunning ? 'var(--bg3)' : 'var(--accent)', color: releaseRunning ? 'var(--text2)' : '#fff', opacity: releaseRunning ? 0.7 : 1 }}>
            <Play size={10} />{releaseRunning === 'all' ? '运行中' : '全部运行'}
          </button>
        </div>
        {releaseRuns.length === 0 ? (
          <div style={{ color: 'var(--text2)' }}>暂无发布检查清单</div>
        ) : (
          <div className="space-y-1">
            {releaseRuns.map((run) => (
              <ReleaseCheckRow
                key={run.definition.id}
                run={run}
                running={releaseRunning === run.definition.id}
                disabled={releaseRunning !== ''}
                onRun={() => runReleaseChecks([run.definition.id])}
              />
            ))}
          </div>
        )}
      </div>

      {/* Top diagnostics */}
      {data?.diagnostics && data.diagnostics.length > 0 && (
        <div>
          <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
            <AlertTriangle size={12} />
            待处理 ({data.diagnostics.length})
          </div>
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
      )}
    </div>
  )
}

function ReleaseCheckRow({ run, running, disabled, onRun }: { run: ReleaseRun; running: boolean; disabled: boolean; onRun: () => void }) {
  const { color, Icon, label } = releaseStatusMeta(running ? 'running' : run.status)
  return (
    <div className="rounded p-2" style={{ background: 'var(--bg3)' }}>
      <div className="flex items-start gap-2">
        <Icon size={12} style={{ color, marginTop: 2 }} />
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-1.5">
            <span className="font-medium truncate" style={{ color: 'var(--text)' }}>{run.definition.title}</span>
            <span className="text-xs shrink-0" style={{ color, fontSize: 10 }}>{label}</span>
          </div>
          <div className="truncate" style={{ color: 'var(--text2)', fontSize: 10 }}>
            {run.definition.command || run.definition.description}
          </div>
        </div>
        <button
          onClick={onRun}
          disabled={disabled}
          className="px-1.5 py-0.5 rounded text-xs shrink-0"
          style={{ background: 'var(--bg)', color: disabled ? 'var(--text2)' : 'var(--accent)', opacity: disabled ? 0.6 : 1 }}>
          运行
        </button>
      </div>
      {run.summary && (
        <details className="mt-1.5">
          <summary className="cursor-pointer" style={{ color: 'var(--text2)', fontSize: 10 }}>摘要</summary>
          <pre className="mt-1 p-1.5 rounded overflow-x-auto" style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: 120, fontSize: 10 }}>{run.summary}</pre>
        </details>
      )}
    </div>
  )
}

function releaseStatusMeta(status: ReleaseStatus): { color: string; label: string; Icon: typeof Clock } {
  switch (status) {
    case 'passed': return { color: 'var(--green)', label: '通过', Icon: CheckCircle }
    case 'failed': return { color: 'var(--red)', label: '失败', Icon: XCircle }
    case 'running': return { color: 'var(--accent)', label: '运行中', Icon: Clock }
    case 'skipped': return { color: 'var(--text2)', label: '跳过', Icon: Clock }
    default: return { color: 'var(--text2)', label: '待运行', Icon: Clock }
  }
}

function KVBadge({ label, value, color }: { label: string; value: number; color: string }) {
  return (
    <div className="rounded p-2 text-center" style={{ background: 'var(--bg3)' }}>
      <div className="text-lg font-bold" style={{ color }}>{value}</div>
      <div style={{ color: 'var(--text2)', fontSize: '10px' }}>{label}</div>
    </div>
  )
}
