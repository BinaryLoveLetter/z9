import { memo, useCallback, useEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'
import { AlertTriangle, CheckCircle2, ChevronDown, ChevronRight, FileText, GitBranch, ListChecks, Minus, Plus, RefreshCw, RotateCcw, X } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation, type TranslationKey } from '../../i18n'
import { useSettingsStore } from '../../store/settingsStore'
import { useSessionStore } from '../../store/sessionStore'
import Skeleton from '../common/Skeleton'
import { buildRunDetails, type SessionEvent } from './runDetailsData'
import { buildEditLoopSummary, deliveryStatusColor, deliveryStatusLabel, statusColor } from './runDetailsHelpers'
import type { EditLoopSummaryData } from './runDetailsTypes'
import { TransactionTimeline } from './TransactionTimeline'
import { useGitRollback } from './useGitRollback'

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
type Translate = (key: TranslationKey, params?: Record<string, string | number> | string) => string

function ChangesTab() {
  const { t } = useTranslation()
  const [changes, setChanges] = useState<Change[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [diffFile, setDiffFile] = useState<string | null>(null)
  const [diffContent, setDiffContent] = useState('')
  const [diffLoading, setDiffLoading] = useState(false)
  const [detailsOpen, setDetailsOpen] = useState(false)
  const [recentEvents, setRecentEvents] = useState<SessionEvent[]>([])
  const diffEnabled = useSettingsStore((s) => s.diffEditorEnabled)
  const sid = useSessionStore((s) => s.currentSessionId) || ''

  const loadChanges = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await api.get<{ files?: Change[] }>('/git/diff?source=all')
      const files = data.files || []
      setChanges(files)
      if (files.length === 0) {
        setDetailsOpen(false)
        setDiffFile(null)
        setDiffContent('')
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : t('changes.loadFailed'))
    } finally {
      setLoading(false)
    }
  }, [t])

  const loadRecentEvents = useCallback(async () => {
    if (!sid) {
      setRecentEvents([])
      return
    }
    try {
      const data = await api.get<{ events?: SessionEvent[] }>(`/session/events?session_id=${encodeURIComponent(sid)}&limit=80`)
      setRecentEvents(data.events || [])
    } catch (err) {
      console.warn('[ChangesTab] 最近任务证据加载失败', err)
      setRecentEvents([])
    }
  }, [sid])

  useEffect(() => {
    const timer = setTimeout(() => {
      void loadChanges()
      void loadRecentEvents()
    }, 0)
    return () => clearTimeout(timer)
  }, [loadChanges, loadRecentEvents])

  useEffect(() => {
    const handler = () => {
      void loadChanges()
      void loadRecentEvents()
    }
    window.addEventListener('alaric-refresh-changes', handler)
    return () => window.removeEventListener('alaric-refresh-changes', handler)
  }, [loadChanges, loadRecentEvents])

  const summary = useMemo(() => buildSummary(changes), [changes])
  const riskNotes = useMemo(() => buildRiskNotes(changes, t), [changes, t])
  const changeRows = useMemo(
    () => changes.map((change) => ({
      ...change,
      kindColorValue: kindColor(change.kind),
      kindLabelValue: kindLabel(change.kind),
    })),
    [changes],
  )
  const recentRun = useMemo(() => buildRunDetails(recentEvents)[0], [recentEvents])
  const transactionEvents = useMemo(() => recentEvents.filter((evt) => evt.type === 'transaction'), [recentEvents])
  const recentEditLoop = useMemo(() => (
    recentRun ? buildEditLoopSummary(recentRun.report, recentRun.diffSummary, recentRun.validationEvidence, t) : null
  ), [recentRun, t])

  const showDiff = useCallback(async (file: string) => {
    if (!diffEnabled) return
    setDiffFile(file)
    setDiffContent('')
    setDiffLoading(true)
    try {
      const resp = await api.get<GitDiffResponse>(`/git/diff?path=${encodeURIComponent(file)}`)
      if (resp.error) throw new Error(resp.error)
      setDiffContent(formatDiffResponse(resp))
    } catch (err) {
      console.warn('[ChangesTab] git diff 加载失败', err)
      setDiffContent(t('changes.diffLoadFailed'))
    } finally {
      setDiffLoading(false)
    }
  }, [diffEnabled, t])

  return (
    <div className="p-2 space-y-3 text-xs">
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <GitBranch size={14} style={{ color: 'var(--text2)' }} />
          <span className="font-medium" style={{ color: 'var(--text)' }}>{t('changes.title')}</span>
        </div>
        <button
          type="button"
          onClick={() => { void loadChanges(); void loadRecentEvents() }}
          disabled={loading}
          title={t('changes.refresh')}
          aria-label={t('changes.refresh')}
          className="ui-icon-button ui-focus-ring !min-h-7 !min-w-7 disabled:opacity-40"
          style={{ color: 'var(--text2)' }}
        >
          <RefreshCw size={13} className={loading ? 'animate-spin' : ''} />
        </button>
      </div>
      {loading && <Skeleton lines={2} />}
      {error && (
        <div className="ui-card-muted p-2" style={{ color: 'var(--red)' }}>
          {error}
        </div>
      )}
      {!loading && !error && changes.length === 0 && (
        <div className="ui-card-muted flex items-start gap-2 p-2 leading-relaxed" style={{ color: 'var(--text2)' }}>
          <CheckCircle2 size={13} className="mt-0.5 shrink-0" style={{ color: 'var(--green)' }} />
          {t('changes.empty')}
        </div>
      )}

      {!loading && !error && (
        <ChangeSummary summary={summary} riskNotes={riskNotes} t={t} />
      )}

      {transactionEvents.length > 0 && (
        <TransactionTimeline events={transactionEvents} t={t} />
      )}

      {recentEditLoop && (
        <RecentRunEvidenceCard
          summary={recentEditLoop}
          runId={recentRun?.runId || ''}
          sessionId={sid}
          t={t}
        />
      )}

      {changeRows.length > 0 && (
        <ChangeDetailsPanel
          rows={changeRows}
          open={detailsOpen}
          diffFile={diffFile}
          diffEnabled={diffEnabled}
          onToggle={() => setDetailsOpen((value) => !value)}
          onShowDiff={showDiff}
          t={t}
        />
      )}

      {!diffEnabled && changes.length > 0 && (
        <div className="rounded p-2" style={{ color: 'var(--text2)', background: 'var(--bg3)' }}>
          {t('changes.diffDisabled')}
        </div>
      )}

      {diffFile && (
        <div>
          <div className="flex items-center justify-between gap-2 mb-1">
            <span className="min-w-0 truncate font-mono" style={{ color: 'var(--text)' }}>{diffFile}</span>
            <button
              type="button"
              onClick={() => { setDiffFile(null); setDiffContent('') }}
              title={t('changes.closeDiff')}
              aria-label={t('changes.closeDiff')}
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
            {diffLoading ? t('changes.loading') : diffContent || t('changes.emptyDiff')}
          </pre>
        </div>
      )}
    </div>
  )
}

