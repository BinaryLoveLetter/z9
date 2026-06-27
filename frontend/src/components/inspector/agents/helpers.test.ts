import { describe, it, expect } from 'vitest'
import { statusStyle, fmtDuration, allArtifactFiles, artifactReviewPresentation, reviewDiffPath, reviewResolutionLabelKey } from './helpers'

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

  it('uses diff_files when files_modified is empty', () => {
    expect(allArtifactFiles({ thread_id: 't1', agent_name: 'a', agent_role: 'worker', status: 'completed', diff_count: 0, duration_ms: 0, tool_calls: 0, files_modified: [], diff_files: ['c.ts'] })).toEqual(['c.ts'])
  })

  it('deduplicates files across artifact fields', () => {
    expect(allArtifactFiles({ thread_id: 't1', agent_name: 'a', agent_role: 'worker', status: 'completed', diff_count: 0, duration_ms: 0, tool_calls: 0, files_created: ['new.go'], files_modified: ['a.go'], files_deleted: ['old.go'], diff_files: ['a.go', 'b.go', 'old.go'] })).toEqual(['new.go', 'a.go', 'old.go', 'b.go'])
  })

  it('includes created and deleted files even when diff_files is missing', () => {
    expect(allArtifactFiles({ thread_id: 't1', agent_name: 'a', agent_role: 'worker', status: 'completed', diff_count: 0, duration_ms: 0, tool_calls: 0, files_created: ['new.go'], files_deleted: ['old.go'] })).toEqual(['new.go', 'old.go'])
  })

  it('returns empty for no files', () => {
    expect(allArtifactFiles({ thread_id: 't1', agent_name: 'a', agent_role: 'worker', status: 'completed', diff_count: 0, duration_ms: 0, tool_calls: 0 })).toEqual([])
  })
})

describe('reviewDiffPath', () => {
  it('encodes all query parameters', () => {
    const path = reviewDiffPath('session & one', 'thread/one?x=1', 'dir/a file.ts')
    expect(path).toBe('/review/diff?session_id=session+%26+one&thread_id=thread%2Fone%3Fx%3D1&file=dir%2Fa+file.ts')
  })
})

