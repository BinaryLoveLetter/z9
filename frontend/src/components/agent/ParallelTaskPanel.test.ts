import { describe, expect, it, vi } from 'vitest'
import {
  MAX_PARALLEL_TASKS,
  formatParallelRunTime,
  hasReachedParallelTaskLimit,
  mapStreamStatus,
  mergeParallelRunHistory,
  normalizeParallelConflicts,
  normalizeParallelRunID,
  normalizeParallelSessions,
  normalizeParallelTasks,
  normalizeProgress,
  normalizeRunStatus,
  normalizeSessionCreatedAt,
  parseParallelStreamPayload,
  pickApiData,
} from './parallelTaskPanelUtils'

describe('hasReachedParallelTaskLimit', () => {
  it('matches the backend parallel task limit', () => {
    expect(MAX_PARALLEL_TASKS).toBe(10)
    expect(hasReachedParallelTaskLimit(MAX_PARALLEL_TASKS - 1)).toBe(false)
    expect(hasReachedParallelTaskLimit(MAX_PARALLEL_TASKS)).toBe(true)
    expect(hasReachedParallelTaskLimit(MAX_PARALLEL_TASKS + 1)).toBe(true)
  })
})

describe('pickApiData', () => {
  it('unwraps unified API envelopes', () => {
    expect(pickApiData<{ status: string }>({ ok: true, data: { status: 'running' } })).toEqual({ status: 'running' })
  })

  it('returns plain object responses unchanged', () => {
    expect(pickApiData<{ run_id: string }>({ run_id: 'run-1' })).toEqual({ run_id: 'run-1' })
  })

  it('returns undefined for non-object responses', () => {
    expect(pickApiData('invalid')).toBeUndefined()
  })
})

describe('normalizeParallelRunID', () => {
  it('trims valid run ids', () => {
    expect(normalizeParallelRunID(' run-1 ')).toBe('run-1')
  })

  it('rejects blank and non-string run ids', () => {
    expect(normalizeParallelRunID('   ')).toBeUndefined()
    expect(normalizeParallelRunID(123)).toBeUndefined()
    expect(normalizeParallelRunID(null)).toBeUndefined()
  })
})

describe('normalizeSessionCreatedAt', () => {
  it('normalizes seconds timestamps', () => {
    expect(normalizeSessionCreatedAt(1700000000)).toBe('2023-11-14T22:13:20.000Z')
  })

  it('normalizes milliseconds timestamps', () => {
    expect(normalizeSessionCreatedAt(1700000000000)).toBe('2023-11-14T22:13:20.000Z')
  })

  it('normalizes numeric string timestamps', () => {
    expect(normalizeSessionCreatedAt('1700000000')).toBe('2023-11-14T22:13:20.000Z')
  })

  it('falls back safely for out-of-range timestamps', () => {
    vi.useFakeTimers()
    try {
      vi.setSystemTime(new Date('2024-01-02T03:04:05.000Z'))
      expect(normalizeSessionCreatedAt(1e20)).toBe('2024-01-02T03:04:05.000Z')
      expect(normalizeSessionCreatedAt('999999999999999999999')).toBe('2024-01-02T03:04:05.000Z')
    } finally {
      vi.useRealTimers()
    }
  })
})

describe('formatParallelRunTime', () => {
  it('formats valid timestamps without leaking Invalid Date', () => {
    const formatted = formatParallelRunTime('2024-01-02T03:04:05.000Z')
    expect(formatted).not.toBe('--')
    expect(formatted).not.toBe('Invalid Date')
  })

  it('falls back for invalid timestamps', () => {
    expect(formatParallelRunTime('bad timestamp')).toBe('--')
  })
})

