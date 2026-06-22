import { describe, it, expect } from 'vitest'
import {
  normalizeSession,
  normalizeSessionEvent,
  normalizeAgentThread,
  normalizeRunArtifact,
  extractRecentFailedValidation,
  firstValidationCommand,
  asRecord,
  stringValue,
  numberValue,
  optionalNumber,
  stringArray,
} from './apiClient'
import type { SessionEvent } from './apiClient'

describe('normalizeSession', () => {
  it('returns null when id is missing', () => {
    expect(normalizeSession({})).toBeNull()
    expect(normalizeSession(null)).toBeNull()
    expect(normalizeSession('string')).toBeNull()
    expect(normalizeSession([])).toBeNull()
  })

  it('uses id as title when title is missing', () => {
    const result = normalizeSession({ id: 'sess-1' })
    expect(result).toEqual({
      id: 'sess-1',
      title: 'sess-1',
      message_count: 0,
      updated_at: undefined,
    })
  })

  it('normalizes full session object', () => {
    const result = normalizeSession({
      id: 'sess-1',
      title: 'Fix bug',
      message_count: 5,
      updated_at: 1718900000,
    })
    expect(result).toEqual({
      id: 'sess-1',
      title: 'Fix bug',
      message_count: 5,
      updated_at: 1718900000,
    })
  })

  it('falls back to count field when message_count is missing', () => {
    const result = normalizeSession({ id: 'sess-1', count: 3 })
    expect(result?.message_count).toBe(3)
  })

  it('coerces non-number message_count to 0', () => {
    const result = normalizeSession({ id: 'sess-1', message_count: 'abc' })
    expect(result?.message_count).toBe(0)
  })
})

describe('normalizeSessionEvent', () => {
  it('returns null when type is missing', () => {
    expect(normalizeSessionEvent({})).toBeNull()
    expect(normalizeSessionEvent(null)).toBeNull()
  })

  it('normalizes full event object', () => {
    const result = normalizeSessionEvent({
      id: 'evt-1',
      type: 'run.report',
      thread_id: 'thr-1',
      position: 3,
      data: { status: 'failed' },
      created_at: '2026-06-21T00:00:00Z',
    })
    expect(result).toEqual({
      id: 'evt-1',
      type: 'run.report',
      thread_id: 'thr-1',
      position: 3,
      data: { status: 'failed' },
      created_at: '2026-06-21T00:00:00Z',
    })
  })

  it('returns undefined for optional fields when missing', () => {
    const result = normalizeSessionEvent({ type: 'custom' })
    expect(result).toEqual({
      id: undefined,
      type: 'custom',
      thread_id: undefined,
      position: undefined,
      data: undefined,
      created_at: undefined,
    })
  })
})

describe('normalizeAgentThread', () => {
  it('returns null when id or thread_id is missing', () => {
    expect(normalizeAgentThread({})).toBeNull()
    expect(normalizeAgentThread({ id: 'thr-1' })).toBeNull()
    expect(normalizeAgentThread({ thread_id: 't-1' })).toBeNull()
    expect(normalizeAgentThread(null)).toBeNull()
  })

  it('normalizes full thread object', () => {
    const result = normalizeAgentThread({
      id: 'thr-1',
      session_id: 'sess-1',
      thread_id: 't-1',
      agent_name: 'coder',
      agent_role: 'executor',
      status: 'completed',
      result_summary: 'fixed bug',
      error_message: '',
      created_at: '2026-06-21T00:00:00Z',
      updated_at: '2026-06-21T00:05:00Z',
    })
    expect(result).toEqual({
      id: 'thr-1',
      session_id: 'sess-1',
      thread_id: 't-1',
      agent_name: 'coder',
      agent_role: 'executor',
      status: 'completed',
      result_summary: 'fixed bug',
      error_message: undefined,
      created_at: '2026-06-21T00:00:00Z',
      updated_at: '2026-06-21T00:05:00Z',
    })
  })

  it('returns undefined for optional fields when missing', () => {
    const result = normalizeAgentThread({ id: 'thr-1', thread_id: 't-1' })
    expect(result).toEqual({
      id: 'thr-1',
      session_id: '',
      thread_id: 't-1',
      agent_name: '',
      agent_role: '',
      status: '',
      result_summary: undefined,
      error_message: undefined,
      created_at: undefined,
      updated_at: undefined,
    })
  })
})