describe('artifactReviewPresentation', () => {
  it('allows direct review and apply for ready artifacts', () => {
    const meta = artifactReviewPresentation({
      thread_id: 't1',
      agent_name: 'a',
      agent_role: 'worker',
      status: 'completed',
      diff_count: 1,
      duration_ms: 0,
      tool_calls: 0,
      worktree: '/tmp/wt',
      review_action: 'open_review',
      review_status: 'ready',
      diff_files: ['a.go'],
    })
    expect(meta.action).toBe('open_review')
    expect(meta.canOpenReview).toBe(true)
    expect(meta.canApply).toBe(true)
    expect(meta.canDiscard).toBe(true)
  })

  it('does not allow direct apply when retained worktree is explicitly false', () => {
    const meta = artifactReviewPresentation({
      thread_id: 't1',
      agent_name: 'a',
      agent_role: 'worker',
      status: 'completed',
      diff_count: 1,
      duration_ms: 0,
      tool_calls: 0,
      worktree: '/tmp/wt',
      worktree_retained: false,
      review_action: 'open_review',
      review_status: 'ready',
      diff_files: ['a.go'],
    })
    expect(meta.action).toBe('none')
    expect(meta.statusKey).toBe('agents.reviewStatusUnavailable')
    expect(meta.canOpenReview).toBe(false)
    expect(meta.canApply).toBe(false)
  })

  it('routes retained worktrees without file lists to manual merge', () => {
    const meta = artifactReviewPresentation({
      thread_id: 't1',
      agent_name: 'a',
      agent_role: 'worker',
      status: 'completed',
      diff_count: 2,
      duration_ms: 0,
      tool_calls: 0,
      worktree: '/tmp/wt',
      review_action: 'open_review',
      review_status: 'ready',
    })
    expect(meta.action).toBe('manual_merge')
    expect(meta.canOpenReview).toBe(true)
    expect(meta.canApply).toBe(false)
    expect(meta.canDiscard).toBe(true)
    expect(meta.canMarkMerged).toBe(true)
  })

  it('keeps manual merge reviewable but blocks direct apply', () => {
    const meta = artifactReviewPresentation({
      thread_id: 't1',
      agent_name: 'a',
      agent_role: 'worker',
      status: 'failed',
      diff_count: 1,
      duration_ms: 0,
      tool_calls: 0,
      worktree: '/tmp/wt',
      review_action: 'manual_merge',
      review_status: 'manual_review',
      diff_files: ['a.go'],
    })
    expect(meta.action).toBe('manual_merge')
    expect(meta.canOpenReview).toBe(true)
    expect(meta.canApply).toBe(false)
    expect(meta.canDiscard).toBe(true)
    expect(meta.canMarkMerged).toBe(true)
  })

  it('allows opening discard-only retained worktrees', () => {
    const meta = artifactReviewPresentation({
      thread_id: 't1',
      agent_name: 'a',
      agent_role: 'worker',
      status: 'completed',
      diff_count: 0,
      duration_ms: 0,
      tool_calls: 0,
      worktree: '/tmp/wt',
      review_action: 'discard',
      review_status: 'manual_review',
    })
    expect(meta.action).toBe('discard')
    expect(meta.canOpenReview).toBe(true)
    expect(meta.canApply).toBe(false)
    expect(meta.canDiscard).toBe(true)
  })

  it('marks legacy diff without worktree as unavailable', () => {
    const meta = artifactReviewPresentation({
      thread_id: 't1',
      agent_name: 'a',
      agent_role: 'worker',
      status: 'completed',
      diff_count: 1,
      duration_ms: 0,
      tool_calls: 0,
      diff_files: ['a.go'],
    })
    expect(meta.action).toBe('none')
    expect(meta.statusKey).toBe('agents.reviewStatusUnavailable')
    expect(meta.canOpenReview).toBe(false)
    expect(meta.canApply).toBe(false)
  })

  it('marks diff count without retained worktree or file list as unavailable', () => {
    const meta = artifactReviewPresentation({
      thread_id: 't1',
      agent_name: 'a',
      agent_role: 'worker',
      status: 'completed',
      diff_count: 1,
      duration_ms: 0,
      tool_calls: 0,
    })
    expect(meta.action).toBe('none')
    expect(meta.statusKey).toBe('agents.reviewStatusUnavailable')
    expect(meta.canOpenReview).toBe(false)
    expect(meta.canApply).toBe(false)
  })

  it('marks applied artifacts as resolved and not actionable', () => {
    const meta = artifactReviewPresentation({
      thread_id: 't1',
      agent_name: 'a',
      agent_role: 'worker',
      status: 'completed',
      diff_count: 1,
      duration_ms: 0,
      tool_calls: 0,
      diff_files: ['a.go'],
      review_status: 'applied',
      review_action: 'none',
    })
    expect(meta.statusKey).toBe('agents.reviewStatusApplied')
    expect(meta.canOpenReview).toBe(false)
    expect(meta.canApply).toBe(false)
    expect(meta.canDiscard).toBe(false)
  })

  it('marks discarded artifacts as resolved and not actionable', () => {
    const meta = artifactReviewPresentation({
      thread_id: 't1',
      agent_name: 'a',
      agent_role: 'worker',
      status: 'completed',
      diff_count: 1,
      duration_ms: 0,
      tool_calls: 0,
      diff_files: ['a.go'],
      review_status: 'discarded',
      review_action: 'none',
    })
    expect(meta.statusKey).toBe('agents.reviewStatusDiscarded')
    expect(meta.canOpenReview).toBe(false)
    expect(meta.canApply).toBe(false)
    expect(meta.canDiscard).toBe(false)
  })

  it('marks manually merged artifacts as resolved and not actionable', () => {
    const meta = artifactReviewPresentation({
      thread_id: 't1',
      agent_name: 'a',
      agent_role: 'worker',
      status: 'completed',
      diff_count: 1,
      duration_ms: 0,
      tool_calls: 0,
      diff_files: ['a.go'],
      review_status: 'manual_merged',
      review_action: 'none',
    })
    expect(meta.statusKey).toBe('agents.reviewStatusManualMerged')
    expect(meta.canOpenReview).toBe(false)
    expect(meta.canApply).toBe(false)
    expect(meta.canDiscard).toBe(false)
    expect(meta.canMarkMerged).toBe(false)
  })
})

describe('reviewResolutionLabelKey', () => {
  it('maps review resolution actions to translation keys', () => {
    expect(reviewResolutionLabelKey('apply')).toBe('agents.reviewResolutionApplied')
    expect(reviewResolutionLabelKey('discard')).toBe('agents.reviewResolutionDiscarded')
    expect(reviewResolutionLabelKey('manual_merge')).toBe('agents.reviewResolutionManualMerged')
    expect(reviewResolutionLabelKey('unknown')).toBe('agents.reviewResolutionResolved')
  })
})
