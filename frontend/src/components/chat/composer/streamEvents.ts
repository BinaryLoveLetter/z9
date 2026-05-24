import { trackConversationComplete, trackMessages, trackToolUsed } from '../../../store/achievementStore'
import { useChatStore, type ChatMessage } from '../../../store/chatStore'
import { useSessionStore } from '../../../store/sessionStore'
import { useSettingsStore } from '../../../store/settingsStore'
import { api } from '../../../services/api'
import { showDesktopNotification } from '../../../services/sse'

interface StreamEventOptions {
  addMessage: (message: ChatMessage) => void
  setStreaming: (streaming: boolean) => void
  setRunning: (running: boolean) => void
  setCurReq: (id: string | null) => void
  setTurnCount: (turn: number) => void
}

interface ExecutionSummaryCheck {
  id?: string
  title?: string
}

interface ValidationSummaryResult {
  id?: string
  title?: string
  status?: string
  summary?: string
}

interface ExecutionRetryPayload {
  attempt?: number
  failed?: number
}

const formatExecutionLoop = (payload: Record<string, unknown>) => {
  const steps = Array.isArray(payload.steps)
    ? payload.steps.map((item) => String(item || '')).filter(Boolean).slice(0, 4)
    : []
  const retryText = typeof payload.max_retries === 'number' && payload.max_retries > 0
    ? `，失败后最多重试 ${payload.max_retries} 次`
    : ''
  return steps.length > 0
    ? `已启用执行闭环：${steps.join(' -> ')}${retryText}`
    : `已启用执行闭环${retryText}`
}

const validationStatusLabel = (status: string) => {
  switch (status) {
    case 'passed':
      return '通过'
    case 'failed':
      return '失败'
    case 'skipped':
      return '跳过'
    case 'running':
      return '运行中'
    default:
      return status || '未知'
  }
}

const formatExecutionSummary = (payload: Record<string, unknown>) => {
  const intentLabel = String(payload.intent_label || payload.intent || '常规任务')
  const confidence = payload.confidence ? `，置信度：${String(payload.confidence)}` : ''
  const checks = Array.isArray(payload.checks)
    ? payload.checks
        .map((item) => {
          const check = item as ExecutionSummaryCheck
          return check.title || check.id || ''
        })
        .filter(Boolean)
        .slice(0, 4)
    : []
  const validation = checks.length > 0 ? `。建议验证：${checks.join('、')}` : ''
  return `已识别任务：${intentLabel}${confidence}${validation}`
}

const formatValidationStart = (payload: Record<string, unknown>) => {
  const checks = Array.isArray(payload.checks)
    ? payload.checks
        .map((item) => {
          const check = item as ExecutionSummaryCheck
          return check.title || check.id || ''
        })
        .filter(Boolean)
    : []
  return checks.length > 0 ? `开始自动验证：${checks.join('、')}` : '开始自动验证'
}

const formatValidationSummary = (payload: Record<string, unknown>) => {
  const status = validationStatusLabel(String(payload.status || ''))
  const message = payload.message ? `。${String(payload.message)}` : ''
  const results = Array.isArray(payload.results)
    ? payload.results
        .map((item) => item as ValidationSummaryResult)
        .filter((item) => item.title || item.id)
    : []
  if (results.length === 0) return `自动验证${status}${message}`
  const detail = results
    .map((item) => `${item.title || item.id}：${validationStatusLabel(String(item.status || ''))}`)
    .join('、')
  const failed = results.find((item) => item.status === 'failed' && item.summary)
  const failure = failed?.summary ? `。失败摘要：${failed.summary}` : ''
  return `自动验证${status}：${detail}${message}${failure}`
}

