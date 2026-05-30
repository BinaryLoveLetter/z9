import { describe, it, expect, beforeEach } from 'vitest'
import { useChatStore } from './chatStore'

beforeEach(() => {
  useChatStore.setState({
    messages: [],
    attachments: [],
    input: '',
    running: false,
    streaming: false,
    curReq: null,
    turnCount: 0,
    tokensUsed: 0,
    activeGoalId: null,
  })
})

describe('chatStore messages', () => {
  it('addMessage appends with auto id and timestamp', () => {
    useChatStore.getState().addMessage({ id: '', role: 'user', content: 'hello' })
    const msgs = useChatStore.getState().messages
    expect(msgs).toHaveLength(1)
    expect(msgs[0].content).toBe('hello')
    expect(msgs[0].role).toBe('user')
    expect(msgs[0].id).toBeTruthy()
    expect(msgs[0].timestamp).toBeGreaterThan(0)
  })

  it('addMessage preserves provided id', () => {
    useChatStore.getState().addMessage({ id: 'custom-id', role: 'assistant', content: 'reply' })
    expect(useChatStore.getState().messages[0].id).toBe('custom-id')
  })

  it('updateLastMessage replaces content of last message', () => {
    useChatStore.getState().addMessage({ id: '1', role: 'assistant', content: 'old' })
    useChatStore.getState().updateLastMessage('new')
    expect(useChatStore.getState().messages[0].content).toBe('new')
  })

  it('updateLastMessage does nothing on empty messages', () => {
    useChatStore.getState().updateLastMessage('new')
    expect(useChatStore.getState().messages).toHaveLength(0)
  })

  it('appendToLastMessage appends text to last message', () => {
    useChatStore.getState().addMessage({ id: '1', role: 'assistant', content: 'hello' })
    useChatStore.getState().appendToLastMessage(' world')
    expect(useChatStore.getState().messages[0].content).toBe('hello world')
    expect(useChatStore.getState().messages[0].isStreaming).toBe(true)
  })

  it('appendToLastMessage creates new message if empty', () => {
    useChatStore.getState().appendToLastMessage('streamed')
    const msgs = useChatStore.getState().messages
    expect(msgs).toHaveLength(1)
    expect(msgs[0].content).toBe('streamed')
    expect(msgs[0].role).toBe('assistant')
    expect(msgs[0].isStreaming).toBe(true)
  })

  it('clearMessages removes all messages', () => {
    useChatStore.getState().addMessage({ id: '1', role: 'user', content: 'a' })
    useChatStore.getState().addMessage({ id: '2', role: 'assistant', content: 'b' })
    useChatStore.getState().clearMessages()
    expect(useChatStore.getState().messages).toHaveLength(0)
  })
})

describe('chatStore attachments', () => {
  it('addAttachments adds to existing', () => {
    useChatStore.getState().addAttachments([{ url: 'img1.png' }])
    useChatStore.getState().addAttachments([{ url: 'img2.png' }])
    expect(useChatStore.getState().attachments).toHaveLength(2)
  })

  it('removeAttachment removes by id', () => {
    useChatStore.getState().addAttachments([
      { id: 'a', url: 'img1.png' },
      { id: 'b', url: 'img2.png' },
    ])
    useChatStore.getState().removeAttachment('a')
    expect(useChatStore.getState().attachments).toHaveLength(1)
    expect(useChatStore.getState().attachments[0].id).toBe('b')
  })

  it('clearAttachments removes all', () => {
    useChatStore.getState().addAttachments([{ url: 'img.png' }])
    useChatStore.getState().clearAttachments()
    expect(useChatStore.getState().attachments).toHaveLength(0)
  })
})

describe('chatStore recallLastUserMessage', () => {
  it('returns last user message and removes it from history', () => {
    useChatStore.getState().addMessage({ id: '1', role: 'user', content: 'Q1' })
    useChatStore.getState().addMessage({ id: '2', role: 'assistant', content: 'A1' })
    useChatStore.getState().addMessage({ id: '3', role: 'user', content: 'Q2' })

    const recalled = useChatStore.getState().recallLastUserMessage()
    expect(recalled).toBe('Q2')
    expect(useChatStore.getState().messages).toHaveLength(2)
    expect(useChatStore.getState().messages[1].content).toBe('A1')
  })

  it('returns null when no user messages', () => {
    useChatStore.getState().addMessage({ id: '1', role: 'assistant', content: 'reply' })
    expect(useChatStore.getState().recallLastUserMessage()).toBeNull()
  })

  it('returns null on empty messages', () => {
    expect(useChatStore.getState().recallLastUserMessage()).toBeNull()
  })
})

describe('chatStore simple setters', () => {
  it('setInput updates input', () => {
    useChatStore.getState().setInput('test input')
    expect(useChatStore.getState().input).toBe('test input')
  })

  it('setRunning toggles running', () => {
    useChatStore.getState().setRunning(true)
    expect(useChatStore.getState().running).toBe(true)
    useChatStore.getState().setRunning(false)
    expect(useChatStore.getState().running).toBe(false)
  })

  it('setTurnCount updates turnCount', () => {
    useChatStore.getState().setTurnCount(5)
    expect(useChatStore.getState().turnCount).toBe(5)
  })

  it('setTokensUsed updates tokensUsed', () => {
    useChatStore.getState().setTokensUsed(1234)
    expect(useChatStore.getState().tokensUsed).toBe(1234)
  })
})
