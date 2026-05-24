import { useCallback, useEffect, useMemo, useState } from 'react'
import { Activity, AlertCircle, AlertTriangle, Camera, DollarSign, Eye, GitBranch, Loader2, Monitor, RefreshCw } from 'lucide-react'
import { api } from '../../services/api'
import { useSessionStore } from '../../store/sessionStore'
import Skeleton from '../common/Skeleton'
import ReleaseChecklistPanel from './release/ReleaseChecklistPanel'
import type { ReleaseChecklistResponse, ReleaseRun } from '../../types/release'

interface HealthData {
  lsp?: { error_count: number; warning_count: number; active_servers: number }
  git?: { branch: string; dirty?: number; staged?: number; untracked?: number; dirty_files?: number; staged_files?: number; untracked_files?: number }
  session_stats?: { message_count: number; turn_count: number; tokens_used: number }
  model_runtime?: ModelRuntimeStatus
  vision?: VisionStatus
  desktop?: DesktopStatus
  diagnostics?: Array<{ file: string; line: number; column: number; severity: string; message: string }>
}

interface ModelRuntimeStatus {
  model_id?: string
  provider?: string
  supports_attachments?: boolean
}

interface VisionStatus {
  enabled: boolean
  mode: string
  provider?: string
  model?: string
  native_vision: boolean
  adapter_vision: boolean
  local_fallback: boolean
  supports_images: boolean
  status: string
}

interface DesktopStatus {
  available: boolean
  platform: string
  read_only: boolean
  can_input_actions: boolean
  requires_approval: boolean
  can_list_windows: boolean
  can_active_window: boolean
  can_screenshot: boolean
  can_analyze: boolean
  actions?: string[]
  denied_processes?: string[]
  status: string
  error?: string
}

interface VisionAnalyzeResponse {
  ok: boolean
  content?: string
  vision?: {
    mode: string
    summary: string
    confidence?: string
    text_seen?: string[]
    ui_elements?: string[]
    layout_issues?: string[]
    risk_flags?: string[]
    suggested_actions?: string[]
  }
}

const RELEASE_POLL_MS = 1500

