import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { formatSessionModelLabel, getSessionSearchText, groupSessionsByDate, selectAutoRestoreSessionId } from './LeftTree'
import type { Session } from '../../types/session'
import type { TranslationKey } from '../../i18n'

const t = (key: TranslationKey) => key

function makeSession(id: string, updatedAt: string): Session {
  return {
    id,
    title: `Session ${id}`,
    modelId: '',
    workingDir: '',
    pinned: false,
    archived: false,
    messageCount: 0,
    lastOpenedAt: '',
    createdAt: updatedAt,
    updatedAt,
  }
}

describe('groupSessionsByDate', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-05-30T12:00:00Z'))
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('groups today sessions', () => {
    const sessions = [makeSession('s1', '2026-05-30T10:00:00Z')]
    const groups = groupSessionsByDate(sessions, t)
    expect(groups).toHaveLength(1)
    expect(groups[0].key).toBe('today')
    expect(groups[0].sessions).toHaveLength(1)
  })

  it('groups yesterday sessions', () => {
    const sessions = [makeSession('s1', '2026-05-29T10:00:00Z')]
    const groups = groupSessionsByDate(sessions, t)
    expect(groups).toHaveLength(1)
    expect(groups[0].key).toBe('yesterday')
  })

  it('groups this week sessions', () => {
    const sessions = [makeSession('s1', '2026-05-27T10:00:00Z')]
    const groups = groupSessionsByDate(sessions, t)
    expect(groups).toHaveLength(1)
    expect(groups[0].key).toBe('thisWeek')
  })

  it('groups older sessions', () => {
    const sessions = [makeSession('s1', '2026-05-20T10:00:00Z')]
    const groups = groupSessionsByDate(sessions, t)
    expect(groups).toHaveLength(1)
    expect(groups[0].key).toBe('older')
  })

  it('creates multiple groups for mixed dates', () => {
    const sessions = [
      makeSession('s1', '2026-05-30T10:00:00Z'),
      makeSession('s2', '2026-05-29T10:00:00Z'),
      makeSession('s3', '2026-05-20T10:00:00Z'),
    ]
    const groups = groupSessionsByDate(sessions, t)
    expect(groups).toHaveLength(3)
    expect(groups.map((g) => g.key)).toEqual(['today', 'yesterday', 'older'])
  })

  it('skips empty groups', () => {
    const sessions = [makeSession('s1', '2026-05-30T10:00:00Z'), makeSession('s2', '2026-05-20T10:00:00Z')]
    const groups = groupSessionsByDate(sessions, t)
    expect(groups).toHaveLength(2)
    expect(groups[0].key).toBe('today')
    expect(groups[1].key).toBe('older')
  })

  it('returns empty array for no sessions', () => {
    expect(groupSessionsByDate([], t)).toHaveLength(0)
  })

  it('uses translation function for labels', () => {
    const mockT = (key: TranslationKey) => `translated:${key}`
    const sessions = [makeSession('s1', '2026-05-30T10:00:00Z')]
    const groups = groupSessionsByDate(sessions, mockT)
    expect(groups[0].label).toBe('translated:sidebar.today')
  })

  it('falls back to createdAt when updatedAt is empty', () => {
    const sessions = [{ ...makeSession('s1', ''), createdAt: '2026-05-30T10:00:00Z', updatedAt: '' }]
    const groups = groupSessionsByDate(sessions, t)
    expect(groups).toHaveLength(1)
    expect(groups[0].key).toBe('today')
  })
})

describe('formatSessionModelLabel', () => {
  it('keeps the provider and family segments for long model ids', () => {
    expect(formatSessionModelLabel('claude-sonnet-4-20250514')).toBe('claude-sonnet')
  })

  it('ignores empty model segments', () => {
    expect(formatSessionModelLabel('openai--gpt-5')).toBe('openai-gpt')
  })

  it('returns empty string for empty model ids', () => {
    expect(formatSessionModelLabel('')).toBe('')
  })
})

describe('getSessionSearchText', () => {
  it('matches sessions by title and model id', () => {
    const session = {
      ...makeSession('s1', '2026-05-30T10:00:00Z'),
      title: 'Acceptance Smoke',
      modelId: 'claude-sonnet-4-20250514',
    }
    expect(getSessionSearchText(session)).toBe('acceptance smoke claude-sonnet-4-20250514')
  })

  it('skips empty fields', () => {
    const session = { ...makeSession('s1', '2026-05-30T10:00:00Z'), title: '', modelId: '' }
    expect(getSessionSearchText(session)).toBe('')
  })
})

describe('selectAutoRestoreSessionId', () => {
  it('does not restore when the current session is already visible', () => {
    expect(selectAutoRestoreSessionId('s1', [makeSession('s1', '2026-05-30T10:00:00Z')], makeSession('s2', '2026-05-30T11:00:00Z'))).toBeNull()
  })

  it('restores the backend current session when local current is missing or stale', () => {
    expect(selectAutoRestoreSessionId('missing', [makeSession('s1', '2026-05-30T10:00:00Z')], makeSession('s2', '2026-05-30T11:00:00Z'))).toBe('s2')
    expect(selectAutoRestoreSessionId(null, [], makeSession('s3', '2026-05-30T11:00:00Z'))).toBe('s3')
  })

  it('does nothing without a backend current session', () => {
    expect(selectAutoRestoreSessionId(null, [], null)).toBeNull()
  })
})
