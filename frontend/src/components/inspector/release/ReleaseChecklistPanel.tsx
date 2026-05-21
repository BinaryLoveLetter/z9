import { Rocket, Play, CheckCircle, XCircle, Clock } from 'lucide-react'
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

  return (
    <div>
      <div className="flex items-center justify-between mb-1.5">
        <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--text)' }}>
          <Rocket size={12} />
          发布检查
        </div>
        <button
          onClick={onRunAll}
          disabled={runningId !== '' || runs.length === 0}
          className="flex items-center gap-1 text-xs px-2 py-0.5 rounded"
          style={{ background: runningId ? 'var(--bg3)' : 'var(--accent)', color: runningId ? 'var(--text2)' : '#fff', opacity: runningId ? 0.7 : 1 }}>
          <Play size={10} />{runningId === 'all' ? '运行中' : '全部运行'}
        </button>
      </div>

      <div className="flex flex-wrap gap-1.5 mb-2 text-[10px]" style={{ color: 'var(--text2)' }}>
        <CountBadge label="待运行" value={counts.pending} />
        <CountBadge label="通过" value={counts.passed} color="var(--green)" />
        <CountBadge label="失败" value={counts.failed} color="var(--red)" />
        <CountBadge label="跳过" value={counts.skipped} />
      </div>

      {runs.length === 0 ? (
        <div style={{ color: 'var(--text2)' }}>暂无发布检查清单</div>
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
            <span className="text-xs shrink-0" style={{ color, fontSize: 10 }}>{label}</span>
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

function releaseRunMeta(run: ReleaseRun, running: boolean): string {
  if (running) return '正在运行...'
  if (run.status === 'pending') return ''
  const parts: string[] = []
  if (run.duration > 0) parts.push(formatDuration(run.duration))
  const finished = formatFinishedAt(run.finished_at)
  if (finished) parts.push(finished)
  return parts.join(' · ')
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
    <span className="px-1.5 py-0.5 rounded" style={{ background: 'var(--bg3)', color }}>
      {label} {value}
    </span>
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
