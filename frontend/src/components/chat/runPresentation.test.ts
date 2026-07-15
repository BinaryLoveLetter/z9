import { describe, expect, it } from 'vitest'
import type { ChatMessage } from '../../store/chatStore'
import { buildConversationItems, buildRunSteps, humanizeToolStep, summarizeToolResult } from './runPresentation'

describe('runPresentation', () => {
  it('turns technical browser names into user-facing steps and strips URL queries', () => {
    expect(humanizeToolStep('mcp__playwright__browser_navigate', { url: 'https://example.com/account?id=secret' }))
      .toBe('读取网页 · example.com/account')
  })

  it('pairs a tool call and result into one step', () => {
    const messages: ChatMessage[] = [
      { id: 'call-1', role: 'tool', content: '', toolName: 'web_search', toolInput: { query: '抖音账号' } },
      { id: 'result-1', role: 'tool_result', content: '找到 12 条结果', toolName: 'web_search' },
    ]
    const steps = buildRunSteps(messages, false)
    expect(steps).toHaveLength(1)
    expect(steps[0]).toMatchObject({ status: 'completed', result: '找到 12 条结果' })
  })

  it('marks only the latest unmatched call as running', () => {
    const messages: ChatMessage[] = [
      { id: 'call-1', role: 'tool', content: '', toolName: 'read_file' },
      { id: 'call-2', role: 'tool', content: '', toolName: 'browser_navigate' },
    ]
    const steps = buildRunSteps(messages, true)
    expect(steps.map((step) => step.status)).toEqual(['completed', 'running'])
  })

  it('keeps long tool output compact', () => {
    expect(summarizeToolResult('a'.repeat(30), 10)).toBe('aaaaaaaaaa…')
  })

  it('places one run card between the user request and final assistant answer', () => {
    const messages: ChatMessage[] = [
      { id: 'user-1', role: 'user', content: '分析账号' },
      { id: 'assistant-1', role: 'assistant', content: '分析完成' },
      { id: 'call-1', role: 'tool', content: '', toolName: 'browser_navigate', runId: 'run-1' },
      { id: 'result-1', role: 'tool_result', content: 'ok', toolName: 'browser_navigate', runId: 'run-1' },
    ]
    const items = buildConversationItems(messages)
    expect(items.map((item) => item.type)).toEqual(['message', 'run', 'message'])
    expect(items[1]).toMatchObject({ type: 'run', id: 'run-run-1' })
  })
})
