import { memo, useMemo } from 'react'
import type { ReactNode } from 'react'
import { CheckCircle2, FileText, RotateCcw, ShieldAlert, Terminal } from 'lucide-react'
import { deliveryStatusColor, deliveryStatusLabel, statusColor } from './runDetailsHelpers'
import type { EditLoopSummaryData, Translate } from './runDetailsTypes'

export const RunEditLoopSummary = memo(function RunEditLoopSummary({ summary, t }: { summary: EditLoopSummaryData | null; t: Translate }) {
  const statusMeta = useMemo(() => {
    const status = summary?.status || ''
    return {
      color: deliveryStatusColor(status),
      label: deliveryStatusLabel(status, t),
    }
  }, [summary?.status, t])

  if (!summary) return null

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
