import { describe, it, expect } from 'vitest'
import { buildHealthSummary, buildNextStep, buildReleaseSummary, gitDirtyCount, gitStagedCount, gitUntrackedCount } from './healthUtils'
import type { HealthData, ReleaseSummary } from './healthTypes'
import type { TranslationKey } from '../../i18n'

const t = (key: TranslationKey) => key

const emptyRelease: ReleaseSummary = { total: 0, pending: 0, running: 0, passed: 0, failed: 0, skipped: 0, overall: 'none' }

describe('gitDirtyCount', () => {
  it('returns dirty_files when present', () => {
    expect(gitDirtyCount({ dirty_files: 5 } as any)).toBe(5)
  })

  it('falls back to dirty', () => {
    expect(gitDirtyCount({ dirty: 3 } as any)).toBe(3)
  })

  it('returns 0 for undefined', () => {
    expect(gitDirtyCount(undefined)).toBe(0)
  })
})

describe('gitStagedCount', () => {
  it('returns staged_files', () => {
    expect(gitStagedCount({ staged_files: 2 } as any)).toBe(2)
  })

  it('falls back to staged', () => {
    expect(gitStagedCount({ staged: 4 } as any)).toBe(4)
  })
})

describe('gitUntrackedCount', () => {
  it('returns untracked_files', () => {
    expect(gitUntrackedCount({ untracked_files: 1 } as any)).toBe(1)
  })
})

describe('buildReleaseSummary', () => {
  it('returns none for empty runs', () => {
    const s = buildReleaseSummary([], t)
    expect(s.total).toBe(0)
    expect(s.overall).toBe('health.release.none')
  })

  it('returns passed when all pass', () => {
    const s = buildReleaseSummary([
      { definition: { id: 'a', title: 'A', kind: 'action', description: '', required: true }, status: 'passed', duration: 1 },
    ] as any, t)
    expect(s.passed).toBe(1)
    expect(s.overall).toBe('health.release.passed')
  })

  it('returns failed when any fail', () => {
    const s = buildReleaseSummary([
      { definition: { id: 'a', title: 'A', kind: 'action', description: '', required: true }, status: 'passed', duration: 1 },
      { definition: { id: 'b', title: 'B', kind: 'action', description: '', required: true }, status: 'failed', duration: 1 },
    ] as any, t)
    expect(s.failed).toBe(1)
    expect(s.overall).toBe('health.release.failed')
  })

  it('returns pending when any pending', () => {
    const s = buildReleaseSummary([
      { definition: { id: 'a', title: 'A', kind: 'action', description: '', required: true }, status: 'pending', duration: 0 },
    ] as any, t)
    expect(s.pending).toBe(1)
    expect(s.overall).toBe('health.release.pending')
  })
})

describe('buildHealthSummary', () => {
  it('returns A grade for clean state', () => {
    const summary = buildHealthSummary(null, emptyRelease, t)
    expect(summary.score).toBe(100)
    expect(summary.grade).toBe('A')
  })

  it('returns lower score for LSP errors', () => {
    const data: HealthData = { lsp: { error_count: 3, warning_count: 0, active_servers: 1 } }
    const summary = buildHealthSummary(data, emptyRelease, t)
    expect(summary.score).toBe(55) // 100 - 3*15
    expect(summary.grade).toBe('C')
  })

  it('returns D grade for many errors', () => {
    const data: HealthData = { lsp: { error_count: 10, warning_count: 10, active_servers: 1 } }
    const summary = buildHealthSummary(data, emptyRelease, t)
    expect(summary.score).toBe(0) // clamped to 0
    expect(summary.grade).toBe('D')
  })

  it('includes release penalty for failed checks', () => {
    const release: ReleaseSummary = { ...emptyRelease, failed: 1, total: 1 }
    const summary = buildHealthSummary(null, release, t)
    expect(summary.score).toBe(88) // 100 - 12
  })
})

describe('buildNextStep', () => {
  it('prioritizes release failures', () => {
    const release: ReleaseSummary = { ...emptyRelease, failed: 1 }
    expect(buildNextStep(null, release, t)).toBe('health.next.releaseFailed')
  })

  it('prioritizes LSP errors over git dirty', () => {
    const data: HealthData = { lsp: { error_count: 1, warning_count: 0, active_servers: 1 }, git: { branch: 'main', dirty: 1 } }
    expect(buildNextStep(data, emptyRelease, t)).toBe('health.next.lspErrors')
  })

  it('reports git dirty when no errors', () => {
    const data: HealthData = { git: { branch: 'main', dirty: 3 } }
    expect(buildNextStep(data, emptyRelease, t)).toBe('health.next.gitDirty')
  })

  it('reports stable when everything is clean', () => {
    expect(buildNextStep(null, emptyRelease, t)).toBe('health.next.stable')
  })
})
