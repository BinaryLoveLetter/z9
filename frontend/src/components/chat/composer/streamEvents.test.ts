import { afterEach, describe, it, expect, vi } from 'vitest'
import { createStreamEventHandler, validationStatusLabel, taskRunStatusLabel, formatFinalReport, STREAM_FLUSH_CHAR_LIMIT, STREAM_FLUSH_INTERVAL_MS } from './streamEvents'
import { useChatStore } from '../../../store/chatStore'

if (typeof globalThis.document === 'undefined') {
  (globalThis as Record<string, unknown>).document = {
    dispatchEvent: () => true,
    hidden: false,
  }
}

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
  useChatStore.setState({ messages: [] })
})

describe('validationStatusLabel', () => {
  it('returns 通过 for passed', () => {
    expect(validationStatusLabel('passed')).toBe('通过')
  })

  it('returns 失败 for failed', () => {
    expect(validationStatusLabel('failed')).toBe('失败')
  })

  it('returns 跳过 for skipped', () => {
    expect(validationStatusLabel('skipped')).toBe('跳过')
  })

  it('returns 未验证 for not_run', () => {
    expect(validationStatusLabel('not_run')).toBe('未验证')
  })

  it('returns 等待 for pending', () => {
    expect(validationStatusLabel('pending')).toBe('等待')
  })

  it('returns 运行中 for running', () => {
    expect(validationStatusLabel('running')).toBe('运行中')
  })

  it('returns the raw status for unknown values', () => {
    expect(validationStatusLabel('unknown_status')).toBe('unknown_status')
  })

  it('returns 未知 for empty string', () => {
    expect(validationStatusLabel('')).toBe('未知')
  })
})

describe('formatFinalReport', () => {
  it('uses summary when provided', () => {
    const result = formatFinalReport({ summary: '任务完成' } as any)
    expect(result).toContain('任务完成')
  })

  it('falls back to status label when summary is empty', () => {
    const result = formatFinalReport({ status: 'not_run' } as any)
    expect(result).toContain('未验证')
    expect(result).not.toContain('not_run')
  })

  it('includes changed files', () => {
    const result = formatFinalReport({
      summary: 'ok',
      changed_files: [{ path: 'src/a.go' }, { path: 'src/b.go' }],
    } as any)
    expect(result).toContain('改动文件：src/a.go、src/b.go')
  })

  it('includes validation status', () => {
    const result = formatFinalReport({
      summary: 'ok',
      validation: { status: 'passed', results: [] },
    } as any)
    expect(result).toContain('验证：通过')
  })

  it('includes validation detail results', () => {
    const result = formatFinalReport({
      summary: 'ok',
      validation: {
        status: 'passed',
        results: [
          { id: 'go-test', title: 'Go Tests', status: 'passed' },
          { id: 'lint', title: 'Lint', status: 'failed' },
        ],
      },
    } as any)
    expect(result).toContain('Go Tests：通过')
    expect(result).toContain('Lint：失败')
  })

  it('shows localized not_run in validation', () => {
    const result = formatFinalReport({
      summary: 'ok',
      validation: { status: 'not_run', results: [] },
    } as any)
    expect(result).toContain('验证：未验证')
    expect(result).not.toContain('not_run')
  })

  it('includes retry count when > 0', () => {
    const result = formatFinalReport({ summary: 'ok', retry_count: 2 } as any)
    expect(result).toContain('重试：2 次')
  })

  it('omits retry count when 0', () => {
    const result = formatFinalReport({ summary: 'ok', retry_count: 0 } as any)
    expect(result).not.toContain('重试')
  })

  it('includes remaining risks', () => {
    const result = formatFinalReport({
      summary: 'ok',
      remaining_risks: ['未覆盖边界场景', '性能未测试'],
    } as any)
    expect(result).toContain('风险：未覆盖边界场景；性能未测试')
  })

  it('includes next steps', () => {
    const result = formatFinalReport({
      summary: 'ok',
      next_steps: ['补充单元测试', '人工复核'],
    } as any)
    expect(result).toContain('下一步：补充单元测试；人工复核')
  })

  it('limits risks to 3 and next steps to 2', () => {
    const result = formatFinalReport({
      summary: 'ok',
      remaining_risks: ['r1', 'r2', 'r3', 'r4'],
      next_steps: ['n1', 'n2', 'n3'],
    } as any)
    expect(result).toContain('r1；r2；r3')
    expect(result).not.toContain('r4')
    expect(result).toContain('n1；n2')
    expect(result).not.toContain('n3')
  })

  it('produces complete report with all fields', () => {
    const result = formatFinalReport({
      summary: '任务已完成，自动验证通过。',
      changed_files: [{ path: 'a.go' }],
      validation: { status: 'passed', results: [{ id: 'test', title: 'Tests', status: 'passed' }] },
      retry_count: 1,
      remaining_risks: ['未覆盖边界'],
      next_steps: ['人工复核'],
    } as any)
    expect(result).toContain('任务已完成')
    expect(result).toContain('改动文件：a.go')
    expect(result).toContain('验证：通过')
    expect(result).toContain('Tests：通过')
    expect(result).toContain('重试：1 次')
    expect(result).toContain('风险：未覆盖边界')
    expect(result).toContain('下一步：人工复核')
  })
})