describe('normalizeRunArtifact', () => {
  it('returns null when thread_id is missing', () => {
    expect(normalizeRunArtifact({})).toBeNull()
    expect(normalizeRunArtifact(null)).toBeNull()
  })

  it('normalizes full artifact object with diff_files', () => {
    const result = normalizeRunArtifact({
      thread_id: 't-1',
      agent_name: 'coder',
      agent_role: 'executor',
      status: 'completed',
      diff_files: ['src/app.ts', 'src/util.ts'],
      diff_count: 2,
      diff_stat: '+10 -5',
      summary: 'fixed lint errors',
      worktree: '/tmp/worktree-abc',
      files_created: ['new.ts'],
      files_modified: ['app.ts'],
      files_deleted: ['old.ts'],
    })
    expect(result).toEqual({
      thread_id: 't-1',
      agent_name: 'coder',
      agent_role: 'executor',
      status: 'completed',
      diff_files: ['src/app.ts', 'src/util.ts'],
      diff_count: 2,
      diff_stat: '+10 -5',
      summary: 'fixed lint errors',
      worktree: '/tmp/worktree-abc',
      files_created: ['new.ts'],
      files_modified: ['app.ts'],
      files_deleted: ['old.ts'],
    })
  })

  it('returns undefined for optional fields when missing', () => {
    const result = normalizeRunArtifact({ thread_id: 't-1' })
    expect(result).toEqual({
      thread_id: 't-1',
      agent_name: '',
      agent_role: '',
      status: '',
      diff_files: undefined,
      diff_count: undefined,
      diff_stat: undefined,
      summary: undefined,
      worktree: undefined,
      files_created: undefined,
      files_modified: undefined,
      files_deleted: undefined,
    })
  })

  it('returns undefined for diff_files when array is empty', () => {
    const result = normalizeRunArtifact({ thread_id: 't-1', diff_files: [] })
    expect(result?.diff_files).toBeUndefined()
  })
})

describe('extractRecentFailedValidation', () => {
  it('returns null for empty events', () => {
    expect(extractRecentFailedValidation('sess-1', [])).toBeNull()
  })

  it('returns null when no failed validation events exist', () => {
    const events: SessionEvent[] = [
      { type: 'run.report', data: { validation: { status: 'passed' } } },
      { type: 'run.artifact', data: { artifact_type: 'validation_evidence', status: 'passed' } },
    ]
    expect(extractRecentFailedValidation('sess-1', events)).toBeNull()
  })

  it('extracts failed validation from run.report (most recent first)', () => {
    const events: SessionEvent[] = [
      { type: 'run.report', data: { validation: { status: 'passed' } } },
      { type: 'run.report', data: { run_id: 'run-1', validation: { status: 'failed', message: 'older failure' } } },
      { type: 'run.report', data: { run_id: 'run-2', validation: { status: 'failed', message: 'newer failure' } } },
    ]
    const result = extractRecentFailedValidation('sess-1', events)
    expect(result).toEqual({
      sessionId: 'sess-1',
      runId: 'run-2',
      status: 'failed',
      command: undefined,
      summary: 'newer failure',
    })
  })

  it('extracts failed validation from run.artifact with validation_evidence type', () => {
    const events: SessionEvent[] = [
      {
        type: 'run.artifact',
        thread_id: 'thr-1',
        data: {
          artifact_type: 'validation_evidence',
          status: 'Failed',
          summary: 'lint errors',
          next_action: 'fix eslint',
        },
      },
    ]
    const result = extractRecentFailedValidation('sess-1', events)
    expect(result).toEqual({
      sessionId: 'sess-1',
      runId: 'thr-1',
      status: 'failed',
      command: undefined,
      summary: 'lint errors',
    })
  })

  it('ignores run.artifact with non-validation_evidence artifact_type', () => {
    const events: SessionEvent[] = [
      {
        type: 'run.artifact',
        data: { artifact_type: 'other', status: 'failed' },
      },
    ]
    expect(extractRecentFailedValidation('sess-1', events)).toBeNull()
  })

  it('falls back to thread_id when run_id is missing', () => {
    const events: SessionEvent[] = [
      { type: 'run.report', thread_id: 'thr-1', data: { validation: { status: 'failed' } } },
    ]
    const result = extractRecentFailedValidation('sess-1', events)
    expect(result?.runId).toBe('thr-1')
  })
})

