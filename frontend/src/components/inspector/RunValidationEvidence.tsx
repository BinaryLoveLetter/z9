import { memo, useMemo } from 'react'
import {
  remainingText,
  statusColor,
  validationLabel,
} from './runDetailsHelpers'
import type { RunValidationEvidenceData, RunValidationEvidenceItem, Translate } from './runDetailsTypes'

const EMPTY_VALIDATION_ITEMS: RunValidationEvidenceItem[] = []

export const RunValidationEvidence = memo(function RunValidationEvidence({ evidence, t }: { evidence?: RunValidationEvidenceData; t: Translate }) {
  const recommended = evidence?.recommended || EMPTY_VALIDATION_ITEMS
  const executed = evidence?.executed || EMPTY_VALIDATION_ITEMS
  const skipped = evidence?.skipped || EMPTY_VALIDATION_ITEMS
  const statusMeta = useMemo(() => {
    if (!evidence?.status) return null
    return {
      color: statusColor(evidence.status),
      label: validationLabel(evidence.status, t),
    }
  }, [evidence?.status, t])

  if (!evidence) return null
  if (!evidence.status && recommended.length === 0 && executed.length === 0 && skipped.length === 0) return null

  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span style={{ color: 'var(--text)' }}>{t('events.validationEvidence')}</span>
        {statusMeta && (
          <span className="shrink-0" style={{ color: statusMeta.color }}>
            {statusMeta.label}
          </span>
        )}
      </div>
      {evidence.summary && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {evidence.summary}
        </div>
      )}
      {evidence.next_action && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {evidence.next_action}
        </div>
      )}
      <ValidationEvidenceGroup title={t('events.validationExecuted')} items={executed} t={t} />
      <ValidationEvidenceGroup title={t('events.validationSkipped')} items={skipped} t={t} />
      <ValidationEvidenceGroup title={t('events.validationRecommended')} items={recommended} t={t} />
    </div>
  )
})

const ValidationEvidenceGroup = memo(function ValidationEvidenceGroup({ title, items, t }: { title: string; items: RunValidationEvidenceItem[]; t: Translate }) {
  const visibleItems = useMemo(() => items.slice(0, 4).map((item, index) => {
    const status = item.status || ''
    return {
      key: `${item.id || item.title || status || 'validation'}-${index}`,
      title: item.title || item.id,
      command: item.command,
      detail: item.reason || item.summary,
      detailColor: item.reason ? 'var(--orange)' : 'var(--text2)',
      statusColor: status ? statusColor(status) : '',
      statusLabel: status ? validationLabel(status, t) : '',
    }
  }), [items, t])
  if (items.length === 0) return null
  return (
    <div className="space-y-1">
      <div style={{ color: 'var(--text)', fontSize: '10px' }}>{title}</div>
      {visibleItems.map((item) => (
        <ValidationEvidenceItemRow key={item.key} item={item} />
      ))}
      {items.length > 4 && (
        <div style={{ color: 'var(--text2)' }}>{remainingText(items.length - 4, 'events.moreValidation', t)}</div>
      )}
    </div>
  )
})

type ValidationEvidenceRowModel = {
  key: string
  title?: string
  command?: string
  detail?: string
  detailColor: string
  statusColor: string
  statusLabel: string
}

const ValidationEvidenceItemRow = memo(function ValidationEvidenceItemRow({ item }: { item: ValidationEvidenceRowModel }) {
  return (
    <div className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
      <div className="flex items-start gap-2">
        <span className="flex-1 min-w-0 break-words" style={{ color: 'var(--text)' }}>{item.title}</span>
        {item.statusLabel && (
          <span className="shrink-0" style={{ color: item.statusColor }}>{item.statusLabel}</span>
        )}
      </div>
      {item.command && (
        <div className="font-mono break-words" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          {item.command}
        </div>
      )}
      {item.detail && (
        <div className="leading-relaxed break-words" style={{ color: item.detailColor }}>
          {item.detail}
        </div>
      )}
    </div>
  )
})