export default function HealthTab() {
  const [data, setData] = useState<HealthData | null>(null)
  const [loading, setLoading] = useState(false)
  const [cost, setCost] = useState({ session: 0, today: 0, month: 0 })
  const [releaseRuns, setReleaseRuns] = useState<ReleaseRun[]>([])
  const [releaseRunning, setReleaseRunning] = useState('')
  const sid = useSessionStore((s) => s.currentSessionId) || ''

  const loadHealth = useCallback(async () => {
    setLoading(true)
    try {
      const [status, release, usage] = await Promise.all([
        api.get<HealthData>('/status').catch(() => null),
        api.get<ReleaseChecklistResponse>('/release/checklist').catch(() => null),
        sid
          ? api.get<{ session_cost: number; today_cost: number; month_cost: number }>(`/usage?session_id=${sid}`).catch(() => null)
          : Promise.resolve(null),
      ])
      if (status) setData(status)
      if (release) setReleaseRuns(release.checklist?.runs || [])
      if (usage) setCost({ session: usage.session_cost || 0, today: usage.today_cost || 0, month: usage.month_cost || 0 })
    } finally {
      setLoading(false)
    }
  }, [sid])

  useEffect(() => {
    const timer = setTimeout(() => { void loadHealth() }, 0)
    return () => clearTimeout(timer)
  }, [loadHealth])

  useEffect(() => {
    const refresh = () => { void loadHealth() }
    window.addEventListener('alaric-refresh-health', refresh)
    return () => window.removeEventListener('alaric-refresh-health', refresh)
  }, [loadHealth])

  const pollReleaseJob = async (jobId: string) => {
    let active = true
    while (active) {
      await new Promise((resolve) => setTimeout(resolve, RELEASE_POLL_MS))
      const result = await api.get<ReleaseChecklistResponse>(`/release/checklist?job_id=${encodeURIComponent(jobId)}`)
      const nextRuns = result.checklist?.runs || []
      if (nextRuns.length > 0) setReleaseRuns(nextRuns)
      if (result.status !== 'running') {
        active = false
      }
    }
  }

  const runReleaseChecks = async (ids?: string[]) => {
    const runningLabel = ids?.length === 1 ? ids[0] : 'all'
    setReleaseRunning(runningLabel)
    try {
      const payload = ids ? { ids } : { ids: releaseRuns.map((r) => r.definition.id), async: true }
      const result = await api.post<ReleaseChecklistResponse>('/release/checklist', payload)
      const nextRuns = result.checklist?.runs || []
      if (ids?.length === 1) {
        const id = ids[0]
        const next = nextRuns.find((run) => run.definition.id === id)
        if (next) {
          setReleaseRuns((prev) => prev.map((run) => run.definition.id === id ? next : run))
        }
      } else {
        if (nextRuns.length > 0) setReleaseRuns(nextRuns)
        if (result.job_id) {
          await pollReleaseJob(result.job_id)
        }
      }
    } catch {
      // ignore
    } finally {
      setReleaseRunning('')
    }
  }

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

function HealthOverview({
  summary,
  cost,
  lsp,
  git,
  stats,
  release,
}: {
  summary: HealthSummary
  cost: { session: number; today: number; month: number }
  lsp?: HealthData['lsp']
  git?: HealthData['git']
  stats?: HealthData['session_stats']
  release: ReleaseSummary
}) {
  return (
    <div className="rounded-lg p-3 space-y-3" style={{ background: 'var(--bg3)' }}>
      <div className="flex items-center gap-3">
        <div className="text-2xl font-bold" style={{ color: summary.color, fontFamily: 'var(--font-mono)' }}>
          {summary.grade}
        </div>
        <div className="min-w-0 flex-1">
          <div className="font-medium" style={{ color: 'var(--text)' }}>系统健康概览</div>
          <div className="mt-0.5" style={{ color: 'var(--text2)' }}>
            {summary.score}/100 · {summary.label}
          </div>
        </div>
        <button
          type="button"
          onClick={() => window.dispatchEvent(new CustomEvent('alaric-refresh-health'))}
          className="p-1 rounded transition-opacity hover:opacity-80"
          style={{ color: 'var(--text2)' }}
          title="刷新健康状态"
        >
          <RefreshCw size={13} />
        </button>
      </div>

      <div className="grid grid-cols-4 gap-1.5">
        <CompactMetric label="LSP" value={lsp ? `${lsp.error_count} / ${lsp.warning_count}` : '—'} />
        <CompactMetric label="Git" value={git ? `${gitDirtyCount(git)} dirty` : '—'} />
        <CompactMetric label="会话" value={stats ? `${stats.turn_count} turns` : '—'} />
        <CompactMetric label="发布" value={release.overall} />
      </div>

      <div className="space-y-1 rounded p-2" style={{ background: 'var(--bg)' }}>
        {summary.signals.map((item) => (
          <div key={item.label} className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text2)' }}>{item.label}</span>
            <span style={{ color: item.color }}>{item.value}</span>
          </div>
        ))}
      </div>

      <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg)' }}>
        <div style={{ color: 'var(--text)' }}>{summary.nextStep}</div>
        <div style={{ color: 'var(--text2)', fontSize: 11 }}>
          会话 ${cost.session.toFixed(4)} / 今日 ${cost.today.toFixed(4)} / 本月 ${cost.month.toFixed(4)}
        </div>
      </div>
    </div>
  )
}

function Section({ title, icon, children }: { title: string; icon: React.ReactNode; children: React.ReactNode }) {
  return (
    <div>
      <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
        {icon}
        {title}
      </div>
      {children}
    </div>
  )
}

function StatCard({ label, value, color }: { label: string; value: number; color: string }) {
  return (
    <div className="rounded p-2 text-center" style={{ background: 'var(--bg3)' }}>
      <div className="text-lg font-bold" style={{ color }}>{value}</div>
      <div style={{ color: 'var(--text2)', fontSize: '10px' }}>{label}</div>
    </div>
  )
}

function CompactMetric({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded p-2" style={{ background: 'var(--bg)' }}>
      <div style={{ color: 'var(--text2)', fontSize: 10 }}>{label}</div>
      <div className="truncate mt-0.5" style={{ color: 'var(--text)' }}>{value}</div>
    </div>
  )
}

function EmptyState({ text }: { text: string }) {
  return <div style={{ color: 'var(--text2)' }}>{text}</div>
}

