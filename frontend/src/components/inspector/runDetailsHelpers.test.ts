import { describe, it, expect } from 'vitest'
import {
  statusColor,
  validationLabel,
  deliveryStatusLabel,
  deliveryStatusColor,
  retrySummaryText,
  retryDecisionLabel,
  diffLineColor,
  diffLinePrefix,
  timelineItemTitle,
  fileKindLabel,
  timelineKindLabel,
  evidenceTabOptions,
  remainingText,
  booleanText,
  validationCountsSummary,
} from './runDetailsHelpers'
import type { Translate } from './runDetailsTypes'

// Simple passthrough translate function for testing
const t: Translate = (key: string) => key

describe('statusColor', () => {
  it('returns green for passed/done/ready', () => {
    expect(statusColor('passed')).toBe('var(--green)')
    expect(statusColor('done')).toBe('var(--green)')
    expect(statusColor('ready')).toBe('var(--green)')
  })

  it('returns red for failed/error/blocked', () => {
    expect(statusColor('failed')).toBe('var(--red)')
    expect(statusColor('error')).toBe('var(--red)')
    expect(statusColor('blocked')).toBe('var(--red)')
  })

  it('returns accent for running', () => {
    expect(statusColor('running')).toBe('var(--accent)')
  })

  it('returns orange for skipped/pending/review', () => {
    expect(statusColor('skipped')).toBe('var(--orange)')
    expect(statusColor('pending')).toBe('var(--orange)')
    expect(statusColor('review')).toBe('var(--orange)')
  })

  it('returns text2 for unknown/empty', () => {
    expect(statusColor('unknown')).toBe('var(--text2)')
    expect(statusColor(undefined)).toBe('var(--text2)')
    expect(statusColor('')).toBe('var(--text2)')
  })
})

describe('validationLabel', () => {
  it('returns translation key for each status', () => {
    expect(validationLabel('passed', t)).toBe('status.passed')
    expect(validationLabel('failed', t)).toBe('status.failed')
    expect(validationLabel('not_run', t)).toBe('status.notRun')
    expect(validationLabel('skipped', t)).toBe('status.skipped')
    expect(validationLabel('pending', t)).toBe('status.pending')
    expect(validationLabel('running', t)).toBe('status.running')
  })

  it('returns raw status for unknown values', () => {
    expect(validationLabel('custom', t)).toBe('custom')
  })

  it('returns unknown for empty', () => {
    expect(validationLabel('', t)).toBe('status.unknown')
    expect(validationLabel(undefined, t)).toBe('status.unknown')
  })
})

describe('deliveryStatusLabel', () => {
  it('maps known statuses to translation keys', () => {
    expect(deliveryStatusLabel('ready', t)).toBe('events.deliveryReady')
    expect(deliveryStatusLabel('blocked', t)).toBe('events.deliveryBlocked')
    expect(deliveryStatusLabel('review', t)).toBe('events.deliveryReview')
  })

  it('returns raw for unknown', () => {
    expect(deliveryStatusLabel('custom', t)).toBe('custom')
  })
})

describe('deliveryStatusColor', () => {
  it('returns green for ready', () => {
    expect(deliveryStatusColor('ready')).toBe('var(--green)')
  })

  it('returns red for blocked', () => {
    expect(deliveryStatusColor('blocked')).toBe('var(--red)')
  })

  it('returns orange for review/unknown', () => {
    expect(deliveryStatusColor('review')).toBe('var(--orange)')
    expect(deliveryStatusColor('')).toBe('var(--orange)')
  })
})

describe('retrySummaryText', () => {
  it('returns resolved text for done + passed', () => {
    expect(retrySummaryText(1, 'done', 'passed', t)).toBe('events.retrySummaryResolved')
  })

  it('returns failed text for failed report', () => {
    expect(retrySummaryText(1, 'failed', 'passed', t)).toBe('events.retrySummaryFailed')
  })

  it('returns failed text for failed validation', () => {
    expect(retrySummaryText(1, 'done', 'failed', t)).toBe('events.retrySummaryFailed')
  })

  it('returns review text for other cases', () => {
    expect(retrySummaryText(1, 'done', 'not_run', t)).toBe('events.retrySummaryReview')
  })
})

describe('retryDecisionLabel', () => {
  it('maps known decisions', () => {
    expect(retryDecisionLabel('retry_validation', t)).toBe('events.retryDecisionValidation')
    expect(retryDecisionLabel('manual_review', t)).toBe('events.retryDecisionManualReview')
    expect(retryDecisionLabel('replan', t)).toBe('events.retryDecisionReplan')
  })

  it('returns raw for unknown', () => {
    expect(retryDecisionLabel('custom', t)).toBe('custom')
  })

  it('returns unknown for empty', () => {
    expect(retryDecisionLabel(undefined, t)).toBe('status.unknown')
  })
})