export function createStreamEventHandler({ addMessage, setStreaming, setRunning, setCurReq, setTurnCount }: StreamEventOptions) {
  let streamingContent = ''

  const finalizeStreamingAssistant = (fallback = ' ') => {
    const msgs = useChatStore.getState().messages
    for (let i = msgs.length - 1; i >= 0; i--) {
      if (msgs[i].role === 'assistant' && msgs[i].isStreaming) {
        msgs[i] = { ...msgs[i], content: streamingContent || fallback, isStreaming: false }
        useChatStore.setState({ messages: msgs })
        break
      }
    }
  }

  const finish = () => {
    setStreaming(false)
    setRunning(false)
    setCurReq(null)
  }

  const handler = (event: string, payload: Record<string, unknown>) => {
    switch (event) {
      case 'delta': {
        const deltaText = (payload.text || payload.delta || '') as string
        if (deltaText) {
          streamingContent += deltaText
          const dlMsgs = useChatStore.getState().messages
          for (let i = dlMsgs.length - 1; i >= 0; i--) {
            if (dlMsgs[i].role === 'assistant' && dlMsgs[i].isStreaming) {
              dlMsgs[i] = { ...dlMsgs[i], content: dlMsgs[i].content + deltaText }
              useChatStore.setState({ messages: dlMsgs })
              break
            }
          }
        }
        break
      }
      case 'tool':
      case 'tool_call': {
        const toolName = (payload.name || payload.tool_name || 'tool') as string
        addMessage({
          id: '',
          role: 'tool',
          content: '',
          toolName,
          toolInput: (payload.input || payload.arguments || {}) as Record<string, unknown>,
        })
        trackToolUsed(toolName)
        streamingContent = ''
        break
      }
      case 'tool_result': {
        addMessage({
          id: '',
          role: 'tool_result',
          content: (payload.content || payload.result || '') as string,
          toolName: (payload.name || payload.tool_name || 'tool') as string,
          isError: (payload.is_error as boolean) || false,
        })
        break
      }
      case 'thinking': {
        const thinkText = (payload.text || payload.thinking || '') as string
        if (thinkText) addMessage({ id: '', role: 'system', content: thinkText })
        break
      }
      case 'execution_summary': {
        addMessage({
          id: '',
          role: 'system',
          content: formatExecutionSummary(payload),
          actions: [
            { label: '查看活动', tab: 'agents' },
            { label: '查看验证', tab: 'diagnostics' },
          ],
        })
        break
      }
      case 'execution_loop': {
        addMessage({
          id: '',
          role: 'system',
          content: formatExecutionLoop(payload),
          actions: [{ label: '查看活动', tab: 'agents' }],
        })
        break
      }
      case 'execution_retry': {
        const retry = payload as ExecutionRetryPayload
        addMessage({
          id: '',
          role: 'system',
          content: `自动验证失败，开始第 ${retry.attempt || 1} 次修复重试${retry.failed ? `（失败项 ${retry.failed} 个）` : ''}`,
          actions: [
            { label: '查看验证', tab: 'diagnostics' },
            { label: '查看活动', tab: 'agents' },
          ],
        })
        break
      }
      case 'validation_start': {
        addMessage({
          id: '',
          role: 'system',
          content: formatValidationStart(payload),
          actions: [{ label: '查看验证', tab: 'diagnostics' }],
        })
        break
      }
      case 'validation_summary': {
        addMessage({
          id: '',
          role: 'system',
          content: formatValidationSummary(payload),
          actions: [
            { label: '查看验证', tab: 'diagnostics' },
            { label: '查看变更', tab: 'changes' },
          ],
        })
        break
      }
      case 'content_done':
      case 'done': {
        const finalText = (payload.content || payload.text || '') as string
        if (finalText && !streamingContent) streamingContent = finalText
        finalizeStreamingAssistant(finalText || undefined)
        finish()
        trackConversationComplete()
        trackMessages(useChatStore.getState().messages.length)
        document.dispatchEvent(new CustomEvent('alaric-digest-auto'))

        const latestMsgs = useChatStore.getState().messages
        const firstUser = latestMsgs.find((m) => m.role === 'user')
        if (useSettingsStore.getState().desktopNotify && document.hidden) {
          const taskTitle = firstUser?.content?.slice(0, 60) || '任务完成'
          showDesktopNotification('Alaric', `✅ ${taskTitle}`)
        }
        if (firstUser?.content) {
          const title = firstUser.content.slice(0, 30).replace(/\n/g, ' ')
          const sid = useSessionStore.getState().currentSessionId || ''
          api.post('/session/title', { session_id: sid, title }).catch(() => {})
        }
        break
      }
      case 'error': {
        const all = useChatStore.getState().messages
        const tail = all[all.length - 1]
        if (tail?.isStreaming && tail?.role === 'assistant' && !tail.content) {
          useChatStore.setState({ messages: all.slice(0, -1) })
        }
        addMessage({ id: '', role: 'error', content: payload.message as string || 'Unknown error', isError: true })
        finish()
        break
      }
      case 'turn_start': {
        setTurnCount((payload.turn as number) || 0)
        break
      }
      case 'usage':
        break
    }
  }

  return {
    handleEvent: handler,
    finalizeOnClose: () => {
      if (streamingContent) finalizeStreamingAssistant(streamingContent)
      finish()
    },
  }
}