function buildHealthSummary(data: HealthData | null, release: ReleaseSummary): HealthSummary {
  const lspErrors = data?.lsp?.error_count || 0
  const lspWarnings = data?.lsp?.warning_count || 0
  const gitDirty = gitDirtyCount(data?.git)
  const releasePenalty = release.failed > 0 ? 12 : release.pending > 0 ? 4 : 0
  const score = Math.max(0, 100 - lspErrors * 15 - lspWarnings * 3 - gitDirty * 5 - releasePenalty)
  const grade = score >= 90 ? 'A' : score >= 70 ? 'B' : score >= 50 ? 'C' : 'D'
  const color = grade === 'A' ? 'var(--green)' : grade === 'B' ? 'var(--accent)' : grade === 'C' ? 'var(--orange)' : 'var(--red)'
  const label = grade === 'A' ? '状态良好' : grade === 'B' ? '可用但有待整理' : grade === 'C' ? '需要关注' : '存在明显风险'

  const signals = [
    { label: 'LSP 错误', value: `${lspErrors}`, color: lspErrors > 0 ? 'var(--red)' : 'var(--green)' },
    { label: 'LSP 警告', value: `${lspWarnings}`, color: lspWarnings > 0 ? 'var(--orange)' : 'var(--green)' },
    { label: 'Git 变更', value: `${gitDirty}`, color: gitDirty > 0 ? 'var(--orange)' : 'var(--green)' },
    { label: '发布检查', value: release.overall, color: release.failed > 0 ? 'var(--red)' : 'var(--text2)' },
  ]

  const nextStep = buildNextStep(data, release)

  return { score, grade, color, label, signals, nextStep }
}

function buildNextStep(data: HealthData | null, release: ReleaseSummary): string {
  if (release.failed > 0) return '先处理失败的发布检查，再回看变更和诊断。'
  if ((data?.lsp?.error_count || 0) > 0) return '先修复 LSP 错误，再检查相关文件的变更是否闭环。'
  if (gitDirtyCount(data?.git) > 0) return '当前还有未提交变更，建议先检查 diff 再决定是否采纳。'
  if (release.pending > 0) return '还有未运行的发布检查，建议先补齐验证再看最终结论。'
  if (data?.vision?.enabled && !data.vision.supports_images) return '视觉能力未完全接通，建议确认图片输入或适配器配置。'
  if (data?.desktop && !data.desktop.available) return '桌面能力未就绪，若需要桌面操作先确认平台与权限。'
  return '当前状态稳定，可以继续做最终人工复核。'
}

interface HealthSummary {
  score: number
  grade: string
  color: string
  label: string
  signals: Array<{ label: string; value: string; color: string }>
  nextStep: string
}

interface ReleaseSummary {
  total: number
  pending: number
  running: number
  passed: number
  failed: number
  skipped: number
  overall: string
}

function buildReleaseSummary(runs: ReleaseRun[]): ReleaseSummary {
  const summary = runs.reduce<ReleaseSummary>((acc, run) => {
    acc.total += 1
    acc[run.status] += 1
    return acc
  }, { total: 0, pending: 0, running: 0, passed: 0, failed: 0, skipped: 0, overall: '暂无' })
  summary.overall = summary.total === 0
    ? '暂无'
    : summary.failed > 0
      ? '失败'
      : summary.running > 0
        ? '进行中'
        : summary.pending > 0
          ? '待运行'
        : summary.skipped > 0
          ? '部分跳过'
          : '全部通过'
  return summary
}

function gitDirtyCount(git?: HealthData['git']): number {
  return git?.dirty ?? git?.dirty_files ?? 0
}

function gitStagedCount(git?: HealthData['git']): number {
  return git?.staged ?? git?.staged_files ?? 0
}

function gitUntrackedCount(git?: HealthData['git']): number {
  return git?.untracked ?? git?.untracked_files ?? 0
}

