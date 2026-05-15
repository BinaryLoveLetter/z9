import { create } from 'zustand'
import { useChatStore } from './chatStore'

export interface Session {
  id: string
  title: string
  messageCount: number
  createdAt: string
  updatedAt: string
}

interface SessionState {
  sessions: Session[]
  currentSessionId: string | null
  setSessions: (sessions: Session[]) => void
  setCurrentSession: (id: string | null) => void
  addSession: (s: Session) => void
}

export const useSessionStore = create<SessionState>((set) => ({
  sessions: [],
  currentSessionId: null,
  setSessions: (sessions) => set({ sessions }),
  setCurrentSession: (id) => {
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
  addSession: (s) => set((state) => ({ sessions: [s, ...state.sessions] })),
}))
