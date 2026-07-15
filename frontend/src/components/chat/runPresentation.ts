import type { ChatMessage } from '../../store/chatStore'

export type RunStepStatus = 'running' | 'completed' | 'failed' | 'info'

export interface RunStep {
  id: string
  label: string
  status: RunStepStatus
  toolName?: string
  toolCallId?: string
  input?: Record<string, unknown>
  result?: string
  timestamp?: number
}

export type ConversationItem =
  | { type: 'message'; id: string; message: ChatMessage }
  | { type: 'run'; id: string; messages: ChatMessage[]; taskTitle?: string }

const TOOL_LABELS: Array<[RegExp, string]> = [
  [/screenshot|snapshot|capture/i, '保存页面快照'],
  [/playwright|browser|navigate|open.?url|web/i, '读取网页'],
  [/search|query/i, '搜索资料'],
  [/image|vision|ocr/i, '处理图片'],
  [/read|load|get.?content/i, '读取材料'],
  [/write|edit|patch|replace/i, '修改文件'],
  [/test|validate|lint|build|check/i, '核对结果'],
  [/shell|command|exec|terminal/i, '运行命令'],
]

export function humanizeToolStep(name: string, input?: Record<string, unknown>): string {
  const normalized = name.trim()
  const base = TOOL_LABELS.find(([pattern]) => pattern.test(normalized))?.[1] || readableToolName(normalized)
  const target = toolTarget(input)
  return target ? `${base} · ${target}` : base
}

export function buildRunSteps(messages: ChatMessage[], running: boolean): RunStep[] {
  const steps: RunStep[] = []

  for (const message of messages) {
    if (message.role === 'tool') {
      steps.push({
        id: message.id,
        label: humanizeToolStep(message.toolName || 'tool', message.toolInput),
        status: running ? 'running' : 'completed',
        toolName: message.toolName,
        toolCallId: message.toolCallId,
        input: message.toolInput,
        timestamp: message.timestamp,
      })
      continue
    }

    if (message.role === 'tool_result') {
      const toolName = message.toolName || 'tool'
      const match = [...steps].reverse().find((step) => (
        step.result === undefined && (
          (message.toolCallId && step.toolCallId === message.toolCallId) ||
          (!message.toolCallId && step.toolName === toolName)
        )
      ))
      if (match) {
        match.result = message.toolResult || message.content
        match.status = message.isError ? 'failed' : 'completed'
        match.timestamp = message.timestamp || match.timestamp
      } else {
        steps.push({
          id: message.id,
          label: humanizeToolStep(toolName),
          status: message.isError ? 'failed' : 'completed',
          toolName,
          toolCallId: message.toolCallId,
          result: message.toolResult || message.content,
          timestamp: message.timestamp,
        })
      }
      continue
    }

    if (message.role === 'system' && message.content.trim()) {
      steps.push({
        id: message.id,
        label: firstLine(message.content),
        status: 'info',
        timestamp: message.timestamp,
      })
    }
  }

  if (running) {
    const unfinished = [...steps].reverse().find((step) => step.toolName && step.result === undefined)
    for (const step of steps) {
      if (step.status === 'running' && step !== unfinished) step.status = 'completed'
    }
  }

  return steps
}

export function buildConversationItems(messages: ChatMessage[]): ConversationItem[] {
  const items: ConversationItem[] = []
  let turn: ChatMessage[] = []

  const flush = () => {
    if (turn.length === 0) return
    const user = turn.find((message) => message.role === 'user')
    if (user) items.push({ type: 'message', id: user.id, message: user })

    const runMessages = turn.filter((message) => isRunMessage(message))
    if (runMessages.length > 0) {
      const runId = runMessages.find((message) => message.runId)?.runId
      items.push({
        type: 'run',
        id: `run-${runId || user?.id || runMessages[0].id}`,
        messages: runMessages,
        taskTitle: user?.content,
      })
    }

    for (const message of turn) {
      if (message === user || isRunMessage(message)) continue
      items.push({ type: 'message', id: message.id, message })
    }
    turn = []
  }

  for (const message of messages) {
    if (message.role === 'user' && turn.length > 0) flush()
    turn.push(message)
  }
  flush()
  return items
}

export function summarizeToolResult(result: string, limit = 180): string {
  const compact = result
    .replace(/data:[^\s]+/g, '[内嵌数据]')
    .replace(/\s+/g, ' ')
    .trim()
  if (compact.length <= limit) return compact
  return `${compact.slice(0, limit)}…`
}

function readableToolName(name: string): string {
  const tail = name.split(/__|\//).filter(Boolean).at(-1) || name
  const readable = tail.replace(/[_:-]+/g, ' ').replace(/\s+/g, ' ').trim()
  if (!readable || readable.toLowerCase() === 'tool') return '使用工具'
  return readable.length > 28 ? `${readable.slice(0, 28)}…` : readable
}

function toolTarget(input?: Record<string, unknown>): string {
  if (!input) return ''
  for (const key of ['url', 'path', 'file', 'query', 'selector', 'title']) {
    const value = input[key]
    if (typeof value !== 'string' || !value.trim()) continue
    return sanitizeTarget(value)
  }
  return ''
}

function sanitizeTarget(value: string): string {
  const trimmed = value.trim()
  if (/^https?:\/\//i.test(trimmed)) {
    try {
      const url = new URL(trimmed)
      return `${url.hostname}${url.pathname === '/' ? '' : url.pathname}`.slice(0, 54)
    } catch {
      return '网页'
    }
  }
  const normalized = trimmed.replace(/[\r\n\t]+/g, ' ')
  return normalized.length > 54 ? `${normalized.slice(0, 54)}…` : normalized
}

function firstLine(content: string): string {
  const line = content.split('\n').map((item) => item.trim()).find(Boolean) || '任务进度已更新'
  return line.length > 96 ? `${line.slice(0, 96)}…` : line
}

function isRunMessage(message: ChatMessage): boolean {
  return message.role === 'tool' || message.role === 'tool_result' || message.role === 'system'
}
