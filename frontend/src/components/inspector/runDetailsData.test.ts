import { describe, it, expect } from 'vitest'
import { buildRunDetails, asRecord, sessionEventsSignature, stringValue, type SessionEvent } from './runDetailsData'

describe('stringValue', () => {
  it('returns string as-is', () => {
    expect(stringValue('hello')).toBe('hello')
  })

  it('returns empty string for null/undefined', () => {
    expect(stringValue(null)).toBe('')
    expect(stringValue(undefined)).toBe('')
  })

  it('converts number to string', () => {
    expect(stringValue(42)).toBe('42')
  })
})

describe('asRecord', () => {
  it('returns object as record', () => {
    expect(asRecord({ a: 1 })).toEqual({ a: 1 })
  })

  it('returns empty object for null/undefined', () => {
    expect(asRecord(null)).toEqual({})
    expect(asRecord(undefined)).toEqual({})
  })

  it('returns empty object for array', () => {
    expect(asRecord([1, 2])).toEqual({})
  })

  it('returns empty object for primitive', () => {
    expect(asRecord('string')).toEqual({})
  })
})

describe('sessionEventsSignature', () => {
  it('uses latest_position from the response when present', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'task.run', position: 1, data: { run_id: 'run-1' } },
    ]
    expect(sessionEventsSignature('session-1', events, 8)).toBe('session-1:8:1')
  })

  it('falls back to the last event position', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'task.run', position: 1, data: { run_id: 'run-1' } },
      { id: '2', type: 'run.report', position: 2, data: { run_id: 'run-1' } },
    ]
    expect(sessionEventsSignature('session-1', events)).toBe('session-1:2:2')
  })
})

describe('buildRunDetails', () => {
  it('returns empty array for no events', () => {
    expect(buildRunDetails([])).toEqual([])
  })

  it('ignores non-run events', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'user_message', position: 1, data: {} },
      { id: '2', type: 'agent_message', position: 2, data: {} },
    ]
    expect(buildRunDetails(events)).toEqual([])
  })

  it('groups task.run events by run_id', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'task.run', thread_id: 'run-1', position: 1, data: { run_id: 'run-1', status: 'planning' } },
      { id: '2', type: 'task.run', thread_id: 'run-1', position: 2, data: { run_id: 'run-1', status: 'executing' } },
      { id: '3', type: 'task.run', thread_id: 'run-1', position: 3, data: { run_id: 'run-1', status: 'done' } },
    ]
    const result = buildRunDetails(events)
    expect(result).toHaveLength(1)
    expect(result[0].runId).toBe('run-1')
    expect(result[0].latestStatus).toBe('done')
    expect(result[0].taskEvents).toHaveLength(3)
  })

  it('tracks latestStatus from task.run events', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'task.run', position: 1, data: { run_id: 'r1', status: 'planning' } },
      { id: '2', type: 'task.run', position: 2, data: { run_id: 'r1', status: 'executing' } },
    ]
    const result = buildRunDetails(events)
    expect(result[0].latestStatus).toBe('executing')
  })

  it('sets report from run.report event', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'run.report', thread_id: 'run-1', position: 1, data: { run_id: 'run-1', status: 'done', summary: 'completed' } },
    ]
    const result = buildRunDetails(events)
    expect(result).toHaveLength(1)
    expect(result[0].report?.status).toBe('done')
    expect(result[0].report?.summary).toBe('completed')
    expect(result[0].latestStatus).toBe('done')
  })

  it('maps timeline artifact', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'run.artifact', thread_id: 'run-1', position: 1, data: { run_id: 'run-1', artifact_type: 'timeline', items: [{ kind: 'tool', name: 'bash' }] } },
    ]
    const result = buildRunDetails(events)
    expect(result[0].timeline).toHaveLength(1)
    expect(result[0].timeline?.[0].kind).toBe('tool')
  })

  it('maps diff_summary artifact', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'run.artifact', thread_id: 'run-1', position: 1, data: { run_id: 'run-1', artifact_type: 'diff_summary', files: [{ path: 'a.go', kind: 'modified' }] } },
    ]
    const result = buildRunDetails(events)
    expect(result[0].diffSummary).toHaveLength(1)
    expect(result[0].diffSummary?.[0].path).toBe('a.go')
  })

  it('maps validation_evidence artifact', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'run.artifact', thread_id: 'run-1', position: 1, data: { run_id: 'run-1', artifact_type: 'validation_evidence', status: 'passed', executed: [], recommended: [] } },
    ]
    const result = buildRunDetails(events)
    expect(result[0].validationEvidence?.status).toBe('passed')
  })

  it('maps unified_diff artifact', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'run.artifact', thread_id: 'run-1', position: 1, data: { run_id: 'run-1', artifact_type: 'unified_diff', files: [{ path: 'a.go', source: 'diff' }] } },
    ]
    const result = buildRunDetails(events)
    expect(result[0].unifiedDiff).toHaveLength(1)
  })

  it('separates multiple runs', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'task.run', position: 1, data: { run_id: 'run-1', status: 'done' } },
      { id: '2', type: 'task.run', position: 2, data: { run_id: 'run-2', status: 'failed' } },
    ]
    const result = buildRunDetails(events)
    expect(result).toHaveLength(2)
    expect(result[0].runId).toBe('run-2') // reversed order
    expect(result[1].runId).toBe('run-1')
  })

  it('uses thread_id as fallback for run_id', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'task.run', thread_id: 'thread-abc', position: 1, data: { status: 'done' } },
    ]
    const result = buildRunDetails(events)
    expect(result[0].runId).toBe('thread-abc')
  })

  it('skips events with no run_id or thread_id', () => {
    const events: SessionEvent[] = [
      { id: '1', type: 'task.run', position: 1, data: { status: 'done' } },
    ]
    const result = buildRunDetails(events)
    expect(result).toHaveLength(0)
  })
})
