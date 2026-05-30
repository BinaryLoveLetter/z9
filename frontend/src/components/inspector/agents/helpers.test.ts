import { describe, it, expect } from 'vitest'
import { statusStyle, fmtDuration, allArtifactFiles } from './helpers'

describe('statusStyle', () => {
  it('returns green for completed', () => {
    const s = statusStyle('completed')
    expect(s.bg).toBe('var(--green)')
  })

  it('returns accent for running', () => {
    const s = statusStyle('running')
    expect(s.bg).toBe('var(--accent)')
  })

  it('returns red for failed', () => {
    const s = statusStyle('failed')
    expect(s.bg).toBe('var(--red)')
  })

  it('returns orange for stopped', () => {
    const s = statusStyle('stopped')
    expect(s.bg).toBe('var(--orange)')
  })

  it('returns text2 for unknown', () => {
    const s = statusStyle('unknown')
    expect(s.bg).toBe('var(--text2)')
  })
})

describe('fmtDuration', () => {
  it('formats milliseconds', () => {
    expect(fmtDuration(500)).toBe('500ms')
  })

  it('formats seconds', () => {
    expect(fmtDuration(1500)).toBe('1.5s')
  })

  it('formats minutes', () => {
    expect(fmtDuration(90000)).toBe('1m 30s')
  })

  it('handles zero', () => {
    expect(fmtDuration(0)).toBe('0ms')
  })
})

describe('allArtifactFiles', () => {
  it('returns files_modified when present', () => {
    expect(allArtifactFiles({ thread_id: 't1', agent_name: 'a', agent_role: 'worker', status: 'completed', diff_count: 0, duration_ms: 0, tool_calls: 0, files_modified: ['a.go', 'b.go'] })).toEqual(['a.go', 'b.go'])
  })

  it('falls back to diff_files', () => {
    expect(allArtifactFiles({ thread_id: 't1', agent_name: 'a', agent_role: 'worker', status: 'completed', diff_count: 0, duration_ms: 0, tool_calls: 0, diff_files: ['c.ts'] })).toEqual(['c.ts'])
  })

  it('returns empty for no files', () => {
    expect(allArtifactFiles({ thread_id: 't1', agent_name: 'a', agent_role: 'worker', status: 'completed', diff_count: 0, duration_ms: 0, tool_calls: 0 })).toEqual([])
  })
})
