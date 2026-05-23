import { useState, useEffect } from 'react'
import { Activity, AlertTriangle, AlertCircle, GitBranch, DollarSign, Eye, Camera, Loader2, Monitor } from 'lucide-react'
import { api } from '../../services/api'
import { useSessionStore } from '../../store/sessionStore'
import Skeleton from '../common/Skeleton'
import ReleaseChecklistPanel from './release/ReleaseChecklistPanel'
import type { ReleaseChecklistResponse, ReleaseRun } from '../../types/release'

interface HealthData {
  lsp?: { error_count: number; warning_count: number; active_servers: number }
  git?: { branch: string; dirty: number; staged: number; untracked: number }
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
    } catch { /* ignore */ }
    finally { setReleaseRunning('') }
  }

  if (loading) return <div className="p-2"><Skeleton lines={4} /></div>

  const lsp = data?.lsp
  const git = data?.git
  const stats = data?.session_stats
  const modelRuntime = data?.model_runtime
  const vision = data?.vision
  const desktop = data?.desktop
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
      <div className="flex items-center gap-3 p-3 rounded-lg" style={{ background: 'var(--bg3)' }}>
        <div className="text-2xl font-bold" style={{ color: gradeColor, fontFamily: 'var(--font-mono)' }}>
          {grade}
        </div>
        <div className="flex-1">
          <div className="font-medium" style={{ color: 'var(--text)' }}>代码健康分</div>
          <div className="mt-0.5" style={{ color: 'var(--text2)' }}>
            {healthScore}/100
            {healthScore >= 90 ? ' / 优秀' : healthScore >= 70 ? ' / 良好' : healthScore >= 50 ? ' / 一般' : ' / 需要关注'}
          </div>
        </div>
      </div>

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

      <div>
        <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
          <GitBranch size={12} />
          Git 状态
        </div>
        {git ? (
          <div className="grid grid-cols-3 gap-2">
            <KVBadge label="未暂存" value={git.dirty} color="var(--orange)" />
            <KVBadge label="已暂存" value={git.staged} color="var(--accent)" />
            <KVBadge label="未跟踪" value={git.untracked} color="var(--text2)" />
          </div>
        ) : (
          <div style={{ color: 'var(--text2)' }}>无变更</div>
        )}
      </div>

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

      <div>
        <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
          <DollarSign size={12} />
          费用
        </div>
        <div className="flex gap-2 text-xs" style={{ color: 'var(--text2)' }}>
          <span>会话 ${cost.session.toFixed(4)}</span>
          <span>/</span>
          <span>今日 ${cost.today.toFixed(4)}</span>
          <span>/</span>
          <span>本月 ${cost.month.toFixed(4)}</span>
        </div>
      </div>

      {vision && <VisionPanel vision={vision} modelRuntime={modelRuntime} />}

      {desktop && <DesktopPanel desktop={desktop} />}

      <ReleaseChecklistPanel
        runs={releaseRuns}
        runningId={releaseRunning}
        onRunAll={() => runReleaseChecks()}
        onRunOne={(id) => runReleaseChecks([id])}
      />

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

function KVBadge({ label, value, color }: { label: string; value: number; color: string }) {
  return (
    <div className="rounded p-2 text-center" style={{ background: 'var(--bg3)' }}>
      <div className="text-lg font-bold" style={{ color }}>{value}</div>
      <div style={{ color: 'var(--text2)', fontSize: '10px' }}>{label}</div>
    </div>
  )
}

