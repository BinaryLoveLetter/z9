import { afterEach, describe, expect, it, vi } from 'vitest'
import { createStreamLifecycleHandle, normalizeStreamPayload, pollEvents } from './sse'
import { api } from './api'

vi.mock('./api', () => ({
  api: {
    get: vi.fn(),
  },
}))

afterEach(() => {
  vi.useRealTimers()
  vi.clearAllMocks()
})

describe('normalizeStreamPayload', () => {
  it('passes through record payload as-is', () => {
    const result = normalizeStreamPayload('custom', { foo: 'bar' })
    expect(result.event).toBe('custom')
    expect(result.payload).toEqual({ foo: 'bar' })
  })

  it('normalizes envelope with data record', () => {
    const result = normalizeStreamPayload('fallback', { event: 'delta', data: { text: 'hello' } })
    expect(result.event).toBe('delta')
    expect(result.payload).toEqual({ text: 'hello' })
  })

  it('normalizes delta with string data', () => {
    const result = normalizeStreamPayload('delta', { data: 'hello world' })
    expect(result.event).toBe('delta')
    expect(result.payload.delta).toBe('hello world')
    expect(result.payload.text).toBe('hello world')
  })

  it('normalizes thinking with string data', () => {
    const result = normalizeStreamPayload('thinking', { data: 'reasoning...' })
    expect(result.event).toBe('thinking')
    expect(result.payload.thinking).toBe('reasoning...')
  })

  it('normalizes error with string data', () => {
    const result = normalizeStreamPayload('error', { data: 'something broke' })
    expect(result.event).toBe('error')
    expect(result.payload.message).toBe('something broke')
  })

  it('normalizes content_done with string data', () => {
    const result = normalizeStreamPayload('content_done', { data: 'final text' })
    expect(result.event).toBe('content_done')
    expect(result.payload.content).toBe('final text')
    expect(result.payload.text).toBe('final text')
  })

  it('normalizes done with string data', () => {
    const result = normalizeStreamPayload('done', { data: 'final' })
    expect(result.event).toBe('done')
    expect(result.payload.content).toBe('final')
  })

  it('wraps unknown string data in data key', () => {
    const result = normalizeStreamPayload('custom', { data: 'raw string' })
    expect(result.event).toBe('custom')
    expect(result.payload.data).toBe('raw string')
  })

  it('handles null data in envelope', () => {
    const result = normalizeStreamPayload('delta', { data: null })
    expect(result.event).toBe('delta')
    expect(result.payload).toEqual({})
  })

  it('handles null payload', () => {
    const result = normalizeStreamPayload('test', null)
    expect(result.event).toBe('test')
    expect(result.payload).toEqual({})
  })

  it('handles undefined payload', () => {
    const result = normalizeStreamPayload('test', undefined)
    expect(result.event).toBe('test')
    expect(result.payload).toEqual({})
  })

  it('wraps non-record non-null payload in data key', () => {
    const result = normalizeStreamPayload('test', 42)
    expect(result.event).toBe('test')
    expect(result.payload.data).toBe(42)
  })

  it('uses envelope event when present', () => {
    const result = normalizeStreamPayload('fallback', { event: 'real_event', data: { x: 1 } })
    expect(result.event).toBe('real_event')
  })

  it('falls back to provided event when envelope has no event', () => {
    const result = normalizeStreamPayload('fallback', { data: { x: 1 } })
    expect(result.event).toBe('fallback')
  })
})

describe('pollEvents lifecycle', () => {
  it('does not poll after stop is called before the interval fires', async () => {
    vi.useFakeTimers()
    const handler = vi.fn()
    const handle = pollEvents('req-1', handler)

    handle.stop()
    await vi.advanceTimersByTimeAsync(500)

    expect(api.get).not.toHaveBeenCalled()
    expect(handler).not.toHaveBeenCalled()
  })

  it('stops the active poll handle when replaced or aborted', () => {
    const controller = new AbortController()
    const firstPoll = { stop: vi.fn() }
    const secondPoll = { stop: vi.fn() }
    const lifecycle = createStreamLifecycleHandle(controller)

    lifecycle.setPoll(firstPoll)
    lifecycle.setPoll(secondPoll)
    expect(firstPoll.stop).toHaveBeenCalledTimes(1)
    expect(secondPoll.stop).not.toHaveBeenCalled()

    lifecycle.abort()
    expect(controller.signal.aborted).toBe(true)
    expect(secondPoll.stop).toHaveBeenCalledTimes(1)
  })
})
