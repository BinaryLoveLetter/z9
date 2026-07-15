import { describe, expect, it } from 'vitest'
import { buildConversationItems } from './runPresentation'
import { restoreSessionMessages } from './sessionRestore'

describe('restoreSessionMessages', () => {
  it('restores run, tool call, status, and tool error metadata', () => {
    const messages = restoreSessionMessages({
      messages: [
        {
          id: 'call-message',
          role: 'tool',
          content: '',
          created_at: 10,
          tool_name: 'web_search',
          tool_input: '{"query":"alaric"}',
          tool_call_id: 'call-1',
          run_id: 'run-1',
          request_id: 'request-1',
        },
        {
          id: 'result-message',
          role: 'tool_result',
          content: 'search failed',
          created_at: 11,
          tool_name: 'web_search',
          callId: 'call-1',
          tool_error: 'permission denied',
          is_error: true,
          run_id: 'run-1',
        },
      ],
      run_events: [
        {
          id: 'run-event-1',
          event: 'task_run',
          run_id: 'run-1',
          request_id: 'request-1',
          status: 'failed',
          message: 'task failed',
          created_at: 12,
        },
      ],
    })

    expect(messages).toHaveLength(2)
    expect(messages[0]).toMatchObject({
      role: 'tool',
      toolName: 'web_search',
      toolInput: { query: 'alaric' },
      toolCallId: 'call-1',
      runId: 'run-1',
      requestId: 'request-1',
      runStatus: 'failed',
      statusMessage: 'task failed',
      timestamp: 10_000,
    })
    expect(messages[1]).toMatchObject({
      role: 'tool_result',
      toolName: 'web_search',
      toolCallId: 'call-1',
      toolError: 'permission denied',
      isError: true,
      runId: 'run-1',
      requestId: 'request-1',
      runStatus: 'failed',
      statusMessage: 'task failed',
    })
  })

  it('restores the latest task status when a run has no tool messages', () => {
    const messages = restoreSessionMessages({
      messages: [
        { id: 'user-1', role: 'user', content: 'summarize this', created_at: 10 },
        { id: 'assistant-1', role: 'assistant', content: 'done', created_at: 11 },
      ],
      run_events: [
        { id: 'planning', event: 'task_run', run_id: 'run-2', request_id: 'request-2', status: 'planning', message: 'created', created_at: 10 },
        { id: 'done', event: 'task_run', run_id: 'run-2', request_id: 'request-2', status: 'done', message: 'completed', created_at: 11 },
      ],
    })

    expect(messages.at(-1)).toMatchObject({
      id: 'done',
      role: 'system',
      content: 'completed',
      runId: 'run-2',
      requestId: 'request-2',
      runStatus: 'done',
      statusMessage: 'completed',
      timestamp: 11_000,
    })
  })

  it('keeps two no-tool runs attached to their own conversation turns', () => {
    const messages = restoreSessionMessages({
      messages: [
        { id: 'user-1', role: 'user', content: 'first task', run_id: 'run-1', created_at: 10 },
        { id: 'assistant-1', role: 'assistant', content: 'first answer', run_id: 'run-1', created_at: 11 },
        { id: 'user-2', role: 'user', content: 'second task', run_id: 'run-2', created_at: 20 },
        { id: 'assistant-2', role: 'assistant', content: 'second answer', run_id: 'run-2', created_at: 21 },
      ],
      run_events: [
        { id: 'run-1-done', event: 'task_run', run_id: 'run-1', request_id: 'request-1', status: 'done', message: 'first completed', created_at: 12 },
        { id: 'run-2-done', event: 'task_run', run_id: 'run-2', request_id: 'request-2', status: 'done', message: 'second completed', created_at: 22 },
      ],
    })

    expect(messages.map((message) => message.id)).toEqual([
      'user-1',
      'assistant-1',
      'run-1-done',
      'user-2',
      'assistant-2',
      'run-2-done',
    ])

    const items = buildConversationItems(messages)
    expect(items.map((item) => [item.type, item.id])).toEqual([
      ['message', 'user-1'],
      ['run', 'run-run-1'],
      ['message', 'assistant-1'],
      ['message', 'user-2'],
      ['run', 'run-run-2'],
      ['message', 'assistant-2'],
    ])
    expect(items[1]).toMatchObject({ type: 'run', taskTitle: 'first task' })
    expect(items[4]).toMatchObject({ type: 'run', taskTitle: 'second task' })
  })

  it('falls back to timestamps when legacy messages have no run metadata', () => {
    const messages = restoreSessionMessages({
      messages: [
        { id: 'legacy-user-1', role: 'user', content: 'first task', created_at: 10 },
        { id: 'legacy-assistant-1', role: 'assistant', content: 'first answer', created_at: 11 },
        { id: 'legacy-user-2', role: 'user', content: 'second task', created_at: 20 },
        { id: 'legacy-assistant-2', role: 'assistant', content: 'second answer', created_at: 21 },
      ],
      run_events: [
        { id: 'legacy-run-1-done', event: 'task_run', run_id: 'legacy-run-1', status: 'done', created_at: 12 },
        { id: 'legacy-run-2-done', event: 'task_run', run_id: 'legacy-run-2', status: 'done', created_at: 22 },
      ],
    })

    expect(messages.map((message) => message.id)).toEqual([
      'legacy-user-1',
      'legacy-assistant-1',
      'legacy-run-1-done',
      'legacy-user-2',
      'legacy-assistant-2',
      'legacy-run-2-done',
    ])
    expect(buildConversationItems(messages).filter((item) => item.type === 'run').map((item) => item.id))
      .toEqual(['run-legacy-run-1', 'run-legacy-run-2'])
  })
})
