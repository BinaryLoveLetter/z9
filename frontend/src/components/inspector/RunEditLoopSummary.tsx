import { memo, useMemo } from 'react'
import type { ReactNode } from 'react'
import { CheckCircle2, FileText, RotateCcw, ShieldAlert, Terminal } from 'lucide-react'
import { deliveryStatusColor, deliveryStatusLabel, statusColor } from './runDetailsHelpers'
import type { EditLoopSummaryData, Translate } from './runDetailsTypes'
import { useGitRollback } from './useGitRollback'

export const RunEditLoopSummary = memo(function RunEditLoopSummary({ summary, sessionId, runId, t }: { summary: EditLoopSummaryData | null; sessionId: string; runId: string; t: Translate }) {
  const statusMeta = useMemo(() => {
    const status = summary?.status || ''
    return {
      color: deliveryStatusColor(status),
      label: deliveryStatusLabel(status, t),
    }
  }, [summary?.status, t])

  const { rollback, rolling } = useGitRollback(t)

  if (!summary) return null

  const canRollback = Boolean(summary.rollback_command && summary.rollback_files && summary.rollback_files.length > 0)

  return (
    <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
          <CheckCircle2 size={12} />{t('events.editLoopSummary')}
        </span>
        <span className="shrink-0 rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusMeta.color }}>
          {statusMeta.label}
        </span>
      </div>

      <div className="grid grid-cols-1 gap-1.5">
        <SummaryRow
          icon={<FileText size={11} />}
          label={t('events.editLoopFiles')}
          value={summary.changed_file_count > 0
            ? `${summary.changed_file_count}: ${summary.changed_file_preview.join(', ')}`
            : t('events.editLoopNoFiles')}
        />
        <SummaryRow
          icon={<Terminal size={11} />}
          label={t('events.editLoopValidation')}
          value={summary.validation_label || t('status.notRun')}
          tone={statusColor(summary.validation_status)}
          detail={summary.validation_command}
          monoDetail
        />
        <SummaryRow
          icon={<ShieldAlert size={11} />}
          label={t('events.editLoopNext')}
          value={summary.next_action || t('events.deliveryNextReview')}
        />
        {summary.rollback_command && (
          <SummaryRow
            icon={<RotateCcw size={11} />}
            label={t('events.editLoopRollback')}
            value={summary.rollback_command}
            detail={summary.rollback_note}
            monoValue
          />
        )}
      </div>

      {canRollback && (
        <button
          type="button"
          disabled={rolling}
          onClick={() => rollback(summary.rollback_files || [], sessionId, runId)}
          className="ui-focus-ring w-full rounded px-2 py-1.5 text-left transition-colors hover:bg-[var(--bg3)] disabled:opacity-50"
          style={{ background: 'var(--bg2)', color: 'var(--accent)' }}
        >
          {rolling ? t('changes.rollbackRunning', '回滚中...') : t('changes.rollbackExecute', '执行回滚')}
        </button>
      )}
    </div>
  )
})

const SummaryRow = memo(function SummaryRow({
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
    <div className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
      <div className="flex items-start gap-2">
        <span className="shrink-0 mt-0.5" style={{ color: tone || 'var(--text2)' }}>{icon}</span>
        <span className="shrink-0" style={{ color: 'var(--text2)', fontSize: '10px' }}>{label}</span>
        <span
          className={`flex-1 min-w-0 break-words ${monoValue ? 'font-mono' : ''}`}
          style={{ color: tone || 'var(--text)', fontSize: monoValue ? '10px' : undefined }}
        >
          {value}
        </span>
      </div>
      {detail && (
        <div
          className={`rounded px-1.5 py-1 break-words ${monoDetail ? 'font-mono' : ''}`}
          style={{ background: 'var(--bg3)', color: 'var(--text2)', fontSize: '10px' }}
        >
          {detail}
        </div>
      )}
    </div>
  )
})