describe('normalizeParallelSessions', () => {
  it('normalizes legacy array session responses', () => {
    expect(normalizeParallelSessions([
      { id: ' s1 ', title: ' parallel run ', created_at: 1700000000 },
      { id: '', title: 'bad' },
    ])).toEqual([
      { id: 's1', title: 'parallel run', created_at: 1700000000 },
    ])
  })

  it('normalizes wrapped sessions responses', () => {
    expect(normalizeParallelSessions({ sessions: [{ id: 's2', title: '并行任务', created_at: '1700000000' }] })).toEqual([
      { id: 's2', title: '并行任务', created_at: '1700000000' },
    ])
  })

  it('accepts camelCase session created timestamps', () => {
    expect(normalizeParallelSessions({ sessions: [{ id: 's3', title: 'Parallel Tasks', createdAt: 1700000000 }] })).toEqual([
      { id: 's3', title: 'Parallel Tasks', created_at: 1700000000 },
    ])
  })

  it('returns an empty list for invalid session payloads', () => {
    expect(normalizeParallelSessions({ sessions: 'bad' })).toEqual([])
    expect(normalizeParallelSessions(undefined)).toEqual([])
  })
})

describe('mergeParallelRunHistory', () => {
  it('preserves local runs that are missing from a refreshed history response', () => {
    expect(mergeParallelRunHistory([
      {
        id: 'run-local',
        status: 'running',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [{ id: 'task-1', prompt: 'Local task', status: 'running' }],
      },
    ], [
      {
        id: 'run-history',
        status: 'completed',
        startedAt: '2024-01-01T00:00:00.000Z',
        tasks: [],
      },
    ])).toEqual([
      {
        id: 'run-local',
        status: 'running',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [{ id: 'task-1', prompt: 'Local task', status: 'running' }],
      },
      {
        id: 'run-history',
        status: 'completed',
        startedAt: '2024-01-01T00:00:00.000Z',
        tasks: [],
      },
    ])
  })

  it('keeps existing task details when refreshed history has an empty task list', () => {
    expect(mergeParallelRunHistory([
      {
        id: 'run-1',
        status: 'running',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [{ id: 'task-1', prompt: 'Keep me', status: 'running', progress: 50 }],
      },
    ], [
      {
        id: 'run-1',
        status: 'completed',
        startedAt: '2024-01-02T00:00:00.000Z',
        completedAt: '2024-01-02T00:01:00.000Z',
        tasks: [],
      },
    ])).toEqual([
      {
        id: 'run-1',
        status: 'completed',
        startedAt: '2024-01-02T00:00:00.000Z',
        completedAt: '2024-01-02T00:01:00.000Z',
        tasks: [{ id: 'task-1', prompt: 'Keep me', status: 'running', progress: 50 }],
      },
    ])
  })

  it('does not downgrade a local non-pending status to refreshed pending', () => {
    expect(mergeParallelRunHistory([
      {
        id: 'run-1',
        status: 'running',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
    ], [
      {
        id: 'run-1',
        status: 'pending',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
    ])).toEqual([
      {
        id: 'run-1',
        status: 'running',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
    ])
  })

  it('does not downgrade local terminal statuses to refreshed running', () => {
    expect(mergeParallelRunHistory([
      {
        id: 'run-completed',
        status: 'completed',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
      {
        id: 'run-failed',
        status: 'failed',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
    ], [
      {
        id: 'run-completed',
        status: 'running',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
      {
        id: 'run-failed',
        status: 'running',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
    ])).toEqual([
      {
        id: 'run-completed',
        status: 'completed',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
      {
        id: 'run-failed',
        status: 'failed',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
    ])
  })

  it('allows refreshed terminal statuses to correct local terminal statuses', () => {
    expect(mergeParallelRunHistory([
      {
        id: 'run-1',
        status: 'completed',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
    ], [
      {
        id: 'run-1',
        status: 'failed',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
    ])).toEqual([
      {
        id: 'run-1',
        status: 'failed',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
    ])
  })

  it('sorts merged history by newest start time', () => {
    expect(mergeParallelRunHistory([
      {
        id: 'run-local-old',
        status: 'running',
        startedAt: '2024-01-01T00:00:00.000Z',
        tasks: [],
      },
    ], [
      {
        id: 'run-history-new',
        status: 'completed',
        startedAt: '2024-01-03T00:00:00.000Z',
        tasks: [],
      },
      {
        id: 'run-history-middle',
        status: 'completed',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
    ]).map((run) => run.id)).toEqual([
      'run-history-new',
      'run-history-middle',
      'run-local-old',
    ])
  })

  it('keeps invalid timestamps stable at the end of merged history', () => {
    expect(mergeParallelRunHistory([
      {
        id: 'run-invalid-a',
        status: 'running',
        startedAt: 'bad-a',
        tasks: [],
      },
    ], [
      {
        id: 'run-valid',
        status: 'completed',
        startedAt: '2024-01-02T00:00:00.000Z',
        tasks: [],
      },
      {
        id: 'run-invalid-b',
        status: 'completed',
        startedAt: 'bad-b',
        tasks: [],
      },
    ]).map((run) => run.id)).toEqual([
      'run-valid',
      'run-invalid-a',
      'run-invalid-b',
    ])
  })
})

describe('normalizeRunStatus', () => {
  it('maps running aliases to running', () => {
    expect(normalizeRunStatus(' analyzing ')).toBe('running')
    expect(normalizeRunStatus('queued')).toBe('running')
    expect(normalizeRunStatus('in_progress')).toBe('running')
  })

  it('maps success aliases to completed', () => {
    expect(normalizeRunStatus('done')).toBe('completed')
    expect(normalizeRunStatus('succeeded')).toBe('completed')
  })

  it('maps missing history aliases to pending', () => {
    expect(normalizeRunStatus('not_found')).toBe('pending')
    expect(normalizeRunStatus('unknown')).toBe('pending')
  })

  it('maps failure aliases to failed', () => {
    expect(normalizeRunStatus('error')).toBe('failed')
    expect(normalizeRunStatus('stopped')).toBe('failed')
    expect(normalizeRunStatus('timed_out')).toBe('failed')
  })

  it('returns null for unknown statuses', () => {
    expect(normalizeRunStatus('mystery')).toBeNull()
    expect(normalizeRunStatus(undefined)).toBeNull()
  })
})

describe('mapStreamStatus', () => {
  it('maps stream processing statuses to analyzing', () => {
    expect(mapStreamStatus('analyzing')).toBe('analyzing')
    expect(mapStreamStatus('running')).toBe('analyzing')
  })

  it('maps terminal statuses to UI statuses', () => {
    expect(mapStreamStatus('done')).toBe('completed')
    expect(mapStreamStatus('failed')).toBe('error')
  })
})

describe('normalizeProgress', () => {
  it('clamps numeric progress', () => {
    expect(normalizeProgress(-10)).toBe(0)
    expect(normalizeProgress(42)).toBe(42)
    expect(normalizeProgress(120)).toBe(100)
  })

  it('parses string progress and falls back to zero', () => {
    expect(normalizeProgress('37.5')).toBe(37.5)
    expect(normalizeProgress('bad')).toBe(0)
  })
})

describe('normalizeParallelTasks', () => {
  it('normalizes task status aliases and progress', () => {
    expect(normalizeParallelTasks([
      { id: 'a', prompt: 'A', status: 'done', progress: '120' },
      { id: 'b', prompt: 'B', status: 'error', progress: '-5' },
    ])).toEqual([
      { id: 'a', prompt: 'A', status: 'completed', progress: 100 },
      { id: 'b', prompt: 'B', status: 'failed', progress: 0 },
    ])
  })

  it('falls back to stable task ids and title text', () => {
    expect(normalizeParallelTasks([{ title: ' Fallback title ', status: ' unknown ' }])).toEqual([
      { id: 'task-1', prompt: 'Fallback title', status: 'pending' },
    ])
  })

  it('uses the task id as a final prompt fallback', () => {
    expect(normalizeParallelTasks([{ task_id: ' worker-3 ', status: 'running' }])).toEqual([
      { id: 'worker-3', prompt: 'worker-3', status: 'running' },
    ])
    expect(normalizeParallelTasks([{}])).toEqual([
      { id: 'task-1', prompt: 'task-1', status: 'pending' },
    ])
  })

  it('normalizes backend task ids and snake_case timestamps', () => {
    expect(normalizeParallelTasks([{
      task_id: ' worker-1 ',
      prompt: 'Build',
      status: 'running',
      started_at: 1700000000,
      completed_at: '1700000060',
    }])).toEqual([
      {
        id: 'worker-1',
        prompt: 'Build',
        status: 'running',
        startedAt: '2023-11-14T22:13:20.000Z',
        completedAt: '2023-11-14T22:14:20.000Z',
      },
    ])
  })

  it('normalizes status endpoint thread summaries as tasks', () => {
    expect(normalizeParallelTasks([{
      thread_id: ' run-1-worker-1 ',
      agent_name: ' builder ',
      agent_role: ' implement ',
      status: 'completed',
      result_summary: ' done ',
    }, {
      thread_id: ' run-1-worker-2 ',
      agent_role: ' review ',
      status: 'failed',
      error_message: ' failed ',
    }])).toEqual([
      {
        id: 'run-1-worker-1',
        prompt: 'builder - implement',
        status: 'completed',
        result: 'done',
      },
      {
        id: 'run-1-worker-2',
        prompt: 'review',
        status: 'failed',
        error: 'failed',
      },
    ])
  })

  it('omits out-of-range task timestamps instead of using current time', () => {
    expect(normalizeParallelTasks([{
      task_id: 'worker-2',
      prompt: 'Review',
      started_at: 1e20,
      completed_at: '999999999999999999999',
    }])).toEqual([
      { id: 'worker-2', prompt: 'Review', status: 'pending' },
    ])
  })

  it('drops invalid task entries and ignores non-array input', () => {
    expect(normalizeParallelTasks([null, 'bad', { id: 'ok', prompt: 'OK', status: 'running' }])).toEqual([
      { id: 'ok', prompt: 'OK', status: 'running' },
    ])
    expect(normalizeParallelTasks(undefined)).toEqual([])
  })
})

describe('normalizeParallelConflicts', () => {
  it('normalizes conflict severity aliases and task ids', () => {
    expect(normalizeParallelConflicts([
      { file: ' src/a.ts ', task_ids: [' task-1 ', '', 3], conflict_type: ' shared_file ', severity: ' error ' },
      { file: 'src/b.ts', task_ids: ['task-2'], conflict_type: 'shared_file', severity: 'warn' },
      { path: 'src/c.ts', taskIds: ['task-3'], conflictType: 'edit_overlap', severity: 'medium' },
    ])).toEqual([
      { file: 'src/a.ts', task_ids: ['task-1'], conflict_type: 'shared_file', severity: 'high' },
      { file: 'src/b.ts', task_ids: ['task-2'], conflict_type: 'shared_file', severity: 'medium' },
      { file: 'src/c.ts', task_ids: ['task-3'], conflict_type: 'edit_overlap', severity: 'medium' },
    ])
  })

  it('drops conflicts without files and falls back to low severity', () => {
    expect(normalizeParallelConflicts([
      { task_ids: ['task-1'], severity: 'high' },
      { file: 'src/c.ts', task_ids: 'task-2', severity: 'unknown' },
    ])).toEqual([
      { file: 'src/c.ts', task_ids: [], conflict_type: 'file_overlap', severity: 'low' },
    ])
  })

  it('returns an empty list for non-array input', () => {
    expect(normalizeParallelConflicts(undefined)).toEqual([])
  })
})

describe('parseParallelStreamPayload', () => {
  it('parses trimmed JSON payloads', () => {
    expect(parseParallelStreamPayload(' { "status": "completed" } ')).toEqual({ status: 'completed' })
  })

  it('returns null for empty or malformed payloads', () => {
    expect(parseParallelStreamPayload('')).toBeNull()
    expect(parseParallelStreamPayload('{bad')).toBeNull()
  })
})
