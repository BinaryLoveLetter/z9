import {
  remainingText,
  statusColor,
  validationLabel,
} from './runDetailsHelpers'
import type { RunValidationEvidenceData, RunValidationEvidenceItem, Translate } from './runDetailsTypes'

export function RunValidationEvidence({ evidence, t }: { evidence?: RunValidationEvidenceData; t: Translate }) {
  if (!evidence) return null
  const recommended = evidence.recommended || []
  const executed = evidence.executed || []
  const skipped = evidence.skipped || []
  if (!evidence.status && recommended.length === 0 && executed.length === 0 && skipped.length === 0) return null

  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span style={{ color: 'var(--text)' }}>{t('events.validationEvidence')}</span>
        {evidence.status && (
          <span className="shrink-0" style={{ color: statusColor(evidence.status) }}>
            {validationLabel(evidence.status, t)}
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
}

function ValidationEvidenceGroup({ title, items, t }: { title: string; items: RunValidationEvidenceItem[]; t: Translate }) {
  if (items.length === 0) return null
  return (
    <div className="space-y-1">
      <div style={{ color: 'var(--text)', fontSize: '10px' }}>{title}</div>
      {items.slice(0, 4).map((item, index) => (
        <div key={`${item.id || item.title || 'validation'}-${index}`} className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-start gap-2">
            <span className="flex-1 min-w-0 break-words" style={{ color: 'var(--text)' }}>{item.title || item.id}</span>
            {item.status && (
              <span className="shrink-0" style={{ color: statusColor(item.status) }}>{validationLabel(item.status, t)}</span>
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
      ))}
      {items.length > 4 && (
        <div style={{ color: 'var(--text2)' }}>{remainingText(items.length - 4, 'events.moreValidation', t)}</div>
      )}
    </div>
  )
}
