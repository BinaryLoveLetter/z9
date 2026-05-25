import { useCallback, useEffect, useMemo, useState } from 'react'
import { AlertTriangle, FileText, GitBranch, Minus, Plus, RefreshCw, X } from 'lucide-react'
import { api } from '../../services/api'
import { useSettingsStore } from '../../store/settingsStore'
import Skeleton from '../common/Skeleton'

interface Change {
  file: string
  kind: string
  additions: number
  deletions: number
}

interface GitDiffResponse {
  ok?: boolean
  path?: string
  source?: string
  lines?: Array<{ kind?: string; type?: string; text?: string; content?: string }>
  added?: number
  removed?: number
  error?: string
}

const DOC_EXTENSIONS = ['.md', '.mdx', '.txt', '.rst']
const CONFIG_EXTENSIONS = ['.json', '.toml', '.yaml', '.yml', '.env', '.ini']
const CODE_EXTENSIONS = ['.go', '.ts', '.tsx', '.js', '.jsx', '.css', '.scss']

export default function ChangesTab() {
  const [changes, setChanges] = useState<Change[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [diffFile, setDiffFile] = useState<string | null>(null)
  const [diffContent, setDiffContent] = useState('')
  const [diffLoading, setDiffLoading] = useState(false)
  const diffEnabled = useSettingsStore((s) => s.diffEditorEnabled)

  const loadChanges = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await api.get<{ files?: Change[] }>('/git/diff?source=all')
      setChanges(data.files || [])
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载 Git 变更失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    const timer = setTimeout(() => { void loadChanges() }, 0)
    return () => clearTimeout(timer)
  }, [loadChanges])

  const summary = useMemo(() => buildSummary(changes), [changes])
  const riskNotes = useMemo(() => buildRiskNotes(changes), [changes])

  const showDiff = async (file: string) => {
    if (!diffEnabled) return
    setDiffFile(file)
    setDiffContent('')
    setDiffLoading(true)
    try {
      const resp = await api.get<GitDiffResponse>(`/git/diff?path=${encodeURIComponent(file)}`)
      if (resp.error) throw new Error(resp.error)
      setDiffContent(formatDiffResponse(resp))
    } catch {
      setDiffContent('加载 diff 失败')
    } finally {
      setDiffLoading(false)
    }
  }

  return (
    <div className="p-2 space-y-3 text-xs">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <GitBranch size={14} style={{ color: 'var(--text2)' }} />
          <span className="font-medium" style={{ color: 'var(--text)' }}>当前 Git 变更</span>
        </div>
        <button
          type="button"
          onClick={() => void loadChanges()}
          disabled={loading}
          title="刷新变更"
          className="p-1 rounded transition-opacity disabled:opacity-40 hover:opacity-80"
          style={{ color: 'var(--text2)' }}
        >
          <RefreshCw size={13} className={loading ? 'animate-spin' : ''} />
        </button>
      </div>
      <div className="rounded p-2 leading-relaxed" style={{ color: 'var(--text2)', background: 'var(--bg3)' }}>
        这里展示当前工作树和暂存区，不等同于单次任务证据；任务级文件和验证结果请在事件面板的 Run Details 中查看。
      </div>

      {loading && <Skeleton lines={2} />}
      {error && (
        <div className="rounded p-2" style={{ color: 'var(--red)', background: 'var(--bg3)' }}>
          {error}
        </div>
      )}
      {!loading && !error && changes.length === 0 && (
        <div className="rounded p-2" style={{ color: 'var(--text2)', background: 'var(--bg3)' }}>
          暂无 Git 变更
        </div>
      )}

      {changes.length > 0 && (
        <ChangeSummary summary={summary} riskNotes={riskNotes} />
      )}

      <div className="space-y-1.5">
        {changes.map((ch) => (
          <button
            key={ch.file}
            type="button"
            onClick={() => showDiff(ch.file)}
            className="w-full flex items-center gap-2 px-2 py-1.5 rounded text-left transition-colors hover:opacity-80"
            style={{ background: diffFile === ch.file ? 'var(--bg4)' : 'var(--bg3)', cursor: diffEnabled ? 'pointer' : 'default' }}
          >
            <span className="shrink-0 text-xs px-1 py-0.5 rounded" style={{ background: kindColor(ch.kind), color: '#fff' }}>
              {kindLabel(ch.kind)}
            </span>
            <span className="flex-1 truncate" style={{ fontFamily: 'var(--font-mono)', color: 'var(--text)' }}>
              {ch.file}
            </span>
            {ch.additions > 0 && (
              <span className="shrink-0 flex items-center gap-0.5" style={{ color: 'var(--green)' }}>
                <Plus size={10} />{ch.additions}
              </span>
            )}
            {ch.deletions > 0 && (
              <span className="shrink-0 flex items-center gap-0.5" style={{ color: 'var(--red)' }}>
                <Minus size={10} />{ch.deletions}
              </span>
            )}
          </button>
        ))}
      </div>

      {!diffEnabled && changes.length > 0 && (
        <div className="rounded p-2" style={{ color: 'var(--text2)', background: 'var(--bg3)' }}>
          Diff 查看已在设置中关闭。
        </div>
      )}

      {diffFile && (
        <div>
          <div className="flex items-center justify-between gap-2 mb-1">
            <span className="min-w-0 truncate font-mono" style={{ color: 'var(--text)' }}>{diffFile}</span>
            <button
              type="button"
              onClick={() => { setDiffFile(null); setDiffContent('') }}
              title="关闭 diff"
              className="shrink-0 p-0.5 rounded hover:opacity-80"
              style={{ color: 'var(--text2)' }}
            >
              <X size={12} />
            </button>
          </div>
          <pre
            className="text-xs font-mono p-2 rounded overflow-x-auto max-h-60"
            style={{ background: 'var(--code-bg)', color: 'var(--text)', border: '1px solid var(--border)' }}
          >
            {diffLoading ? '加载中...' : diffContent || '暂无 diff 内容'}
          </pre>
        </div>
      )}
    </div>
  )
}

