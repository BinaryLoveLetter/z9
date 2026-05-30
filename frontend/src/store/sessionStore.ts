import { create } from 'zustand'
import { useChatStore } from './chatStore'
import type { Session } from '../types/session'
import { readString, writeString } from '../utils/storage'

const CURRENT_SESSION_KEY = 'alaric-current-session'

interface SessionState {
  sessions: Session[]
  currentSessionId: string | null
  setSessions: (sessions: Session[]) => void
  setCurrentSession: (id: string | null) => void
  rememberCurrentSession: (id: string | null) => void
  addSession: (s: Session) => void
  updateSession: (id: string, patch: Partial<Session>) => void
}

export const useSessionStore = create<SessionState>((set) => ({
  sessions: [],
  currentSessionId: readStoredSessionId(),
  setSessions: (sessions) => set((state) => {
    const currentSessionStillExists = state.currentSessionId && sessions.some((session) => session.id === state.currentSessionId)
    if (!currentSessionStillExists && state.currentSessionId) {
      writeString(CURRENT_SESSION_KEY, '')
    }
    return { sessions, currentSessionId: currentSessionStillExists ? state.currentSessionId : null }
  }),
  setCurrentSession: (id) => {
    writeString(CURRENT_SESSION_KEY, id || '')
    set({ currentSessionId: id })
    // Abort any running request and clear messages when switching sessions
    const chat = useChatStore.getState()
    if (chat.running) {
      const ctrl = (window as unknown as Record<string, unknown>).__sseController as AbortController | undefined
      if (ctrl) ctrl.abort()
    }
    chat.clearMessages()
    chat.setRunning(false)
    chat.setStreaming(false)
    chat.setCurReq(null)
  },
  rememberCurrentSession: (id) => {
    writeString(CURRENT_SESSION_KEY, id || '')
    set({ currentSessionId: id })
  },
  addSession: (s) => set((state) => ({ sessions: [s, ...state.sessions] })),
  updateSession: (id, patch) => set((state) => ({
    sessions: state.sessions.map((s) => s.id === id ? { ...s, ...patch } : s),
  })),
}))

function readStoredSessionId() {
  const id = readString(CURRENT_SESSION_KEY).trim()
  return id || null
}