describe('diffLineColor', () => {
  it('returns green for add', () => expect(diffLineColor('add')).toBe('var(--green)'))
  it('returns red for remove', () => expect(diffLineColor('remove')).toBe('var(--red)'))
  it('returns accent for meta', () => expect(diffLineColor('meta')).toBe('var(--accent)'))
  it('returns text2 for default', () => expect(diffLineColor(undefined)).toBe('var(--text2)'))
})

describe('diffLinePrefix', () => {
  it('returns + for add', () => expect(diffLinePrefix('add')).toBe('+ '))
  it('returns - for remove', () => expect(diffLinePrefix('remove')).toBe('- '))
  it('returns empty for default', () => expect(diffLinePrefix(undefined)).toBe(''))
})

describe('timelineItemTitle', () => {
  it('prefers name over summary', () => {
    expect(timelineItemTitle({ name: 'bash', summary: 'run command', status: 'ok', kind: 'tool' })).toBe('bash')
  })

  it('falls back to summary', () => {
    expect(timelineItemTitle({ summary: 'run command', status: 'ok', kind: 'tool' })).toBe('run command')
  })

  it('falls back to status', () => {
    expect(timelineItemTitle({ status: 'ok', kind: 'tool' })).toBe('ok')
  })
})

describe('fileKindLabel', () => {
  it('maps create variants', () => {
    expect(fileKindLabel('create', t)).toBe('file.kind.create')
    expect(fileKindLabel('created', t)).toBe('file.kind.create')
    expect(fileKindLabel('added', t)).toBe('file.kind.create')
  })

  it('maps modify variants', () => {
    expect(fileKindLabel('modify', t)).toBe('file.kind.modify')
    expect(fileKindLabel('modified', t)).toBe('file.kind.modify')
  })

  it('maps delete variants', () => {
    expect(fileKindLabel('delete', t)).toBe('file.kind.delete')
    expect(fileKindLabel('removed', t)).toBe('file.kind.delete')
  })

  it('returns raw for unknown', () => {
    expect(fileKindLabel('custom', t)).toBe('custom')
  })
})

describe('timelineKindLabel', () => {
  it('maps known kinds', () => {
    expect(timelineKindLabel('tool', t)).toBe('events.timeline.tool')
    expect(timelineKindLabel('tool_result', t)).toBe('events.timeline.result')
    expect(timelineKindLabel('validation_summary', t)).toBe('events.timeline.validation')
    expect(timelineKindLabel('error', t)).toBe('events.timeline.error')
  })

  it('returns raw for unknown', () => {
    expect(timelineKindLabel('custom', t)).toBe('custom')
  })
})

describe('evidenceTabOptions', () => {
  it('returns tabs for non-empty arrays', () => {
    const tabs = evidenceTabOptions(
      [{ kind: 'tool', name: 'bash', status: 'ok' }],
      [{ path: 'a.go', kind: 'modified' }],
      [{ path: 'a.go', source: 'diff' }],
      t,
    )
    expect(tabs).toHaveLength(3)
    expect(tabs[0].id).toBe('timeline')
    expect(tabs[1].id).toBe('files')
    expect(tabs[2].id).toBe('diff')
  })

  it('returns empty for all empty arrays', () => {
    expect(evidenceTabOptions([], [], [], t)).toHaveLength(0)
  })

  it('returns only timeline when others are empty', () => {
    const tabs = evidenceTabOptions([{ kind: 'tool', name: 'bash', status: 'ok' }], [], [], t)
    expect(tabs).toHaveLength(1)
    expect(tabs[0].id).toBe('timeline')
  })
})

describe('booleanText', () => {
  it('returns yes key for true', () => expect(booleanText(true, t)).toBe('common.yes'))
  it('returns no key for false', () => expect(booleanText(false, t)).toBe('common.no'))
})

describe('validationCountsSummary', () => {
  it('formats counts with labels', () => {
    const result = validationCountsSummary({ passed: 2, failed: 1 }, t)
    expect(result).toContain('status.passed 2')
    expect(result).toContain('status.failed 1')
  })

  it('skips zero counts', () => {
    const result = validationCountsSummary({ passed: 2, failed: 0 }, t)
    expect(result).not.toContain('status.failed')
  })

  it('returns empty for undefined counts', () => {
    expect(validationCountsSummary(undefined, t)).toBe('')
  })
})
