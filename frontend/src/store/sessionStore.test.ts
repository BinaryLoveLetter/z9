import { describe, it, expect, beforeEach } from 'vitest'
import { useSessionStore } from './sessionStore'
import { useChatStore } from './chatStore'
import type { Session } from '../types/session'

// Polyfill window for Node test environment (setCurrentSession accesses window.__sseController)
if (typeof globalThis.window === 'undefined') {
  (globalThis as Record<string, unknown>).window = {}
}

function makeSession(id: string, title: string, modelId = ''): Session {
  return { id, title, modelId, workingDir: '', pinned: false, archived: false, messageCount: 0, lastOpenedAt: '', createdAt: '2026-01-01', updatedAt: '2026-01-01' }
}

beforeEach(() => {
  useSessionStore.setState({ sessions: [], currentSessionId: null })
  useChatStore.setState({ messages: [], running: false, streaming: false, curReq: null })
})

describe('sessionStore addSession', () => {
  it('prepends new session to list', () => {
    useSessionStore.getState().addSession(makeSession('s1', 'First'))
    useSessionStore.getState().addSession(makeSession('s2', 'Second'))
    const sessions = useSessionStore.getState().sessions
    expect(sessions).toHaveLength(2)
    expect(sessions[0].id).toBe('s2')
    expect(sessions[1].id).toBe('s1')
  })
})

describe('sessionStore setSessions', () => {
  it('replaces sessions list', () => {
    useSessionStore.getState().setSessions([makeSession('a', 'A'), makeSession('b', 'B')])
    expect(useSessionStore.getState().sessions).toHaveLength(2)
  })

  it('keeps currentSessionId when the loaded page does not include it', () => {
    useSessionStore.setState({ currentSessionId: 'old' })
    useSessionStore.getState().setSessions([makeSession('new', 'New')])
    expect(useSessionStore.getState().currentSessionId).toBe('old')
  })

})

describe('sessionStore setCurrentSession', () => {
  it('sets currentSessionId', () => {
    useSessionStore.getState().setCurrentSession('s1')
    expect(useSessionStore.getState().currentSessionId).toBe('s1')
  })

  it('clears chat messages on session switch', () => {
    useChatStore.getState().addMessage({ id: '1', role: 'user', content: 'hello' })
    expect(useChatStore.getState().messages).toHaveLength(1)
    useSessionStore.getState().setCurrentSession('s1')
    expect(useChatStore.getState().messages).toHaveLength(0)
  })

  it('keeps chat messages when selecting the current session again', () => {
    useSessionStore.setState({ currentSessionId: 's1' })
    useChatStore.getState().addMessage({ id: '1', role: 'assistant', content: 'restored report' })
    useSessionStore.getState().setCurrentSession('s1')
    expect(useChatStore.getState().messages).toHaveLength(1)
    expect(useChatStore.getState().messages[0].content).toBe('restored report')
  })

  it('resets running state on session switch', () => {
    useChatStore.getState().setRunning(true)
    useChatStore.getState().setStreaming(true)
    useSessionStore.getState().setCurrentSession('s1')
    expect(useChatStore.getState().running).toBe(false)
    expect(useChatStore.getState().streaming).toBe(false)
  })
})

describe('sessionStore rememberCurrentSession', () => {
  it('sets currentSessionId without clearing chat', () => {
    useChatStore.getState().addMessage({ id: '1', role: 'user', content: 'hello' })
    useSessionStore.getState().rememberCurrentSession('s1')
    expect(useSessionStore.getState().currentSessionId).toBe('s1')
    expect(useChatStore.getState().messages).toHaveLength(1)
  })

  it('sets null', () => {
    useSessionStore.getState().rememberCurrentSession(null)
    expect(useSessionStore.getState().currentSessionId).toBeNull()
  })
})

describe('sessionStore updateSession', () => {
  it('updates matching session fields', () => {
    useSessionStore.getState().setSessions([makeSession('s1', 'Old Title')])
    useSessionStore.getState().updateSession('s1', { title: 'New Title' })
    expect(useSessionStore.getState().sessions[0].title).toBe('New Title')
  })

  it('updates modelId', () => {
    useSessionStore.getState().setSessions([makeSession('s1', 'S1')])
    useSessionStore.getState().updateSession('s1', { modelId: 'deepseek-v4-pro' })
    expect(useSessionStore.getState().sessions[0].modelId).toBe('deepseek-v4-pro')
  })

  it('does not affect other sessions', () => {
    useSessionStore.getState().setSessions([makeSession('s1', 'S1'), makeSession('s2', 'S2')])
    useSessionStore.getState().updateSession('s1', { title: 'Changed' })
    expect(useSessionStore.getState().sessions[1].title).toBe('S2')
  })

  it('does nothing for non-existent session', () => {
    useSessionStore.getState().setSessions([makeSession('s1', 'S1')])
    useSessionStore.getState().updateSession('missing', { title: 'Changed' })
    expect(useSessionStore.getState().sessions[0].title).toBe('S1')
  })
})
