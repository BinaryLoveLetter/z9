import { create } from 'zustand'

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
  setCurrentSession: (id: string) => void
  addSession: (s: Session) => void
}

export const useSessionStore = create<SessionState>((set) => ({
  sessions: [],
  currentSessionId: null,
  setSessions: (sessions) => set({ sessions }),
  setCurrentSession: (id) => set({ currentSessionId: id }),
  addSession: (s) => set((state) => ({ sessions: [s, ...state.sessions] })),
}))