function VisionPanel({ vision, modelRuntime }: { vision: VisionStatus; modelRuntime?: ModelRuntimeStatus }) {
  const [url, setURL] = useState('')
  const [prompt, setPrompt] = useState('检查页面可见状态、布局问题、文本溢出和空白区域。')
  const [running, setRunning] = useState(false)
  const [result, setResult] = useState<VisionAnalyzeResponse | null>(null)
  const [error, setError] = useState('')
  const active = vision.enabled && (vision.native_vision || vision.adapter_vision || vision.supports_images)
  const modeLabel = vision.adapter_vision ? 'adapter' : vision.native_vision ? 'native' : vision.local_fallback ? 'fallback' : vision.mode || 'unknown'
  const color = active ? 'var(--green)' : vision.local_fallback ? 'var(--orange)' : 'var(--text2)'
  const target = [vision.provider, vision.model].filter(Boolean).join(' / ') || '未配置'
  const chatModel = [modelRuntime?.provider, modelRuntime?.model_id].filter(Boolean).join(' / ') || 'unknown'
  const nativeImageLabel = modelRuntime?.supports_attachments ? '支持图片输入' : '仅文本模型'
  const nativeImageColor = modelRuntime?.supports_attachments ? 'var(--green)' : 'var(--orange)'
  const canRun = url.trim().length > 0 && !running

  const analyze = async () => {
    const targetURL = url.trim()
    if (!targetURL) return
    setRunning(true)
    setError('')
    setResult(null)
    try {
      const response = await api.post<VisionAnalyzeResponse>('/vision/analyze', {
        url: targetURL,
        prompt,
        detail: vision.adapter_vision ? 'high' : 'auto',
      })
      setResult(response)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'vision analyze failed')
    } finally {
      setRunning(false)
    }
  }

  return (
    <Section title="Vision" icon={<Eye size={12} />}>
      <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg3)' }}>
        <KeyValue label="模式" value={modeLabel} valueColor={color} />
        <KeyValue label="提供方" value={target} />
        <KeyValue label="聊天图片" value={nativeImageLabel} valueColor={nativeImageColor} />
        <div style={{ color: 'var(--text2)', fontSize: 11 }}>{vision.status || 'vision status unavailable'}</div>
        <div className="pt-1 space-y-1">
          <input
            value={url}
            onChange={(e) => setURL(e.target.value)}
            placeholder="https://example.com"
            className="w-full px-2 py-1.5 rounded text-xs border-none outline-none"
            style={{ background: 'var(--bg)', color: 'var(--text)' }}
          />
          <div className="flex gap-1.5">
            <input
              value={prompt}
              onChange={(e) => setPrompt(e.target.value)}
              className="flex-1 px-2 py-1.5 rounded text-xs border-none outline-none"
              style={{ background: 'var(--bg)', color: 'var(--text)' }}
            />
            <button
              type="button"
              onClick={analyze}
              disabled={!canRun}
              title="分析截图"
              className="p-1.5 rounded transition-opacity disabled:opacity-40"
              style={{ background: 'var(--accent)', color: '#fff' }}
            >
              {running ? <Loader2 size={13} className="animate-spin" /> : <Camera size={13} />}
            </button>
          </div>
        </div>
        {error && <div style={{ color: 'var(--red)', fontSize: '11px' }}>{error}</div>}
        {result?.vision && (
          <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg)' }}>
            <KeyValue label="结果模式" value={result.vision.mode} />
            <div style={{ color: 'var(--text)', fontSize: '11px', whiteSpace: 'pre-wrap' }}>{result.vision.summary || result.content}</div>
            {result.vision.risk_flags && result.vision.risk_flags.length > 0 && (
              <div style={{ color: 'var(--orange)', fontSize: '11px' }}>{result.vision.risk_flags.join('、')}</div>
            )}
          </div>
        )}
      </div>
    </Section>
  )
}

function DesktopPanel({ desktop }: { desktop: DesktopStatus }) {
  const active = desktop.available && desktop.can_input_actions
  const color = active ? 'var(--green)' : 'var(--orange)'
  const mode = active ? (desktop.requires_approval ? '可交互 / 需审批' : '可交互') : '仅观测'
  const actions = desktop.actions && desktop.actions.length > 0 ? desktop.actions.join('、') : '无'
  const policy = desktop.denied_processes && desktop.denied_processes.length > 0
    ? `${desktop.denied_processes.length} 个拦截规则`
    : '默认策略'

  return (
    <Section title="Desktop" icon={<Monitor size={12} />}>
      <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg3)' }}>
        <KeyValue label="模式" value={mode} valueColor={color} />
        <KeyValue label="平台" value={desktop.platform || 'unknown'} />
        <KeyValue label="动作" value={actions} />
        <KeyValue label="策略" value={policy} />
        <div style={{ color: desktop.error ? 'var(--red)' : 'var(--text2)', fontSize: 11 }}>
          {desktop.error || desktop.status || 'desktop status unavailable'}
        </div>
      </div>
    </Section>
  )
}

function KeyValue({ label, value, valueColor = 'var(--text)' }: { label: string; value: string; valueColor?: string }) {
  return (
    <div className="flex items-center justify-between gap-2">
      <span style={{ color: 'var(--text2)' }}>{label}</span>
      <span className="truncate text-right" style={{ color: valueColor, fontFamily: 'var(--font-mono)', fontSize: 11, maxWidth: 180 }}>
        {value}
      </span>
    </div>
  )
}
