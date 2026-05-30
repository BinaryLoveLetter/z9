import { describe, it, expect } from 'vitest'
import { TRACE_HEADER, newTraceID, withTraceHeader } from './trace'

describe('trace utilities', () => {
  it('TRACE_HEADER is X-Trace-ID', () => {
    expect(TRACE_HEADER).toBe('X-Trace-ID')
  })

  it('newTraceID returns a non-empty string', () => {
    const id = newTraceID()
    expect(id).toBeTruthy()
    expect(typeof id).toBe('string')
  })

  it('newTraceID returns unique values', () => {
    const ids = new Set(Array.from({ length: 100 }, () => newTraceID()))
    expect(ids.size).toBe(100)
  })

  it('withTraceHeader adds trace header to empty headers', () => {
    const headers = withTraceHeader()
    expect(headers[TRACE_HEADER]).toBeTruthy()
  })

  it('withTraceHeader preserves existing headers', () => {
    const headers = withTraceHeader({ 'Content-Type': 'application/json' })
    expect(headers['Content-Type']).toBe('application/json')
    expect(headers[TRACE_HEADER]).toBeTruthy()
  })

  it('withTraceHeader generates unique trace IDs per call', () => {
    const h1 = withTraceHeader()
    const h2 = withTraceHeader()
    expect(h1[TRACE_HEADER]).not.toBe(h2[TRACE_HEADER])
  })
})
