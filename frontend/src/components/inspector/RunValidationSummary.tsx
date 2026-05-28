import {
  remainingText,
  validationCountsSummary,
} from './runDetailsHelpers'
import type { FinalReportData, Translate } from './runDetailsTypes'

export function RunValidationSummary({ validation, t }: { validation: FinalReportData['validation']; t: Translate }) {
  if (!validation) return null

  const results = validation.results || []
  const validationCounts = validationCountsSummary(validation.counts, t)

  return (
    <div className="rounded p-2 space-y-1.5" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between">
        <span style={{ color: 'var(--text)' }}>{t('events.validation')}</span>
        <span style={{ color: statusColor(validation.status || '') }}>{validationLabel(validation.status || '', t)}</span>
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
      {results.slice(0, 4).map((item) => (
        <div key={item.id || item.title} className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
          <div className="flex items-start gap-2">
            <span className="flex-1 min-w-0 break-words" style={{ color: 'var(--text)' }}>{item.title || item.id}</span>
            <span className="shrink-0" style={{ color: statusColor(item.status || '') }}>{validationLabel(item.status || '', t)}</span>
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
      ))}
      {results.length > 4 && (
        <div style={{ color: 'var(--text2)' }}>{remainingText(results.length - 4, 'events.moreValidation', t)}</div>
      )}
    </div>
  )
}

function validationLabel(status: string, t: Translate) {
  switch (status) {
    case 'passed':
      return t('status.passed')
    case 'failed':
      return t('status.failed')
    case 'running':
      return t('status.running')
    case 'pending':
      return t('status.pending')
    case 'skipped':
      return t('status.skipped')
    case 'not_run':
      return t('status.notRun')
    default:
      return status || t('status.unknown')
  }
}

function statusColor(status: string) {
  switch (status) {
    case 'passed':
    case 'done':
    case 'ready':
      return 'var(--green)'
    case 'failed':
    case 'error':
    case 'blocked':
      return 'var(--red)'
    case 'running':
      return 'var(--accent)'
    case 'skipped':
    case 'pending':
      return 'var(--orange)'
    default:
      return 'var(--text2)'
  }
}
