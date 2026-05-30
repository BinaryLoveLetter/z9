import { describe, it, expect } from 'vitest'
import { toSession, type SessionResponse } from './session'

describe('toSession', () => {
  it('maps all fields from response', () => {
    const resp: SessionResponse = {
      id: 'abc-123',
      title: 'My Session',
      model_id: 'deepseek-v4-flash',
      message_count: 5,
      created_at: '2026-05-30',
      updated_at: '2026-05-30',
    }
    const session = toSession(resp)
    expect(session.id).toBe('abc-123')
    expect(session.title).toBe('My Session')
    expect(session.modelId).toBe('deepseek-v4-flash')
    expect(session.messageCount).toBe(5)
    expect(session.createdAt).toBe('2026-05-30')
    expect(session.updatedAt).toBe('2026-05-30')
  })

  it('uses defaults for missing fields', () => {
    const session = toSession({})
    expect(session.id).toBe('')
    expect(session.title).toBe('Untitled')
    expect(session.modelId).toBe('')
    expect(session.messageCount).toBe(0)
    expect(session.createdAt).toBe('')
    expect(session.updatedAt).toBe('')
  })

  it('handles null values gracefully', () => {
    const session = toSession({ id: null as any, title: null as any, model_id: null as any })
    expect(session.id).toBe('')
    expect(session.title).toBe('Untitled')
    expect(session.modelId).toBe('')
  })

  it('converts numeric message_count', () => {
    const session = toSession({ message_count: '10' as any })
    expect(session.messageCount).toBe(10)
  })

  it('handles zero message_count', () => {
    const session = toSession({ message_count: 0 })
    expect(session.messageCount).toBe(0)
  })
})
