import type { ChatImageAttachment, ChatMessage } from '../../store/chatStore'
import { parseJSON } from '../../utils/storage'

export interface SessionMessagePayload {
  id: string
  role: string
  content?: string
  images?: Array<{ url: string; detail?: string }>
  created_at?: number
  tool_name?: string
  toolName?: string
  tool_input?: string | Record<string, unknown>
  toolInput?: string | Record<string, unknown>
  tool_call_id?: string
  toolCallId?: string
  call_id?: string
  callId?: string
  tool_error?: string
  toolError?: string
  is_error?: boolean
  isError?: boolean
  run_id?: string
  runId?: string
  request_id?: string
  requestId?: string
  run_status?: string
  runStatus?: string
  status_message?: string
  statusMessage?: string
}

export interface SessionRunEventPayload {
  id: string
  event?: string
  run_id?: string
  runId?: string
  request_id?: string
  requestId?: string
  status?: string
  message?: string
  created_at?: number
}

export interface SessionPayload {
  messages?: SessionMessagePayload[]
  run_events?: SessionRunEventPayload[]
}

export function restoreSessionMessages(payload: SessionPayload): ChatMessage[] {
  const runEvents = latestRunEvents(payload.run_events || [])
  const messages: ChatMessage[] = (payload.messages || []).map((message) => {
    const runId = firstString(message.run_id, message.runId)
    const runEvent = runEvents.get(runId)
    const content = message.content || ''
    const role = sessionRole(message.role)
    return {
      id: message.id,
      role,
      content,
      images: restoreImages(message.images),
      toolName: firstString(message.tool_name, message.toolName) || undefined,
      toolInput: restoreToolInput(message.tool_input ?? message.toolInput),
      toolResult: role === 'tool_result' ? content : undefined,
      toolCallId: firstString(message.tool_call_id, message.toolCallId, message.call_id, message.callId) || undefined,
      toolError: firstString(message.tool_error, message.toolError) || undefined,
      isError: message.is_error ?? message.isError,
      runId: runId || undefined,
      requestId: firstString(message.request_id, message.requestId, runEvent?.request_id, runEvent?.requestId) || undefined,
      runStatus: firstString(message.run_status, message.runStatus, runEvent?.status) || undefined,
      statusMessage: firstString(message.status_message, message.statusMessage, runEvent?.message) || undefined,
      timestamp: typeof message.created_at === 'number' ? message.created_at * 1000 : undefined,
    }
  })
  const representedRuns = new Set(
    messages
      .filter(representsRun)
      .map((message) => message.runId)
      .filter(Boolean),
  )
  for (const [runId, event] of runEvents) {
    if (representedRuns.has(runId)) continue
    const statusMessage = firstString(event.message, event.status)
    insertRunStatus(messages, {
      id: event.id || `run-${runId}`,
      role: 'system',
      content: statusMessage,
      runId,
      requestId: firstString(event.request_id, event.requestId) || undefined,
      runStatus: firstString(event.status) || undefined,
      statusMessage: statusMessage || undefined,
      timestamp: typeof event.created_at === 'number' ? event.created_at * 1000 : undefined,
    }, runId)
  }
  return messages
}

function representsRun(message: ChatMessage): boolean {
  return message.role === 'tool' || message.role === 'tool_result' || message.role === 'system'
}

function insertRunStatus(messages: ChatMessage[], status: ChatMessage, runId: string): void {
  let lastRunMessage = -1
  for (let index = 0; index < messages.length; index += 1) {
    const message = messages[index]
    if (message.runId === runId && !representsRun(message)) lastRunMessage = index
  }
  if (lastRunMessage >= 0) {
    messages.splice(lastRunMessage + 1, 0, status)
    return
  }

  if (status.timestamp !== undefined) {
    const laterMessage = messages.findIndex((message) => (
      message.timestamp !== undefined && message.timestamp > status.timestamp!
    ))
    messages.splice(laterMessage >= 0 ? laterMessage : messages.length, 0, status)
    return
  }

  messages.push(status)
}

function latestRunEvents(events: SessionRunEventPayload[]): Map<string, SessionRunEventPayload> {
  const latest = new Map<string, SessionRunEventPayload>()
  for (const event of events) {
    const runId = firstString(event.run_id, event.runId)
    if (runId && (!event.event || event.event === 'task_run')) latest.set(runId, event)
  }
  return latest
}

function restoreToolInput(value: SessionMessagePayload['tool_input']): Record<string, unknown> | undefined {
  if (value && typeof value === 'object' && !Array.isArray(value)) return value
  if (typeof value !== 'string' || !value.trim()) return undefined
  return parseJSON<Record<string, unknown> | undefined>(value, undefined)
}

function restoreImages(images: SessionMessagePayload['images']): ChatImageAttachment[] | undefined {
  if (!images?.length) return undefined
  return images.map((image) => ({
    url: image.url,
    detail: image.detail === 'low' || image.detail === 'high' ? image.detail : 'auto',
  }))
}

function sessionRole(role: string): ChatMessage['role'] {
  switch (role) {
    case 'user':
    case 'assistant':
    case 'system':
    case 'tool':
    case 'tool_result':
    case 'error':
      return role
    default:
      return 'assistant'
  }
}

function firstString(...values: Array<string | undefined>): string {
  for (const value of values) {
    if (typeof value === 'string' && value.trim()) return value.trim()
  }
  return ''
}
