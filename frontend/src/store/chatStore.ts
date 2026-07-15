import { create } from 'zustand'

export interface ChatAction {
  label: string
  tab: string
}

export interface ChatMessage {
  id: string
  role: 'user' | 'assistant' | 'system' | 'tool' | 'tool_result' | 'error'
  content: string
  thinking?: string  // Model thinking/reasoning content
  actions?: ChatAction[]
  images?: ChatImageAttachment[]
  isStreaming?: boolean
  timestamp?: number
  toolName?: string
  toolInput?: Record<string, unknown>
  toolResult?: string
  toolError?: string
  isError?: boolean
  turnNumber?: number
  runId?: string
  requestId?: string
  toolCallId?: string
  runStatus?: string
  statusMessage?: string
}

interface ChatState {
  messages: ChatMessage[]
  attachments: ChatImageAttachment[]
  input: string
  running: boolean
  streaming: boolean
  curReq: string | null
  turnCount: number
  tokensUsed: number
  activeGoalId: string | null
  inputHistory: string[]
  historyIndex: number
  addMessage: (msg: ChatMessage) => void
  updateLastMessage: (content: string) => void
  appendToLastMessage: (text: string) => void
  setAttachments: (attachments: ChatImageAttachment[]) => void
  addAttachments: (attachments: ChatImageAttachment[]) => void
  removeAttachment: (id: string) => void
  clearAttachments: () => void
  setInput: (text: string) => void
  setRunning: (v: boolean) => void
  setStreaming: (v: boolean) => void
  setCurReq: (id: string | null) => void
  setTurnCount: (n: number) => void
  setTokensUsed: (n: number) => void
  setActiveGoalId: (id: string | null) => void
  clearMessages: () => void
  recallLastUserMessage: () => string | null
  pushHistory: (text: string) => void
  historyUp: () => string | null
  historyDown: () => string | null
}

export interface ChatImageAttachment {
  id?: string
  url: string
  detail?: 'low' | 'high' | 'auto'
  name?: string
}

let msgId = 0
const nextId = () => `msg-${++msgId}`

export const useChatStore = create<ChatState>((set, get) => ({
  messages: [],
  attachments: [],
  input: '',
  running: false,
  streaming: false,
  curReq: null,
  turnCount: 0,
  tokensUsed: 0,
  activeGoalId: null,
  inputHistory: [],
  historyIndex: -1,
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
      const msgs = s.messages
      if (msgs.length > 0) {
        // Only update the last message, don't copy entire array
        const last = msgs[msgs.length - 1]
        const updated = { ...last, content: last.content + text, isStreaming: true }
        return { messages: [...msgs.slice(0, -1), updated] }
      } else {
        return { messages: [...msgs, { id: nextId(), role: 'assistant', content: text, isStreaming: true }] }
      }
    }),
  setAttachments: (attachments) => set({ attachments }),
  addAttachments: (attachments) => set((s) => ({ attachments: [...s.attachments, ...attachments] })),
  removeAttachment: (id) => set((s) => ({ attachments: s.attachments.filter((item) => item.id !== id) })),
  clearAttachments: () => set({ attachments: [] }),
  setInput: (text) => set({ input: text }),
  setRunning: (v) => set({ running: v }),
  setStreaming: (v) => set({ streaming: v }),
  setCurReq: (id) => set({ curReq: id }),
  setTurnCount: (n) => set({ turnCount: n }),
  setTokensUsed: (n) => set({ tokensUsed: n }),
  setActiveGoalId: (id) => set({ activeGoalId: id }),
  clearMessages: () => set({ messages: [] }),
  recallLastUserMessage: () => {
    const msgs = get().messages
    for (let i = msgs.length - 1; i >= 0; i--) {
      if (msgs[i].role === 'user') {
        const content = msgs[i].content
        set({ messages: msgs.slice(0, i) })
        return content
      }
    }
    return null
  },
  pushHistory: (text) => {
    if (!text.trim()) return
    const history = get().inputHistory
    const next = [...history.filter((h) => h !== text), text].slice(-50)
    set({ inputHistory: next, historyIndex: -1 })
  },
  historyUp: () => {
    const { inputHistory, historyIndex } = get()
    if (inputHistory.length === 0) return null
    const next = historyIndex < 0 ? inputHistory.length - 1 : Math.max(0, historyIndex - 1)
    set({ historyIndex: next })
    return inputHistory[next]
  },
  historyDown: () => {
    const { inputHistory, historyIndex } = get()
    if (historyIndex < 0) return null
    const next = historyIndex + 1
    if (next >= inputHistory.length) {
      set({ historyIndex: -1 })
      return ''
    }
    set({ historyIndex: next })
    return inputHistory[next]
  },
}))
