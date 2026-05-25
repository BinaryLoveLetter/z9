export const TRACE_HEADER = 'X-Trace-ID'

export function newTraceID(): string {
  const cryptoObj = globalThis.crypto
  if (cryptoObj?.randomUUID) return cryptoObj.randomUUID()
  return `trace-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
}

export function withTraceHeader(headers: Record<string, string> = {}): Record<string, string> {
  return { ...headers, [TRACE_HEADER]: newTraceID() }
}
