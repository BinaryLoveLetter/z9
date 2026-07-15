import { t as i18n } from '../../../i18n'
import { trackConversationComplete, trackMessages, trackToolUsed } from '../../../store/achievementStore'
import { useChatStore, type ChatMessage } from '../../../store/chatStore'
import { useSessionStore } from '../../../store/sessionStore'
import { useSettingsStore } from '../../../store/settingsStore'
import { api } from '../../../services/api'
import { showDesktopNotification } from '../../../services/sse'
import { showDialog } from '../../common/AppDialog'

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
  command?: string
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

interface FinalReportPayload {
  status?: string
  summary?: string
  retry_count?: number
  validation?: {
    status?: string
    results?: ValidationSummaryResult[]
  }
  changed_files?: Array<{ path?: string; kind?: string; summary?: string }>
  remaining_risks?: string[]
  next_steps?: string[]
}

interface PermissionPayload {
  request_id?: string
  id?: string
  tool_name?: string
  reason?: string
  rule?: string
  preview?: string
  diff?: {
    kind?: string
    file?: string
    summary?: string
    truncated?: boolean
  }
}

export const STREAM_FLUSH_INTERVAL_MS = 100
export const STREAM_FLUSH_CHAR_LIMIT = 2048

const formatExecutionLoop = (payload: Record<string, unknown>) => {
  const steps = Array.isArray(payload.steps)
    ? payload.steps.map((item) => String(item || '')).filter(Boolean).slice(0, 4)
    : []
  const retryText = typeof payload.max_retries === 'number' && payload.max_retries > 0
    ? `${i18n('stream.retryMax')}${payload.max_retries}${i18n('stream.retryMaxUnit')}`
    : ''
  return steps.length > 0
    ? `${i18n('stream.executionLoop')}：${steps.join(' -> ')}${retryText}`
    : `${i18n('stream.executionLoop')}${retryText}`
}

export const validationStatusLabel = (status: string) => {
  switch (status) {
    case 'passed':
      return i18n('status.passed')
    case 'failed':
      return i18n('status.failed')
    case 'skipped':
      return i18n('status.skipped')
    case 'not_run':
      return i18n('status.notRun')
    case 'pending':
      return i18n('status.pending')
    case 'running':
      return i18n('status.running')
    default:
      return status || i18n('status.unknown')
  }
}

export const taskRunStatusLabel = (status: string) => {
  switch (status.trim().toLowerCase()) {
    case 'planning':
      return i18n('runCard.statusPlanning')
    case 'validating':
      return i18n('runCard.statusValidating')
    case 'retrying':
      return i18n('runCard.statusRetrying')
    case 'done':
    case 'completed':
      return i18n('runCard.statusDone')
    case 'failed':
      return i18n('runCard.statusFailed')
    case 'aborted':
    case 'cancelled':
      return i18n('runCard.statusAborted')
    case 'running':
    case 'executing':
    default:
      return i18n('runCard.statusExecuting')
  }
}

const formatExecutionSummary = (payload: Record<string, unknown>) => {
  const intentLabel = String(payload.intent_label || payload.intent || i18n('stream.defaultTask'))
  const confidence = payload.confidence ? `${i18n('stream.confidence')}${String(payload.confidence)}` : ''
  const checks = Array.isArray(payload.checks)
    ? payload.checks
        .map((item) => {
          const check = item as ExecutionSummaryCheck
          return check.title || check.id || ''
        })
        .filter(Boolean)
        .slice(0, 4)
    : []
  const validation = checks.length > 0 ? `${i18n('stream.suggestValidation')}${checks.join(i18n('stream.separator.cn'))}` : ''
  return `${i18n('stream.intentDetected')}${intentLabel}${confidence}${validation}`
}

const formatExecutionPlan = (payload: Record<string, unknown>) => {
  const intent = String(payload.intent_label || payload.intent || i18n('stream.defaultTask'))
  const mode = payload.execution_mode ? `${i18n('stream.mode')}${String(payload.execution_mode)}` : ''
  const checks = Array.isArray(payload.validation_checks)
    ? payload.validation_checks
        .map((item) => {
          const check = item as ExecutionSummaryCheck
          return check.command || check.title || check.id || ''
        })
        .filter(Boolean)
        .slice(0, 3)
    : []
  const validation = checks.length > 0 ? `${i18n('stream.validationEntry')}${checks.join(i18n('stream.separator.cn'))}` : ''
  const recent = payload.recent_run_context && typeof payload.recent_run_context === 'object'
    ? payload.recent_run_context as Record<string, unknown>
    : null
  const recentText = recent
    ? `${i18n('stream.referPrevious')}${String(recent.status || 'unknown')}${recent.next_step ? `${i18n('stream.nextStepLabel')}${String(recent.next_step)}` : ''}`
    : ''
  return `${i18n('stream.planLabel')}${intent}${mode}${validation}${recentText}`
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
  return checks.length > 0 ? `${i18n('stream.startValidation')}${checks.join(i18n('stream.separator.cn'))}` : i18n('stream.startValidationDefault')
}

