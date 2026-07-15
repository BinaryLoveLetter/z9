import { describe, expect, it } from 'vitest'
import type { ChatMessage } from '../../store/chatStore'
import { collectCollaborationEvidence } from './CollaborationContext'

describe('collectCollaborationEvidence', () => {
  it('collects page results and image attachments without inventing evidence', () => {
    const messages: ChatMessage[] = [
      { id: 'user', role: 'user', content: '分析账号', images: [{ url: 'data:image/png;base64,abc', name: '主页截图' }] },
      { id: 'result', role: 'tool_result', content: '公开主页数据', toolName: 'browser_navigate' },
    ]
    const items = collectCollaborationEvidence(messages)
    expect(items.map((item) => item.kind).sort()).toEqual(['image', 'page'])
    expect(items.some((item) => item.title === '主页截图')).toBe(true)
  })
})