export default memo(ChangesTab)

type ChangeRowData = Change & {
  kindColorValue: string
  kindLabelValue: string
}

const ChangeDetailsPanel = memo(function ChangeDetailsPanel({
  rows,
  open,
  diffFile,
  diffEnabled,
  onToggle,
  onShowDiff,
  t,
}: {
  rows: ChangeRowData[]
  open: boolean
  diffFile: string | null
  diffEnabled: boolean
  onToggle: () => void
  onShowDiff: (file: string) => void
  t: Translate
}) {
  const visiblePreview = rows.slice(0, 3)
  const remaining = Math.max(0, rows.length - visiblePreview.length)

  return (
    <div className="ui-card-muted space-y-2 p-2">
      <button
        type="button"
        onClick={onToggle}
        className="ui-focus-ring flex min-h-7 w-full items-center justify-between gap-2 rounded-md px-1.5 text-left transition-colors hover:bg-[var(--bg3)]"
        style={{ color: 'var(--text)' }}
        aria-expanded={open}
      >
        <span className="flex min-w-0 items-center gap-1.5">
          {open ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
          <span className="truncate font-medium">{changeDetailsToggleLabel(open, rows.length, t)}</span>
        </span>
        {!open && remaining > 0 && (
          <span className="shrink-0 text-[10px]" style={{ color: 'var(--text2)' }}>
            {t('changes.detailPreviewMore', { count: remaining })}
          </span>
        )}
      </button>

      {!open && (
        <div className="space-y-1">
          {visiblePreview.map((change) => (
            <div key={change.file} className="flex min-h-6 items-center gap-1.5 rounded px-1.5" style={{ background: 'var(--bg)', color: 'var(--text2)' }}>
              <span className="shrink-0 text-[10px] font-medium" style={{ color: change.kindColorValue }}>{change.kindLabelValue}</span>
              <span className="min-w-0 flex-1 truncate font-mono text-[10px]">{change.file}</span>
            </div>
          ))}
        </div>
      )}

      {open && (
        <div className="space-y-1.5">
          {rows.map((ch) => (
            <ChangeRow
              key={ch.file}
              active={diffFile === ch.file}
              change={ch}
              diffEnabled={diffEnabled}
              onShowDiff={onShowDiff}
            />
          ))}
        </div>
      )}
    </div>
  )
})

const ChangeRow = memo(function ChangeRow({
  active,
  change,
  diffEnabled,
  onShowDiff,
}: {
  active: boolean
  change: ChangeRowData
  diffEnabled: boolean
  onShowDiff: (file: string) => void
}) {
  const handleClick = useCallback(() => onShowDiff(change.file), [change.file, onShowDiff])

  return (
    <button
      type="button"
      onClick={handleClick}
      className="ui-focus-ring w-full flex items-center gap-2 px-2 py-1.5 rounded text-left transition-colors hover:bg-[var(--bg4)] disabled:opacity-60"
      disabled={!diffEnabled}
      style={{ background: active ? 'var(--bg4)' : 'var(--bg3)', cursor: diffEnabled ? 'pointer' : 'default' }}
    >
      <span className="shrink-0 text-xs px-1 py-0.5 rounded" style={{ background: change.kindColorValue, color: '#fff' }}>
        {change.kindLabelValue}
      </span>
      <span className="flex-1 truncate" style={{ fontFamily: 'var(--font-mono)', color: 'var(--text)' }}>
        {change.file}
      </span>
      {change.additions > 0 && (
        <span className="shrink-0 flex items-center gap-0.5" style={{ color: 'var(--green)' }}>
          <Plus size={10} />{change.additions}
        </span>
      )}
      {change.deletions > 0 && (
        <span className="shrink-0 flex items-center gap-0.5" style={{ color: 'var(--red)' }}>
          <Minus size={10} />{change.deletions}
        </span>
      )}
    </button>
  )
})

export function changeDetailsToggleLabel(open: boolean, count: number, t: Translate) {
  return open ? t('changes.hideDetails') : t('changes.showDetails', { count })
}

const RecentRunEvidenceCard = memo(function RecentRunEvidenceCard({ summary, runId, sessionId, t }: { summary: EditLoopSummaryData; runId: string; sessionId: string; t: Translate }) {
  const statusMeta = useMemo(() => ({
    label: deliveryStatusLabel(summary.status, t),
    color: deliveryStatusColor(summary.status),
  }), [summary.status, t])
  const validationColor = useMemo(() => statusColor(summary.validation_status), [summary.validation_status])
  const openRunDetails = useCallback(() => {
    document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab: 'events', runId } }))
  }, [runId])

  const { rollback, rolling } = useGitRollback(t)
  const canRollback = Boolean(summary.rollback_command && summary.rollback_files && summary.rollback_files.length > 0)

  return (
    <div className="ui-card-muted p-2 space-y-2">
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--text)' }}>
          <ListChecks size={13} />{t('changes.recentEvidence')}
        </span>
        <span className="shrink-0 rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: statusMeta.color }}>
          {statusMeta.label}
        </span>
      </div>
      <div className="grid grid-cols-1 gap-1.5">
        <EvidenceRow icon={<GitBranch size={11} />} label={t('changes.evidenceCheckpoint')} value={summary.checkpoint_id} monoValue />
        <EvidenceRow icon={<FileText size={11} />} label={t('changes.evidenceFiles')} value={String(summary.changed_file_count)} detail={summary.changed_file_preview.join(', ')} />
        <EvidenceRow icon={<CheckCircle2 size={11} />} label={t('changes.evidenceValidation')} value={summary.validation_label || t('status.notRun')} detail={summary.validation_command} tone={validationColor} monoDetail />
        {summary.rerun_validation_command && (
          <EvidenceRow icon={<RefreshCw size={11} />} label={t('changes.evidenceRerun')} value={summary.rerun_validation_command} monoValue />
        )}
        {summary.rollback_command && (
          <EvidenceRow icon={<RotateCcw size={11} />} label={t('changes.evidenceRollback')} value={summary.rollback_command} detail={summary.rollback_note} monoValue />
        )}
      </div>

      {canRollback && (
        <button
          type="button"
          disabled={rolling}
          onClick={() => rollback(summary.rollback_files || [], sessionId, runId)}
          className="ui-focus-ring w-full rounded px-2 py-1.5 text-left transition-colors hover:bg-[var(--bg3)] disabled:opacity-50"
          style={{ background: 'var(--bg)', color: 'var(--accent)' }}
        >
          {rolling ? t('changes.rollbackRunning', '回滚中...') : t('changes.rollbackExecute', '执行回滚')}
        </button>
      )}

      {summary.next_action && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg)', color: 'var(--text2)' }}>
          {summary.next_action}
        </div>
      )}
      <button
        type="button"
        onClick={openRunDetails}
        className="ui-focus-ring w-full rounded px-2 py-1.5 text-left transition-colors hover:bg-[var(--bg3)]"
        style={{ background: 'var(--bg)', color: 'var(--accent)' }}
      >
        {t('changes.openRunDetails')}
      </button>
    </div>
  )
})