describe('taskRunStatusLabel', () => {
  it('maps protocol states to user-facing labels', () => {
    expect(taskRunStatusLabel('planning')).toBe('正在理解任务')
    expect(taskRunStatusLabel('validating')).toBe('正在核对结果')
    expect(taskRunStatusLabel('aborted')).toBe('任务已停止')
  })
})

describe('createStreamEventHandler batching', () => {
  function setupStreamingAssistant() {
    useChatStore.setState({
      messages: [{ id: 'assistant-1', role: 'assistant', content: '', isStreaming: true }],
    })
    return createStreamEventHandler({
      addMessage: useChatStore.getState().addMessage,
      setStreaming: vi.fn(),
      setRunning: vi.fn(),
      setCurReq: vi.fn(),
      setTurnCount: vi.fn(),
    })
  }

  it('batches small delta events until the flush interval', async () => {
    vi.useFakeTimers()
    const setStateSpy = vi.spyOn(useChatStore, 'setState')
    const { handleEvent } = setupStreamingAssistant()

    handleEvent('delta', { text: 'a' })
    handleEvent('delta', { text: 'b' })

    expect(useChatStore.getState().messages[0].content).toBe('')
    await vi.advanceTimersByTimeAsync(STREAM_FLUSH_INTERVAL_MS)
    expect(useChatStore.getState().messages[0].content).toBe('ab')
    expect(setStateSpy).toHaveBeenCalledTimes(2)
  })

  it('flushes large delta batches without waiting for the timer', () => {
    vi.useFakeTimers()
    const { handleEvent } = setupStreamingAssistant()

    handleEvent('delta', { text: 'x'.repeat(STREAM_FLUSH_CHAR_LIMIT) })

    expect(useChatStore.getState().messages[0].content).toHaveLength(STREAM_FLUSH_CHAR_LIMIT)
  })

  it('batches thinking events and preserves them on done', () => {
    vi.useFakeTimers()
    const { handleEvent } = setupStreamingAssistant()

    handleEvent('thinking', { text: 'reasoning' })
    expect(useChatStore.getState().messages[0].thinking).toBeUndefined()
    handleEvent('done', {})

    const msg = useChatStore.getState().messages[0]
    expect(msg.thinking).toBe('reasoning')
    expect(msg.isStreaming).toBe(false)
  })

  it('keeps the task running after content_done until the terminal done event', () => {
    const setRunning = vi.fn()
    const handler = createStreamEventHandler({
      addMessage: useChatStore.getState().addMessage,
      setStreaming: vi.fn(),
      setRunning,
      setCurReq: vi.fn(),
      setTurnCount: vi.fn(),
    })

    handler.handleEvent('content_done', { content: '报告正文' })
    expect(setRunning).not.toHaveBeenCalled()
    handler.handleEvent('done', {})
    expect(setRunning).toHaveBeenCalledWith(false)
  })

  it('keeps run and call identifiers and supports camelCase tool errors', () => {
    const handler = createStreamEventHandler({
      addMessage: useChatStore.getState().addMessage,
      setStreaming: vi.fn(),
      setRunning: vi.fn(),
      setCurReq: vi.fn(),
      setTurnCount: vi.fn(),
    })
    handler.handleEvent('tool_result', {
      run_id: 'run-1',
      request_id: 'request-1',
      callId: 'call-1',
      name: 'browser_navigate',
      content: 'blocked',
      isError: true,
    })
    expect(useChatStore.getState().messages.at(-1)).toMatchObject({
      runId: 'run-1',
      requestId: 'request-1',
      toolCallId: 'call-1',
      isError: true,
    })
  })
})
