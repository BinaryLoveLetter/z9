import { describe, expect, it } from 'vitest'
import type { Session } from '../../types/session'
import { getVisibleSessionTabs } from './SessionTabs'

function session(id: string): Session {
  return {
    id,
    title: `Session ${id}`,
    modelId: 'deepseek-v4-flash',
    workingDir: '',
    pinned: false,
    archived: false,
    messageCount: 0,
    lastOpenedAt: '',
    createdAt: '',
    updatedAt: '',
  }
}

describe('getVisibleSessionTabs', () => {
  it('keeps the current session visible before recent sessions', () => {
    const sessions = ['s1', 's2', 's3', 's4', 's5'].map(session)

    expect(getVisibleSessionTabs(sessions, 's5').map((item) => item.id)).toEqual(['s5', 's1', 's2', 's3'])
  })

  it('uses recent sessions when there is no current session', () => {
    const sessions = ['s1', 's2', 's3', 's4', 's5'].map(session)

    expect(getVisibleSessionTabs(sessions, null).map((item) => item.id)).toEqual(['s1', 's2', 's3', 's4'])
  })

  it('deduplicates the active session when it is already recent', () => {
    const sessions = ['s1', 's2', 's3'].map(session)

    expect(getVisibleSessionTabs(sessions, 's2').map((item) => item.id)).toEqual(['s2', 's1', 's3'])
  })

  it('honors non-positive limits', () => {
    expect(getVisibleSessionTabs([session('s1')], 's1', 0)).toEqual([])
  })
})
