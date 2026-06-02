import { memo, useMemo } from 'react'
import {
  remainingText,
  statusColor,
  validationLabel,
} from './runDetailsHelpers'
import type { RunValidationEvidenceData, RunValidationEvidenceItem, Translate } from './runDetailsTypes'

export const RunValidationEvidence = memo(function RunValidationEvidence({ evidence, t }: { evidence?: RunValidationEvidenceData; t: Translate }) {
  const recommended = useMemo(() => evidence?.recommended || [], [evidence?.recommended])
  const executed = useMemo(() => evidence?.executed || [], [evidence?.executed])
  const skipped = useMemo(() => evidence?.skipped || [], [evidence?.skipped])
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
  const visibleItems = useMemo(() => items.slice(0, 4), [items])
  if (items.length === 0) return null
  return (
    <div className="space-y-1">
      <div style={{ color: 'var(--text)', fontSize: '10px' }}>{title}</div>
      {visibleItems.map((item, index) => (
        <ValidationEvidenceItemRow key={`${item.id || item.title || 'validation'}-${index}`} item={item} t={t} />
      ))}
      {items.length > 4 && (
        <div style={{ color: 'var(--text2)' }}>{remainingText(items.length - 4, 'events.moreValidation', t)}</div>
      )}
    </div>
  )
})

const ValidationEvidenceItemRow = memo(function ValidationEvidenceItemRow({ item, t }: { item: RunValidationEvidenceItem; t: Translate }) {
  const statusMeta = useMemo(() => {
    if (!item.status) return null
    return {
      color: statusColor(item.status),
      label: validationLabel(item.status, t),
    }
  }, [item.status, t])

  return (
    <div className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
      <div className="flex items-start gap-2">
        <span className="flex-1 min-w-0 break-words" style={{ color: 'var(--text)' }}>{item.title || item.id}</span>
        {statusMeta && (
          <span className="shrink-0" style={{ color: statusMeta.color }}>{statusMeta.label}</span>
        )}
      </div>
      {item.command && (
        <div className="font-mono break-words" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          {item.command}
        </div>
      )}
      {(item.reason || item.summary) && (
        <div className="leading-relaxed break-words" style={{ color: item.reason ? 'var(--orange)' : 'var(--text2)' }}>
          {item.reason || item.summary}
        </div>
      )}
    </div>
  )
})
