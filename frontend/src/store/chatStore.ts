import { create } from 'zustand'

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant' | 'system' | 'tool' | 'tool_result' | 'error'
  content: string
  isStreaming?: boolean
  timestamp?: number
  toolName?: string
  toolInput?: Record<string, unknown>
  toolResult?: string
  isError?: boolean
  turnNumber?: number
}

interface ChatState {
  messages: ChatMessage[]
  input: string
  running: boolean
  streaming: boolean
  curReq: string | null
  turnCount: number
  activeGoalId: string | null
  addMessage: (msg: ChatMessage) => void
  updateLastMessage: (content: string) => void
  appendToLastMessage: (text: string) => void
  setInput: (text: string) => void
  setRunning: (v: boolean) => void
  setStreaming: (v: boolean) => void
  setCurReq: (id: string | null) => void
  setTurnCount: (n: number) => void
  setActiveGoalId: (id: string | null) => void
  clearMessages: () => void
}

let msgId = 0
const nextId = () => `msg-${++msgId}`

export const useChatStore = create<ChatState>((set) => ({
  messages: [],
  input: '',
  running: false,
  streaming: false,
  curReq: null,
  turnCount: 0,
  activeGoalId: null,
  addMessage: (msg) =>
    set((s) => ({ messages: [...s.messages, { ...msg, id: msg.id || nextId(), timestamp: Date.now() }] })),
  updateLastMessage: (content) =>
    set((s) => {
      const msgs = [...s.messages]
      if (msgs.length > 0) {
        msgs[msgs.length - 1] = { ...msgs[msgs.length - 1], content }
      }
      return { messages: msgs }
    }),
  appendToLastMessage: (text) =>
    set((s) => {
      const msgs = [...s.messages]
      if (msgs.length > 0) {
        const last = msgs[msgs.length - 1]
        msgs[msgs.length - 1] = { ...last, content: last.content + text, isStreaming: true }
      } else {
        msgs.push({ id: nextId(), role: 'assistant', content: text, isStreaming: true })
      }
      return { messages: msgs }
    }),
  setInput: (text) => set({ input: text }),
  setRunning: (v) => set({ running: v }),
  setStreaming: (v) => set({ streaming: v }),
  setCurReq: (id) => set({ curReq: id }),
  setTurnCount: (n) => set({ turnCount: n }),
  setActiveGoalId: (id) => set({ activeGoalId: id }),
  clearMessages: () => set({ messages: [] }),
}))