describe('firstValidationCommand', () => {
  it('returns undefined for empty object', () => {
    expect(firstValidationCommand({})).toBeUndefined()
  })

  it('returns first failed command from results array', () => {
    const value = {
      results: [
        { status: 'passed', command: 'npm test' },
        { status: 'failed', command: 'npm run lint' },
      ],
    }
    expect(firstValidationCommand(value)).toBe('npm run lint')
  })

  it('returns first command with no status (treated as failed)', () => {
    const value = {
      executed: [{ command: 'go test ./...' }],
    }
    expect(firstValidationCommand(value)).toBe('go test ./...')
  })

  it('skips passed commands', () => {
    const value = {
      results: [
        { status: 'passed', command: 'npm test' },
        { status: 'passed', command: 'npm run build' },
      ],
    }
    expect(firstValidationCommand(value)).toBeUndefined()
  })

  it('checks results, executed, recommended keys in order', () => {
    expect(firstValidationCommand({ results: [{ status: 'failed', command: 'from-results' }] })).toBe('from-results')
    expect(firstValidationCommand({ executed: [{ status: 'failed', command: 'from-executed' }] })).toBe('from-executed')
    expect(firstValidationCommand({ recommended: [{ status: 'failed', command: 'from-recommended' }] })).toBe('from-recommended')
  })

  it('skips items without command', () => {
    const value = {
      results: [{ status: 'failed' }, { status: 'failed', command: 'has-command' }],
    }
    expect(firstValidationCommand(value)).toBe('has-command')
  })
})

describe('asRecord', () => {
  it('returns object as-is when it is a record', () => {
    const obj = { a: 1 }
    expect(asRecord(obj)).toBe(obj)
  })

  it('returns empty object for null, undefined, primitives, arrays', () => {
    expect(asRecord(null)).toEqual({})
    expect(asRecord(undefined)).toEqual({})
    expect(asRecord('string')).toEqual({})
    expect(asRecord(42)).toEqual({})
    expect(asRecord([1, 2])).toEqual({})
  })
})

describe('stringValue', () => {
  it('returns string as-is', () => {
    expect(stringValue('hello')).toBe('hello')
  })

  it('returns empty string for null and undefined', () => {
    expect(stringValue(null)).toBe('')
    expect(stringValue(undefined)).toBe('')
  })

  it('coerces non-string to string', () => {
    expect(stringValue(42)).toBe('42')
    expect(stringValue(true)).toBe('true')
  })
})

describe('numberValue', () => {
  it('returns finite number as-is', () => {
    expect(numberValue(42)).toBe(42)
    expect(numberValue('3.14')).toBe(3.14)
  })

  it('returns 0 for non-finite values', () => {
    expect(numberValue('abc')).toBe(0)
    expect(numberValue(NaN)).toBe(0)
    expect(numberValue(Infinity)).toBe(0)
    expect(numberValue(undefined)).toBe(0)
  })

  it('returns 0 for null (Number(null) === 0 is JS standard behavior)', () => {
    expect(numberValue(null)).toBe(0)
  })
})

describe('optionalNumber', () => {
  it('returns finite number as-is', () => {
    expect(optionalNumber(42)).toBe(42)
    expect(optionalNumber('3.14')).toBe(3.14)
  })

  it('returns undefined for non-finite values', () => {
    expect(optionalNumber('abc')).toBeUndefined()
    expect(optionalNumber(NaN)).toBeUndefined()
    expect(optionalNumber(Infinity)).toBeUndefined()
    expect(optionalNumber(undefined)).toBeUndefined()
  })

  it('returns 0 for null (Number(null) === 0 is JS standard behavior)', () => {
    expect(optionalNumber(null)).toBe(0)
  })
})

describe('stringArray', () => {
  it('returns undefined for non-array values', () => {
    expect(stringArray(null)).toBeUndefined()
    expect(stringArray(undefined)).toBeUndefined()
    expect(stringArray('string')).toBeUndefined()
    expect(stringArray({ a: 1 })).toBeUndefined()
    expect(stringArray(42)).toBeUndefined()
  })

  it('returns undefined for empty array', () => {
    expect(stringArray([])).toBeUndefined()
  })

  it('filters out empty strings and null/undefined items', () => {
    expect(stringArray(['', null, undefined, 'valid'])).toEqual(['valid'])
  })

  it('keeps whitespace strings and coerces non-string items', () => {
    expect(stringArray(['  ', 42, 'valid'])).toEqual(['  ', '42', 'valid'])
  })

  it('returns string array when all items are valid strings', () => {
    expect(stringArray(['a.ts', 'b.ts', 'c.ts'])).toEqual(['a.ts', 'b.ts', 'c.ts'])
  })
})
