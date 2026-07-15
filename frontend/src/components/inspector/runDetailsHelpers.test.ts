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
  booleanText,
  validationCountsSummary,
  computeDurationSteps,
  formatDuration,
  buildDeliverySummary,
  buildEditLoopSummary,
  buildRunRecoveryPlan,
  remainingText,
  runContextGroups,
  eventIconKind,
  buildEventRowModels,
  eventStatusLabel,
  eventSummary,
} from './runDetailsHelpers'
import type { FinalReportData } from './runDetailsTypes'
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

  it('returns accent for running and continuing', () => {
    expect(statusColor('running')).toBe('var(--accent)')
    expect(statusColor('continuing')).toBe('var(--accent)')
  })

  it('returns orange for skipped/pending/review', () => {
    expect(statusColor('skipped')).toBe('var(--orange)')
    expect(statusColor('pending')).toBe('var(--orange)')
    expect(statusColor('review')).toBe('var(--orange)')
    expect(statusColor('incomplete')).toBe('var(--orange)')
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
    expect(validationLabel('continuing', t)).toBe('status.continuing')
    expect(validationLabel('incomplete', t)).toBe('status.incomplete')
    expect(validationLabel('blocked', t)).toBe('status.blocked')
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

describe('formatDuration', () => {
  it('formats milliseconds', () => {
    expect(formatDuration(500)).toBe('500ms')
    expect(formatDuration(999)).toBe('999ms')
  })

  it('formats seconds', () => {
    expect(formatDuration(1000)).toBe('1.0s')
    expect(formatDuration(1500)).toBe('1.5s')
    expect(formatDuration(59999)).toBe('60.0s')
  })

  it('formats minutes', () => {
    expect(formatDuration(60000)).toBe('1m 0s')
    expect(formatDuration(90000)).toBe('1m 30s')
    expect(formatDuration(125000)).toBe('2m 5s')
  })

  it('handles zero', () => {
    expect(formatDuration(0)).toBe('0ms')
  })
})

describe('computeDurationSteps', () => {
  it('returns empty for single item', () => {
    const steps = computeDurationSteps([{ kind: 'tool', name: 'bash', status: 'ok', timestamp_ms: 1000 }])
    expect(steps).toHaveLength(0)
  })

  it('returns empty for empty timeline', () => {
    expect(computeDurationSteps([])).toHaveLength(0)
  })

  it('computes duration between consecutive items', () => {
    const steps = computeDurationSteps([
      { kind: 'tool', name: 'bash', status: 'ok', timestamp_ms: 1000 },
      { kind: 'tool_result', name: 'bash', status: 'ok', timestamp_ms: 2500 },
      { kind: 'tool', name: 'edit', status: 'ok', timestamp_ms: 4000 },
    ])
    expect(steps).toHaveLength(2)
    expect(steps[0].durationMs).toBe(1500)
    expect(steps[0].label).toBe('bash')
    expect(steps[1].durationMs).toBe(1500)
    expect(steps[1].label).toBe('bash')
  })

  it('calculates percentages', () => {
    const steps = computeDurationSteps([
      { kind: 'tool', name: 'a', status: 'ok', timestamp_ms: 0 },
      { kind: 'tool', name: 'b', status: 'ok', timestamp_ms: 1000 },
      { kind: 'tool', name: 'c', status: 'ok', timestamp_ms: 4000 },
    ])
    expect(steps[0].percent).toBe(25) // 1000/4000
    expect(steps[1].percent).toBe(75) // 3000/4000
  })

  it('handles zero duration between items', () => {
    const steps = computeDurationSteps([
      { kind: 'tool', name: 'a', status: 'ok', timestamp_ms: 1000 },
      { kind: 'tool', name: 'b', status: 'ok', timestamp_ms: 1000 },
    ])
    expect(steps).toHaveLength(1)
    expect(steps[0].durationMs).toBe(0)
    expect(steps[0].percent).toBe(0)
  })

  it('preserves kind and status from each item', () => {
    const steps = computeDurationSteps([
      { kind: 'tool', name: 'bash', status: 'completed', timestamp_ms: 0 },
      { kind: 'validation_summary', name: 'test', status: 'passed', timestamp_ms: 1000 },
    ])
    expect(steps[0].kind).toBe('tool')
    expect(steps[0].status).toBe('completed')
  })
})

describe('evidenceTabOptions with duration', () => {
  it('includes duration tab when timeline has 2+ items', () => {
    const tabs = evidenceTabOptions(
      [{ kind: 'tool', name: 'a', status: 'ok', timestamp_ms: 0 }, { kind: 'tool', name: 'b', status: 'ok', timestamp_ms: 1000 }],
      [], [], t,
    )
    expect(tabs.some((tab) => tab.id === 'duration')).toBe(true)
  })

  it('excludes duration tab when timeline has < 2 items', () => {
    const tabs = evidenceTabOptions(
      [{ kind: 'tool', name: 'a', status: 'ok', timestamp_ms: 0 }],
      [], [], t,
    )
    expect(tabs.some((tab) => tab.id === 'duration')).toBe(false)
  })
})

describe('remainingText', () => {
  it('replaces {count} placeholder', () => {
    const mockT = () => '{count} items remaining'
    expect(remainingText(5, 'key' as any, mockT)).toBe('5 items remaining')
  })

  it('prepends count when no placeholder', () => {
    const mockT = () => 'items remaining'
    expect(remainingText(5, 'key' as any, mockT)).toBe('5 items remaining')
  })
})

describe('eventIconKind', () => {
  it('groups event types into stable icon kinds', () => {
    expect(eventIconKind('tool.call')).toBe('tool')
    expect(eventIconKind('assistant.message')).toBe('message')
    expect(eventIconKind('run.error')).toBe('error')
    expect(eventIconKind('run.report')).toBe('report')
    expect(eventIconKind('task.run')).toBe('task')
    expect(eventIconKind('custom')).toBe('default')
  })

  it('returns transaction kind for transaction event type', () => {
    expect(eventIconKind('transaction')).toBe('transaction')
  })
})

describe('eventStatusLabel', () => {
  it('maps task statuses through translations', () => {
    expect(eventStatusLabel('planning', t)).toBe('status.planning')
    expect(eventStatusLabel('done', t)).toBe('status.done')
    expect(eventStatusLabel('not_run', t)).toBe('status.notRun')
  })

  it('returns raw status or unknown fallback', () => {
    expect(eventStatusLabel('custom', t)).toBe('custom')
    expect(eventStatusLabel('', t)).toBe('status.unknown')
  })
})

describe('eventSummary', () => {
  it('summarizes task.run with status and message', () => {
    expect(eventSummary({
      id: '1',
      type: 'task.run',
      position: 1,
      data: { status: 'executing', message: 'running tests' },
    }, t)).toBe('status.executing: running tests')
  })

  it('uses report and artifact fallbacks', () => {
    expect(eventSummary({ id: '1', type: 'run.report', position: 1, data: {} }, t)).toBe('events.finalReport')
    expect(eventSummary({ id: '2', type: 'run.artifact', position: 2, data: {} }, t)).toBe('events.timeline')
  })

  it('prefers summary then message then status for generic events', () => {
    expect(eventSummary({ id: '1', type: 'custom', position: 1, data: { summary: 'ready' } }, t)).toBe('ready')
    expect(eventSummary({ id: '2', type: 'custom', position: 2, data: { message: 'hello' } }, t)).toBe('hello')
    expect(eventSummary({ id: '3', type: 'custom', position: 3, data: { status: 'ok' } }, t)).toBe('custom: ok')
    expect(eventSummary({ id: '4', type: 'custom', position: 4 }, t)).toBe('custom')
  })

  it('summarizes transaction events by operation', () => {
    expect(eventSummary({ id: '1', type: 'transaction', position: 1, data: { operation: 'start' } }, t)).toBe('events.transactionStart')
    expect(eventSummary({ id: '2', type: 'transaction', position: 2, data: { operation: 'commit' } }, t)).toBe('events.transactionCommit')
    expect(eventSummary({ id: '3', type: 'transaction', position: 3, data: { operation: 'rollback' } }, t)).toBe('events.transactionRollback')
  })

  it('falls back to transactionStart label for unknown transaction operation', () => {
    expect(eventSummary({ id: '1', type: 'transaction', position: 1, data: { operation: 'unknown' } }, t)).toBe('events.transactionStart')
    expect(eventSummary({ id: '2', type: 'transaction', position: 2, data: {} }, t)).toBe('events.transactionStart')
  })
})

describe('buildEventRowModels', () => {
  it('builds limited primitive row models for memoized event rows', () => {
    const events = Array.from({ length: 35 }, (_, index) => ({
      id: `evt-${index}`,
      type: index % 2 === 0 ? 'tool.call' : 'assistant.message',
      position: index + 1,
      data: { summary: `event ${index}` },
    }))

    const rows = buildEventRowModels(events, t)

    expect(rows).toHaveLength(30)
    expect(rows[0]).toEqual({
      id: 'evt-0',
      position: 1,
      summary: 'event 0',
      iconKind: 'tool',
    })
    expect(rows[1]).toEqual({
      id: 'evt-1',
      position: 2,
      summary: 'event 1',
      iconKind: 'message',
    })
  })

  it('keeps unchanged event row props stable across cloned API payloads', () => {
    const events = [
      { id: 'evt-1', type: 'task.run', position: 1, data: { status: 'done', message: 'ok' } },
      { id: 'evt-2', type: 'run.report', position: 2, data: { summary: 'finished' } },
    ]
    const clonedEvents = events.map((event) => ({ ...event, data: { ...(event.data as Record<string, unknown>) } }))

    const rows = buildEventRowModels(events, t)
    const clonedRows = buildEventRowModels(clonedEvents, t)

    expect(clonedRows).toEqual(rows)
    for (const [index, row] of rows.entries()) {
      const cloned = clonedRows[index]
      expect(cloned.id).toBe(row.id)
      expect(cloned.position).toBe(row.position)
      expect(cloned.summary).toBe(row.summary)
      expect(cloned.iconKind).toBe(row.iconKind)
    }
  })

  it('supports explicit limits including zero', () => {
    const events = [
      { id: 'evt-1', type: 'custom', position: 1, data: { summary: 'one' } },
      { id: 'evt-2', type: 'custom', position: 2, data: { summary: 'two' } },
    ]

    expect(buildEventRowModels(events, t, 1)).toEqual([
      { id: 'evt-1', position: 1, summary: 'one', iconKind: 'default' },
    ])
    expect(buildEventRowModels(events, t, 0)).toEqual([])
    expect(buildEventRowModels(events, t, -5)).toEqual([])
  })
})

describe('buildDeliverySummary', () => {
  it('returns null for undefined report', () => {
    expect(buildDeliverySummary(undefined, undefined, t)).toBeNull()
  })

  it('returns ready for done + passed validation', () => {
    const report: FinalReportData = {
      status: 'done',
      validation: { status: 'passed', counts: { passed: 2, failed: 0 }, results: [] },
    }
    const summary = buildDeliverySummary(report, undefined, t)
    expect(summary?.overall_status).toBe('ready')
  })

  it('returns blocked for failed validation', () => {
    const report: FinalReportData = {
      status: 'done',
      validation: { status: 'failed', counts: { passed: 1, failed: 1 }, results: [] },
    }
    const summary = buildDeliverySummary(report, undefined, t)
    expect(summary?.overall_status).toBe('blocked')
  })

  it('returns blocked for failed report', () => {
    const report: FinalReportData = { status: 'failed' }
    const summary = buildDeliverySummary(report, undefined, t)
    expect(summary?.overall_status).toBe('blocked')
  })

  it('returns review for not_run validation', () => {
    const report: FinalReportData = {
      status: 'done',
      validation: { status: 'not_run', counts: {}, results: [] },
    }
    const summary = buildDeliverySummary(report, undefined, t)
    expect(summary?.overall_status).toBe('review')
  })

  it('includes diff file count from diffSummary', () => {
    const report: FinalReportData = { status: 'done', validation: { status: 'passed' } }
    const summary = buildDeliverySummary(report, [{ path: 'a.go', kind: 'modified' }], t)
    expect(summary?.diff_files).toBe(1)
  })
})

describe('buildEditLoopSummary', () => {
  it('returns null when no run evidence exists', () => {
    expect(buildEditLoopSummary(undefined, undefined, undefined, t)).toBeNull()
  })

  it('summarizes changed files, passed validation, next action, and rollback command', () => {
    const report: FinalReportData = {
      status: 'done',
      validation: {
        status: 'passed',
        results: [{ id: 'unit', title: 'Unit tests', status: 'passed', command: 'npm test' }],
      },
      next_steps: ['review and commit'],
    }
    const summary = buildEditLoopSummary(report, [
      { path: 'frontend/src/App.tsx', kind: 'modified' },
      { path: 'docs/With Space.md', kind: 'modified' },
    ], undefined, t)

    expect(summary?.status).toBe('ready')
    expect(summary?.checkpoint_id).toMatch(/^edit-[a-z0-9]+$/)
    expect(summary?.changed_file_count).toBe(2)
    expect(summary?.changed_file_preview).toEqual(['frontend/src/App.tsx', 'docs/With Space.md'])
    expect(summary?.validation_label).toBe('status.passed')
    expect(summary?.validation_command).toBe('npm test')
    expect(summary?.rerun_validation_command).toBe('npm test')
    expect(summary?.next_action).toBe('review and commit')
    expect(summary?.rollback_command).toBe("git restore --worktree -- frontend/src/App.tsx 'docs/With Space.md'")
    expect(summary?.rollback_note).toBe('events.editLoopRollbackNote')
  })

  it('prioritizes failed validation command and marks the loop blocked', () => {
    const report: FinalReportData = {
      status: 'done',
      validation: {
        status: 'failed',
        results: [
          { id: 'lint', status: 'passed', command: 'npm run lint' },
          { id: 'test', status: 'failed', command: 'npm test' },
        ],
      },
    }
    const summary = buildEditLoopSummary(report, [{ path: 'a.ts', kind: 'modified' }], undefined, t)

    expect(summary?.status).toBe('blocked')
    expect(summary?.validation_command).toBe('npm test')
    expect(summary?.next_action).toBe('events.deliveryNextValidationFailed')
  })

  it('uses validation evidence when report validation is missing', () => {
    const summary = buildEditLoopSummary(
      { status: 'done', changed_files: [{ path: 'a.go', kind: 'modified' }] },
      undefined,
      {
        status: 'passed',
        next_action: 'ship it',
        executed: [{ status: 'passed', command: 'go test ./...' }],
      },
      t,
    )

    expect(summary?.status).toBe('ready')
    expect(summary?.validation_command).toBe('go test ./...')
    expect(summary?.next_action).toBe('ship it')
  })

  it('keeps checkpoint stable across cloned evidence payloads', () => {
    const report: FinalReportData = {
      status: 'done',
      validation: { status: 'passed', results: [{ status: 'passed', command: 'npm test' }] },
    }
    const files = [
      { path: 'b.ts', kind: 'modified' },
      { path: 'a.ts', kind: 'modified' },
    ]

    const summary = buildEditLoopSummary(report, files, undefined, t)
    const clonedSummary = buildEditLoopSummary(
      { ...report, validation: { ...report.validation, results: [...(report.validation?.results || [])] } },
      files.map((file) => ({ ...file })),
      undefined,
      t,
    )

    expect(summary?.checkpoint_id).toBe(clonedSummary?.checkpoint_id)
  })
})

describe('buildRunRecoveryPlan', () => {
  it('returns blocked recovery plan for failed validation', () => {
    const report: FinalReportData = {
      status: 'done',
      validation: {
        status: 'failed',
        results: [
          { id: 'lint', status: 'passed', command: 'npm run lint' },
          { id: 'test', status: 'failed', command: 'npm test -- CostTab.test.ts' },
        ],
      },
    }
    const plan = buildRunRecoveryPlan(report, [{ path: 'frontend/src/CostTab.tsx', kind: 'modified' }], undefined, t)

    expect(plan?.status).toBe('blocked')
    expect(plan?.source_label).toBe('events.recoverySourceValidation')
    expect(plan?.failed_count).toBe(1)
    expect(plan?.rerun_command).toBe('npm test -- CostTab.test.ts')
    expect(plan?.rollback_command).toBe('git restore --worktree -- frontend/src/CostTab.tsx')
  })

  it('returns review recovery plan when validation is missing', () => {
    const plan = buildRunRecoveryPlan(
      { status: 'done', validation: { status: 'not_run' }, next_steps: ['run focused smoke'] },
      undefined,
      { status: 'not_run', recommended: [{ command: 'npm run smoke:daily-workflow', status: 'pending' }] },
      t,
    )

    expect(plan?.status).toBe('review')
    expect(plan?.source_label).toBe('events.recoverySourceMissingValidation')
    expect(plan?.failed_count).toBe(0)
    expect(plan?.rerun_command).toBe('npm run smoke:daily-workflow')
    expect(plan?.next_action).toBe('run focused smoke')
  })

  it('returns null for ready runs', () => {
    const plan = buildRunRecoveryPlan(
      { status: 'done', validation: { status: 'passed' } },
      undefined,
      { status: 'passed', executed: [{ command: 'npm test', status: 'passed' }] },
      t,
    )

    expect(plan).toBeNull()
  })
})

describe('runContextGroups', () => {
  it('returns empty for undefined report', () => {
    expect(runContextGroups(undefined, t)).toEqual([])
  })

  it('includes capability group when present', () => {
    const report: FinalReportData = {
      status: 'done',
      capability_status: { github: 'available', vision: 'unavailable' },
    }
    const groups = runContextGroups(report, t)
    const capGroup = groups.find((g) => g.label === 'events.capability')
    expect(capGroup).toBeTruthy()
    expect(capGroup!.items.length).toBeGreaterThan(0)
  })

  it('includes runner group when runner_plan present', () => {
    const report: FinalReportData = {
      status: 'done',
      runner_plan: { execution_mode: 'legacy_harness', target_kind: 'local' },
    }
    const groups = runContextGroups(report, t)
    const runnerGroup = groups.find((g) => g.label === 'events.runner')
    expect(runnerGroup).toBeTruthy()
  })

  it('includes plan review group when plan_review present', () => {
    const report: FinalReportData = {
      status: 'done',
      plan_review: { status: 'aligned', planned_validation_count: 2 },
    }
    const groups = runContextGroups(report, t)
    const reviewGroup = groups.find((g) => g.label === 'events.planReview')
    expect(reviewGroup).toBeTruthy()
  })

  it('returns empty for report with no context data', () => {
    const report: FinalReportData = { status: 'done' }
    const groups = runContextGroups(report, t)
    expect(groups).toHaveLength(0)
  })
})
