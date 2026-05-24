import { CheckCircle, Clock, Play, Rocket, XCircle } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import type { ReleaseRun, ReleaseStatus } from '../../../types/release'

interface ReleaseChecklistPanelProps {
  runs: ReleaseRun[]
  runningId: string
  onRunAll: () => void
  onRunOne: (id: string) => void
}

export default function ReleaseChecklistPanel({ runs, runningId, onRunAll, onRunOne }: ReleaseChecklistPanelProps) {
  const counts = runs.reduce<Record<ReleaseStatus, number>>((acc, run) => {
    acc[run.status] += 1
    return acc
  }, { pending: 0, running: 0, passed: 0, failed: 0, skipped: 0 })
  const failedRuns = runs.filter((run) => run.status === 'failed')
  const nextStep = releaseNextStep(counts, runningId, runs.length)

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--text)' }}>
          <Rocket size={12} />
          发布检查
        </div>
        <button
          type="button"
          onClick={onRunAll}
          disabled={runningId !== '' || runs.length === 0}
          className="flex items-center gap-1 text-xs px-2 py-0.5 rounded transition-opacity disabled:opacity-60"
          style={{ background: runningId ? 'var(--bg3)' : 'var(--accent)', color: runningId ? 'var(--text2)' : '#fff' }}
        >
          <Play size={10} />{runningId === 'all' ? '运行中' : '全部运行'}
        </button>
      </div>

      <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)' }}>
        <div className="grid grid-cols-4 gap-1.5">
          <CountBadge label="待运行" value={counts.pending} />
          <CountBadge label="通过" value={counts.passed} color="var(--green)" />
          <CountBadge label="失败" value={counts.failed} color="var(--red)" />
          <CountBadge label="跳过" value={counts.skipped} />
        </div>
        <div style={{ color: counts.failed > 0 ? 'var(--orange)' : 'var(--text2)', fontSize: 11 }}>
          {nextStep}
        </div>
      </div>

      {failedRuns.length > 0 && (
        <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg3)' }}>
          <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--red)' }}>
            <XCircle size={12} />
            失败项优先处理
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
          暂无发布检查清单
        </div>
      ) : (
        <div className="space-y-1">
          {runs.map((run) => (
            <ReleaseCheckRow
              key={run.definition.id}
              run={run}
              running={runningId === run.definition.id}
              disabled={runningId !== ''}
              onRun={() => onRunOne(run.definition.id)}
            />
          ))}
        </div>
      )}
    </div>
  )
}

function ReleaseCheckRow({ run, running, disabled, onRun }: { run: ReleaseRun; running: boolean; disabled: boolean; onRun: () => void }) {
  const { color, Icon, label } = releaseStatusMeta(running ? 'running' : run.status)
  const meta = releaseRunMeta(run, running)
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

function releaseNextStep(counts: Record<ReleaseStatus, number>, runningId: string, total: number): string {
  if (runningId) return '检查正在运行，等待结果后再处理失败项。'
  if (total === 0) return '当前没有可运行的发布检查。'
  if (counts.failed > 0) return '先处理失败项，再重新运行对应检查或全量检查。'
  if (counts.pending > 0) return '还有未运行检查，建议先运行全部检查形成完整结论。'
  if (counts.running > 0) return '还有检查未结束，等待结果汇总。'
  if (counts.passed > 0 && counts.skipped === 0) return '全部检查已通过，可以进入最终人工复核。'
  return '存在跳过项，提交前建议确认跳过原因是否可接受。'
}

function releaseRunMeta(run: ReleaseRun, running: boolean): string {
  if (running) return '正在运行...'
  if (run.status === 'pending') return ''
  const parts: string[] = []
  if (run.duration > 0) parts.push(formatDuration(run.duration))
  const finished = formatFinishedAt(run.finished_at)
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

function formatFinishedAt(value?: string): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}

function CountBadge({ label, value, color = 'var(--text2)' }: { label: string; value: number; color?: string }) {
  return (
    <div className="rounded p-1.5 text-center" style={{ background: 'var(--bg)' }}>
      <div className="font-semibold" style={{ color }}>{value}</div>
      <div style={{ color: 'var(--text2)', fontSize: 10 }}>{label}</div>
    </div>
  )
}

function releaseStatusMeta(status: ReleaseStatus): { color: string; label: string; Icon: LucideIcon } {
  switch (status) {
    case 'passed': return { color: 'var(--green)', label: '通过', Icon: CheckCircle }
    case 'failed': return { color: 'var(--red)', label: '失败', Icon: XCircle }
    case 'running': return { color: 'var(--accent)', label: '运行中', Icon: Clock }
    case 'skipped': return { color: 'var(--text2)', label: '跳过', Icon: Clock }
    default: return { color: 'var(--text2)', label: '待运行', Icon: Clock }
  }
}
