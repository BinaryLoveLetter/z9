import { memo, useMemo } from 'react'
import {
  remainingText,
  statusColor,
  validationCountsSummary,
  validationLabel,
} from './runDetailsHelpers'
import type { FinalReportData, Translate } from './runDetailsTypes'

type ValidationResultItem = NonNullable<NonNullable<FinalReportData['validation']>['results']>[number]

const EMPTY_VALIDATION_RESULTS: ValidationResultItem[] = []

export const RunValidationSummary = memo(function RunValidationSummary({ validation, t }: { validation: FinalReportData['validation']; t: Translate }) {
  const results = validation?.results || EMPTY_VALIDATION_RESULTS
  const visibleResults = useMemo(() => results.slice(0, 4).map((item, index) => {
    const status = item.status || ''
    return {
      key: `${item.id || item.title || status || 'validation'}-${index}`,
      title: item.title || item.id,
      command: item.command,
      summary: item.summary,
      statusColor: statusColor(status),
      statusLabel: validationLabel(status, t),
    }
  }), [results, t])
  const validationCounts = useMemo(() => validationCountsSummary(validation?.counts, t), [validation?.counts, t])
  const statusMeta = useMemo(() => {
    const status = validation?.status || ''
    return {
      color: statusColor(status),
      label: validationLabel(status, t),
    }
  }, [validation?.status, t])

  if (!validation) return null

  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between">
        <span style={{ color: 'var(--text)' }}>{t('events.validation')}</span>
        <span style={{ color: statusMeta.color }}>{statusMeta.label}</span>
      </div>
      {validationCounts && (
        <div className="rounded px-1.5 py-1" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          {validationCounts}
        </div>
      )}
      {validation.message && (
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)' }}>
          {validation.message}
        </div>
      )}
      {visibleResults.map((item) => (
        <ValidationResultRow key={item.key} item={item} />
      ))}
      {results.length > 4 && (
        <div style={{ color: 'var(--text2)' }}>{remainingText(results.length - 4, 'events.moreValidation', t)}</div>
      )}
    </div>
  )
})

type ValidationResultRowModel = {
  key: string
  title?: string
  command?: string
  summary?: string
  statusColor: string
  statusLabel: string
}

const ValidationResultRow = memo(function ValidationResultRow({ item }: { item: ValidationResultRowModel }) {
  return (
    <div className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
      <div className="flex items-start gap-2">
        <span className="flex-1 min-w-0 break-words" style={{ color: 'var(--text)' }}>{item.title}</span>
        <span className="shrink-0" style={{ color: item.statusColor }}>{item.statusLabel}</span>
      </div>
      {item.command && (
        <div className="font-mono break-words" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          {item.command}
        </div>
      )}
      {item.summary && (
        <div className="leading-relaxed break-words" style={{ color: 'var(--text2)' }}>
          {item.summary}
        </div>
      )}
    </div>
  )
})