const formatValidationSummary = (payload: Record<string, unknown>) => {
  const status = validationStatusLabel(String(payload.status || ''))
  const message = payload.message ? `。${String(payload.message)}` : ''
  const results = Array.isArray(payload.results)
    ? payload.results
        .map((item) => item as ValidationSummaryResult)
        .filter((item) => item.title || item.id)
    : []
  if (results.length === 0) return `${i18n('stream.autoValidation')}${status}${message}`
  const detail = results
    .map((item) => `${item.title || item.id}${i18n('stream.autoValidationDetail')}${validationStatusLabel(String(item.status || ''))}`)
    .join(i18n('stream.separator.cn'))
  const failed = results.find((item) => item.status === 'failed' && item.summary)
  const failure = failed?.summary ? `${i18n('stream.failureSummary')}${failed.summary}` : ''
  return `${i18n('stream.autoValidation')}${status}${i18n('stream.autoValidationDetail')}${detail}${message}${failure}`
}

export const formatFinalReport = (payload: FinalReportPayload) => {
  const lines = [payload.summary || `${i18n('stream.taskEnd')}${validationStatusLabel(String(payload.status || ''))}`]
  const changedFiles = Array.isArray(payload.changed_files) ? payload.changed_files.filter((item) => item.path).slice(0, 5) : []
  if (changedFiles.length > 0) {
    lines.push(`${i18n('stream.changedFiles')}${changedFiles.map((item) => item.path).join(i18n('stream.separator.cn'))}`)
  }
  const validation = payload.validation
  if (validation?.status) {
    const results = Array.isArray(validation.results)
      ? validation.results.filter((item) => item.title || item.id).slice(0, 4)
      : []
    const detail = results.length > 0
      ? `（${results.map((item) => `${item.title || item.id}：${validationStatusLabel(String(item.status || ''))}`).join(i18n('stream.separator.cn'))}）`
      : ''
    lines.push(`${i18n('stream.validation')}${validationStatusLabel(String(validation.status))}${detail}`)
  }
  if (typeof payload.retry_count === 'number' && payload.retry_count > 0) {
    lines.push(`${i18n('stream.retry')}${payload.retry_count}${i18n('stream.retryUnit')}`)
  }
  const risks = Array.isArray(payload.remaining_risks) ? payload.remaining_risks.filter(Boolean).slice(0, 3) : []
  if (risks.length > 0) {
    lines.push(`${i18n('stream.risks')}${risks.join(i18n('stream.separator.risk'))}`)
  }
  const nextSteps = Array.isArray(payload.next_steps) ? payload.next_steps.filter(Boolean).slice(0, 2) : []
  if (nextSteps.length > 0) {
    lines.push(`${i18n('stream.nextSteps')}${nextSteps.join(i18n('stream.separator.risk'))}`)
  }
  return lines.join('\n')
}

const formatPermissionMessage = (payload: PermissionPayload) => {
  const lines = [`${i18n('stream.permissionRequest')}${payload.tool_name || 'tool'}`]
  if (payload.reason) lines.push(`${i18n('stream.reasonLabel')}${payload.reason}`)
  if (payload.rule) lines.push(`${i18n('stream.ruleLabel')}${payload.rule}`)
  if (payload.diff?.file || payload.diff?.summary) {
    lines.push(`${i18n('stream.changeLabel')}${[payload.diff?.file, payload.diff?.summary].filter(Boolean).join(' - ')}`)
  }
  if (payload.preview) lines.push(`${i18n('stream.previewLabel')}${payload.preview}`)
  return lines.join('\n')
}

const handlePermissionRequest = async (payload: PermissionPayload, addMessage: (message: ChatMessage) => void) => {
  const requestID = String(payload.request_id || '')
  const permissionID = String(payload.id || '')
  if (!requestID || !permissionID) {
    addMessage({ id: '', role: 'error', content: i18n('stream.permissionMissing'), isError: true })
    return
  }

  const result = await showDialog({
    title: i18n('stream.permissionTitle', '需要权限确认'),
    message: formatPermissionMessage(payload),
    type: 'confirm',
    confirmLabel: i18n('stream.permissionAllowOnce', '允许一次'),
    cancelLabel: i18n('stream.permissionDeny', '拒绝'),
    thirdLabel: i18n('stream.permissionAllowSession', '本次会话允许'),
    danger: true,
  })

  let action = 'deny'
  if (result === 'confirm') action = 'allow'
  else if (result === 'third') action = 'allow_session'

  try {
    await api.post('/permission', { request_id: requestID, permission_id: permissionID, action })
    const toolName = payload.tool_name || 'tool'
    let msg = ''
    if (action === 'allow') msg = `${i18n('stream.permissionApproved')}${toolName}`
    else if (action === 'allow_session') msg = `${i18n('stream.permissionApprovedSession', '已允许本次会话：')}${toolName}`
    else msg = `${i18n('stream.permissionDenied')}${toolName}`
    addMessage({ id: '', role: 'system', content: msg })
  } catch (err) {
    addMessage({
      id: '',
      role: 'error',
      content: `${i18n('stream.permissionFailed', '提交权限决策失败：')}${err instanceof Error ? err.message : String(err)}`,
      isError: true,
    })
  }
}