function DesktopPanel({ desktop }: { desktop: DesktopStatus }) {
  const active = desktop.available && desktop.can_input_actions
  const color = active ? 'var(--green)' : 'var(--orange)'
  const mode = active ? (desktop.requires_approval ? 'interactive / approval' : 'interactive') : 'observation'
  const actions = desktop.actions && desktop.actions.length > 0 ? desktop.actions.join(', ') : 'none'
  const policy = desktop.denied_processes && desktop.denied_processes.length > 0
    ? `${desktop.denied_processes.length} blocked patterns`
    : 'default policy'

  return (
    <div>
      <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
        <Monitor size={12} />
        Desktop
      </div>
      <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg3)' }}>
        <div className="flex items-center justify-between gap-2">
          <span style={{ color: 'var(--text2)' }}>Mode</span>
          <span style={{ color, fontFamily: 'var(--font-mono)', fontSize: '11px' }}>{mode}</span>
        </div>
        <div className="flex items-center justify-between gap-2">
          <span style={{ color: 'var(--text2)' }}>Platform</span>
          <span style={{ color: 'var(--text)', fontFamily: 'var(--font-mono)', fontSize: '11px' }}>{desktop.platform || 'unknown'}</span>
        </div>
        <div className="flex items-center justify-between gap-2">
          <span style={{ color: 'var(--text2)' }}>Actions</span>
          <span className="truncate text-right" title={actions} style={{ color: 'var(--text)', fontFamily: 'var(--font-mono)', fontSize: '11px', maxWidth: 180 }}>{actions}</span>
        </div>
        <div className="flex items-center justify-between gap-2">
          <span style={{ color: 'var(--text2)' }}>Policy</span>
          <span style={{ color: 'var(--text2)', fontFamily: 'var(--font-mono)', fontSize: '11px' }}>{policy}</span>
        </div>
        <div style={{ color: desktop.error ? 'var(--red)' : 'var(--text2)', fontSize: '11px' }}>
          {desktop.error || desktop.status || 'desktop status unavailable'}
        </div>
      </div>
    </div>
  )
}

function VisionPanel({ vision, modelRuntime }: { vision: VisionStatus; modelRuntime?: ModelRuntimeStatus }) {
  const [url, setURL] = useState('')
  const [prompt, setPrompt] = useState('Check visible UI state, layout issues, text overflow, and blank areas.')
  const [running, setRunning] = useState(false)
  const [result, setResult] = useState<VisionAnalyzeResponse | null>(null)
  const [error, setError] = useState('')
  const active = vision.enabled && (vision.native_vision || vision.adapter_vision || vision.supports_images)
  const modeLabel = vision.adapter_vision ? 'adapter' : vision.native_vision ? 'native' : vision.local_fallback ? 'fallback' : vision.mode || 'unknown'
  const color = active ? 'var(--green)' : vision.local_fallback ? 'var(--orange)' : 'var(--text2)'
  const target = [vision.provider, vision.model].filter(Boolean).join(' / ') || 'not configured'
  const chatModel = [modelRuntime?.provider, modelRuntime?.model_id].filter(Boolean).join(' / ') || 'unknown'
  const nativeImageLabel = modelRuntime?.supports_attachments ? 'native image input ready' : 'text-only chat model'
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
    <div>
      <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
        <Eye size={12} />
        Vision
      </div>
      <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg3)' }}>
        <div className="flex items-center justify-between gap-2">
          <span style={{ color: 'var(--text2)' }}>Mode</span>
          <span style={{ color, fontFamily: 'var(--font-mono)', fontSize: '11px' }}>{modeLabel}</span>
        </div>
        <div className="flex items-center justify-between gap-2">
          <span style={{ color: 'var(--text2)' }}>Provider</span>
          <span className="truncate text-right" style={{ color: 'var(--text)', fontFamily: 'var(--font-mono)', fontSize: '11px', maxWidth: 180 }}>{target}</span>
        </div>
        <div className="flex items-center justify-between gap-2">
          <span style={{ color: 'var(--text2)' }}>Chat images</span>
          <span className="truncate text-right" title={chatModel} style={{ color: nativeImageColor, fontFamily: 'var(--font-mono)', fontSize: '11px', maxWidth: 180 }}>{nativeImageLabel}</span>
        </div>
        <div style={{ color: 'var(--text2)', fontSize: '11px' }}>{vision.status || 'vision status unavailable'}</div>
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
              title="Analyze screenshot"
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
            <div className="flex items-center justify-between gap-2">
              <span style={{ color: 'var(--text2)' }}>Result</span>
              <span style={{ color: 'var(--text2)', fontFamily: 'var(--font-mono)', fontSize: '10px' }}>{result.vision.mode}</span>
            </div>
            <div style={{ color: 'var(--text)', fontSize: '11px', whiteSpace: 'pre-wrap' }}>{result.vision.summary || result.content}</div>
            {result.vision.risk_flags && result.vision.risk_flags.length > 0 && (
              <div style={{ color: 'var(--orange)', fontSize: '11px' }}>{result.vision.risk_flags.join(', ')}</div>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