const EvidenceRow = memo(function EvidenceRow({
  icon,
  label,
  value,
  detail,
  tone,
  monoValue,
  monoDetail,
}: {
  icon: ReactNode
  label: string
  value: string
  detail?: string
  tone?: string
  monoValue?: boolean
  monoDetail?: boolean
}) {
  return (
    <div className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg)' }}>
      <div className="flex items-start gap-2">
        <span className="shrink-0 mt-0.5" style={{ color: tone || 'var(--text2)' }}>{icon}</span>
        <span className="shrink-0" style={{ color: 'var(--text2)', fontSize: '10px' }}>{label}</span>
        <span className={`flex-1 min-w-0 break-words ${monoValue ? 'font-mono' : ''}`} style={{ color: tone || 'var(--text)', fontSize: monoValue ? '10px' : undefined }}>
          {value}
        </span>
      </div>
      {detail && (
        <div className={`rounded px-1.5 py-1 break-words ${monoDetail ? 'font-mono' : ''}`} style={{ background: 'var(--bg2)', color: 'var(--text2)', fontSize: '10px' }}>
          {detail}
        </div>
      )}
    </div>
  )
})

function ChangeSummary({ summary, riskNotes, t }: { summary: ChangeSummaryData; riskNotes: string[]; t: Translate }) {
  return (
    <div className="ui-card-muted p-2 space-y-2">
      <div className="grid grid-cols-4 gap-1.5">
        <SummaryCell label={t('changes.files')} value={summary.total} color="var(--accent)" />
        <SummaryCell label={t('changes.added')} value={summary.added} color="var(--green)" />
        <SummaryCell label={t('changes.modified')} value={summary.modified} color="var(--orange)" />
        <SummaryCell label={t('changes.deleted')} value={summary.deleted} color="var(--red)" />
      </div>
      <div className="flex items-center gap-3" style={{ color: 'var(--text2)' }}>
        <span className="flex items-center gap-0.5"><Plus size={10} />{summary.additions}</span>
        <span className="flex items-center gap-0.5"><Minus size={10} />{summary.deletions}</span>
        <span className="flex items-center gap-1"><FileText size={10} />{summary.docs} {t('changes.docs')}</span>
      </div>
      {riskNotes.length === 0 ? (
        <div className="flex items-start gap-1.5 leading-relaxed" style={{ color: 'var(--text2)' }}>
          <CheckCircle2 size={11} className="shrink-0 mt-0.5" style={{ color: 'var(--green)' }} />
          <span>{summary.total === 0 ? t('changes.summaryClean') : t('changes.summaryLowRisk')}</span>
        </div>
      ) : (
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
      <div className="font-semibold tabular-nums" style={{ color }}>{value}</div>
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

function buildRiskNotes(changes: Change[], t: Translate): string[] {
  const notes: string[] = []
  const hasCode = changes.some((change) => hasExtension(change.file, CODE_EXTENSIONS))
  const hasConfig = changes.some((change) => hasExtension(change.file, CONFIG_EXTENSIONS) || change.file.includes('/config/') || change.file.includes('\\config\\'))
  const hasDocs = changes.some((change) => hasExtension(change.file, DOC_EXTENSIONS))
  const hasDeleted = changes.some((change) => change.kind === 'deleted')
  if (hasCode && !hasDocs) notes.push(t('changes.riskCodeNoDocs'))
  if (hasConfig) notes.push(t('changes.riskConfig'))
  if (hasDeleted) notes.push(t('changes.riskDeleted'))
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