function ChangeSummary({ summary, riskNotes }: { summary: ChangeSummaryData; riskNotes: string[] }) {
  return (
    <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg3)' }}>
      <div className="grid grid-cols-4 gap-1.5">
        <SummaryCell label="文件" value={summary.total} color="var(--accent)" />
        <SummaryCell label="新增" value={summary.added} color="var(--green)" />
        <SummaryCell label="修改" value={summary.modified} color="var(--orange)" />
        <SummaryCell label="删除" value={summary.deleted} color="var(--red)" />
      </div>
      <div className="flex items-center gap-3" style={{ color: 'var(--text2)' }}>
        <span className="flex items-center gap-0.5"><Plus size={10} />{summary.additions}</span>
        <span className="flex items-center gap-0.5"><Minus size={10} />{summary.deletions}</span>
        <span className="flex items-center gap-1"><FileText size={10} />{summary.docs} 文档</span>
      </div>
      {riskNotes.length > 0 && (
        <div className="space-y-1">
          {riskNotes.map((note) => (
            <div key={note} className="flex items-start gap-1.5" style={{ color: 'var(--orange)' }}>
              <AlertTriangle size={11} className="shrink-0 mt-0.5" />
              <span>{note}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

function SummaryCell({ label, value, color }: { label: string; value: number; color: string }) {
  return (
    <div className="rounded p-1.5 text-center" style={{ background: 'var(--bg)' }}>
      <div className="font-semibold" style={{ color }}>{value}</div>
      <div style={{ color: 'var(--text2)', fontSize: '10px' }}>{label}</div>
    </div>
  )
}

interface ChangeSummaryData {
  total: number
  added: number
  modified: number
  deleted: number
  additions: number
  deletions: number
  docs: number
}

function buildSummary(changes: Change[]): ChangeSummaryData {
  return changes.reduce<ChangeSummaryData>((acc, change) => {
    acc.total += 1
    acc.additions += change.additions || 0
    acc.deletions += change.deletions || 0
    if (change.kind === 'added') acc.added += 1
    else if (change.kind === 'deleted') acc.deleted += 1
    else acc.modified += 1
    if (hasExtension(change.file, DOC_EXTENSIONS)) acc.docs += 1
    return acc
  }, { total: 0, added: 0, modified: 0, deleted: 0, additions: 0, deletions: 0, docs: 0 })
}

function buildRiskNotes(changes: Change[]): string[] {
  const notes: string[] = []
  const hasCode = changes.some((change) => hasExtension(change.file, CODE_EXTENSIONS))
  const hasConfig = changes.some((change) => hasExtension(change.file, CONFIG_EXTENSIONS) || change.file.includes('/config/') || change.file.includes('\\config\\'))
  const hasDocs = changes.some((change) => hasExtension(change.file, DOC_EXTENSIONS))
  const hasDeleted = changes.some((change) => change.kind === 'deleted')
  if (hasCode && !hasDocs) notes.push('本轮包含代码变更，但未看到文档或开发记录变更。')
  if (hasConfig) notes.push('本轮包含配置类文件，提交前建议确认默认值、兼容性和密钥边界。')
  if (hasDeleted) notes.push('本轮包含删除文件，提交前建议确认没有误删运行依赖。')
  return notes.slice(0, 3)
}

function hasExtension(file: string, extensions: string[]) {
  const lower = file.toLowerCase()
  return extensions.some((ext) => lower.endsWith(ext))
}

function formatDiffResponse(resp: GitDiffResponse): string {
  const lines = resp.lines || []
  if (lines.length === 0) return ''
  const header = [
    resp.path ? `# ${resp.path}` : '',
    resp.source ? `# source: ${resp.source}` : '',
  ].filter(Boolean)
  const body = lines.map((line) => {
    const kind = line.kind || line.type || 'context'
    const text = line.text ?? line.content ?? ''
    if (kind === 'add') return `+${text}`
    if (kind === 'delete' || kind === 'remove') return `-${text}`
    if (kind === 'hunk') return text
    return ` ${text}`
  })
  return [...header, ...body].join('\n')
}

function kindColor(kind: string) {
  switch (kind) {
    case 'added': return 'var(--green)'
    case 'modified': return 'var(--orange)'
    case 'deleted': return 'var(--red)'
    default: return 'var(--text2)'
  }
}

function kindLabel(kind: string) {
  switch (kind) {
    case 'added': return 'A'
    case 'deleted': return 'D'
    case 'modified': return 'M'
    default: return '?'
  }
}