export function createStreamEventHandler({ addMessage, setStreaming, setRunning, setCurReq, setTurnCount }: StreamEventOptions) {
  let streamingContent = ''

  const finalizeStreamingAssistant = (fallback = ' ') => {
    if (deltaFlushTimer) {
      clearTimeout(deltaFlushTimer)
      deltaFlushTimer = null
    }
    if (thinkingFlushTimer) {
      clearTimeout(thinkingFlushTimer)
      thinkingFlushTimer = null
    }
    const finalThinking = pendingThinking
    pendingDelta = ''
    pendingThinking = ''

    useChatStore.setState((state) => {
      const msgs = state.messages
      for (let i = msgs.length - 1; i >= 0; i--) {
        if (msgs[i].role === 'assistant' && msgs[i].isStreaming) {
          const updated = {
            ...msgs[i],
            content: streamingContent || fallback,
            thinking: finalThinking ? (msgs[i].thinking || '') + finalThinking : msgs[i].thinking,
            isStreaming: false,
          }
          return { messages: [...msgs.slice(0, i), updated, ...msgs.slice(i + 1)] }
        }
      }
      return state
    })
  }

  const finish = () => {
    setStreaming(false)
    setRunning(false)
    setCurReq(null)
  }

  // Backpressure control: batch delta updates
  // Reference: Codex StreamCore adaptive drain pattern
  let pendingDelta = ''
  let pendingThinking = ''
  let deltaFlushTimer: ReturnType<typeof setTimeout> | null = null
  let thinkingFlushTimer: ReturnType<typeof setTimeout> | null = null

  const flushDelta = () => {
    if (!pendingDelta) return
    const deltaToFlush = pendingDelta
    pendingDelta = ''

    appendToStreamingAssistant({ content: deltaToFlush })
    deltaFlushTimer = null
  }

  const flushThinking = () => {
    if (!pendingThinking) return
    const thinkingToFlush = pendingThinking
    pendingThinking = ''
    appendToStreamingAssistant({ thinking: thinkingToFlush })
    thinkingFlushTimer = null
  }

  const appendToStreamingAssistant = (patch: { content?: string; thinking?: string }) => {
    useChatStore.setState((state) => {
      const msgs = state.messages
      for (let i = msgs.length - 1; i >= 0; i--) {
        if (msgs[i].role === 'assistant' && msgs[i].isStreaming) {
          const updated = {
            ...msgs[i],
            content: patch.content ? msgs[i].content + patch.content : msgs[i].content,
            thinking: patch.thinking ? (msgs[i].thinking || '') + patch.thinking : msgs[i].thinking,
          }
          return { messages: [...msgs.slice(0, i), updated, ...msgs.slice(i + 1)] }
        }
      }
      if (patch.thinking) {
        return {
          messages: [...msgs, {
            id: `thinking-${Date.now()}`,
            role: 'assistant' as const,
            content: '',
            thinking: patch.thinking,
            isStreaming: true,
          }],
        }
      }
      return state
    })
  }

  const handler = (event: string, payload: Record<string, unknown>) => {
    switch (event) {
      case 'delta': {
        const deltaText = (payload.text || payload.delta || '') as string
        if (deltaText) {
          streamingContent += deltaText
          pendingDelta += deltaText

          if (pendingDelta.length >= STREAM_FLUSH_CHAR_LIMIT) flushDelta()
          else if (!deltaFlushTimer) deltaFlushTimer = setTimeout(flushDelta, STREAM_FLUSH_INTERVAL_MS)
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
          runId: String(payload.run_id || ''),
          requestId: String(payload.request_id || ''),
          toolCallId: String(payload.id || payload.callId || payload.call_id || ''),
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
          isError: Boolean(payload.isError ?? payload.is_error),
          runId: String(payload.run_id || ''),
          requestId: String(payload.request_id || ''),
          toolCallId: String(payload.callId || payload.call_id || payload.id || ''),
        })
        break
      }
      case 'thinking': {
        const thinkText = (payload.text || payload.thinking || '') as string
        if (thinkText) {
          pendingThinking += thinkText
          if (pendingThinking.length >= STREAM_FLUSH_CHAR_LIMIT) flushThinking()
          else if (!thinkingFlushTimer) thinkingFlushTimer = setTimeout(flushThinking, STREAM_FLUSH_INTERVAL_MS)
        }
        break
      }
      case 'execution_summary': {
        addMessage({
          id: '',
          role: 'system',
          content: formatExecutionSummary(payload),
          actions: [
            { label: i18n('stream.actionViewActivity'), tab: 'agents' },
            { label: i18n('stream.actionViewValidation'), tab: 'diagnostics' },
          ],
        })
        break
      }
      case 'task_run': {
        const status = String(payload.status || 'running')
        const statusMessage = String(payload.message || '')
        addMessage({
          id: '',
          role: 'system',
          content: statusMessage || taskRunStatusLabel(status),
          runId: String(payload.run_id || ''),
          requestId: String(payload.request_id || ''),
          runStatus: status,
          statusMessage,
        })
        break
      }
      case 'execution_plan': {
        addMessage({
          id: '',
          role: 'system',
          content: formatExecutionPlan(payload),
          actions: [
            { label: i18n('stream.actionViewActivity'), tab: 'agents' },
            { label: i18n('stream.actionViewValidation'), tab: 'diagnostics' },
          ],
        })
        break
      }
      case 'execution_loop': {
        addMessage({
          id: '',
          role: 'system',
          content: formatExecutionLoop(payload),
          actions: [{ label: i18n('stream.actionViewActivity'), tab: 'agents' }],
        })
        break
      }
      case 'execution_retry': {
        const retry = payload as ExecutionRetryPayload
        addMessage({
          id: '',
          role: 'system',
          content: `${i18n('stream.retryAttempt')}${retry.attempt || 1}${i18n('stream.retryAttemptUnit')}${retry.failed ? `${i18n('stream.retryFailedCount')}${retry.failed}${i18n('stream.retryFailedUnit')}` : ''}`,
          actions: [
            { label: i18n('stream.actionViewValidation'), tab: 'diagnostics' },
            { label: i18n('stream.actionViewActivity'), tab: 'agents' },
          ],
        })
        break
      }
      case 'validation_start': {
        addMessage({
          id: '',
          role: 'system',
          content: formatValidationStart(payload),
          actions: [{ label: i18n('stream.actionViewValidation'), tab: 'diagnostics' }],
        })
        break
      }
      case 'validation_summary': {
        addMessage({
          id: '',
          role: 'system',
          content: formatValidationSummary(payload),
          actions: [
            { label: i18n('stream.actionViewValidation'), tab: 'diagnostics' },
            { label: i18n('stream.actionViewChanges'), tab: 'changes' },
          ],
        })
        break
      }
      case 'final_report': {
        addMessage({
          id: '',
          role: 'system',
          content: formatFinalReport(payload as FinalReportPayload),
          runId: String(payload.run_id || ''),
          requestId: String(payload.request_id || ''),
          runStatus: String(payload.status || 'done'),
          actions: [
            { label: i18n('stream.actionViewEvidence'), tab: 'events' },
            { label: i18n('stream.actionViewValidation'), tab: 'diagnostics' },
            { label: i18n('stream.actionViewChanges'), tab: 'changes' },
          ],
        })
        break
      }
      case 'permission': {
        const permissionPayload = payload as PermissionPayload
        addMessage({
          id: '',
          role: 'system',
          content: `${i18n('stream.waitingPermission')}${permissionPayload.tool_name || 'tool'}`,
        })
        void handlePermissionRequest(permissionPayload, addMessage)
        break
      }
      case 'permission_resolved': {
        const action = String(payload.action || '')
        const allowed = payload.allowed === true || action === 'allow' || action === 'allow_session'
        const status = String(payload.status || 'resolved')
        addMessage({
          id: '',
          role: 'system',
          content: allowed ? `${i18n('stream.permissionApproved')}（${status}）` : `${i18n('stream.permissionDenied')}（${status}）`,
        })
        break
      }
      case 'content_done': {
        const finalText = (payload.content || payload.text || '') as string
        if (finalText && !streamingContent) streamingContent = finalText
        finalizeStreamingAssistant(finalText || undefined)
        setStreaming(false)
        break
      }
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
          const taskTitle = firstUser?.content?.slice(0, 60) || i18n('stream.taskComplete')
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
      case 'transaction_start':
      case 'transaction_commit':
      case 'transaction_rollback': {
        // 事务生命周期事件：静默记录，不干扰 chat 流；Changes 面板会通过 session_events 展示
        const op = (payload as { data?: { operation?: string } }).data?.operation || event
        console.debug('[stream] transaction lifecycle:', op)
        break
      }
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
