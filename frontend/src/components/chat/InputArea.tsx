import { useRef, useCallback, useEffect } from 'react'
import { Send, Square } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'
import { useSessionStore } from '../../store/sessionStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { trackConversationComplete, trackMessages, trackToolUsed } from '../../store/achievementStore'
import { api, createSSEStream } from '../../services/api'
import TabBar from '../editor/TabBar'
import MonacoEditor from '../editor/MonacoEditor'
import ContextHints from './ContextHints'

export default function InputArea() {
  const { input, setInput, running, setRunning, addMessage, setCurReq, setStreaming, setTurnCount, appendToLastMessage, messages } = useChatStore()
  const { openTabs, activeTab, diagnostics } = useWorkspaceStore()
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const hasOpenTabs = Object.keys(openTabs).length > 0

  const doSend = useCallback(async () => {
    const text = input.trim()
    if (!text || running) return

    setInput('')
    setRunning(true)
    setStreaming(true)
    addMessage({ id: '', role: 'user', content: text })
    // Create placeholder for streaming assistant response
    addMessage({ id: '', role: 'assistant', content: '', isStreaming: true })

    try {
      const data: Record<string, unknown> = await api.post('/start', { message: text })
      const requestId = data.request_id as string
      setCurReq(requestId)

      let streamingContent = ''
      const handleEvent = (event: string, payload: Record<string, unknown>) => {
        switch (event) {
          case 'delta': {
            const deltaText = (payload.text || payload.delta || '') as string
            if (deltaText) {
              streamingContent += deltaText
              appendToLastMessage(deltaText)
            }
            break
          }
          case 'tool_call': {
            // Finalize streaming content, add tool card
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
            if (thinkText) {
              addMessage({ id: '', role: 'system', content: thinkText })
            }
            break
          }
          case 'content_done':
          case 'done': {
            useChatStore.getState().updateLastMessage(streamingContent || ' ')
            setStreaming(false)
            setRunning(false)
            setCurReq(null)
            // Track achievements
            trackConversationComplete()
            trackMessages(useChatStore.getState().messages.length)
            // Auto-generate digest report
            document.dispatchEvent(new CustomEvent('alaric-digest-auto'))
            // Auto-generate title from first user message
            const msgs = useChatStore.getState().messages
            const firstUser = msgs.find((m) => m.role === 'user')
            if (firstUser?.content) {
              const title = firstUser.content.slice(0, 30).replace(/\n/g, ' ')
              api.post('/session/title', { session_id: '', title }).catch(() => {})
            }
            break
          }
          case 'error': {
            // Remove any stale streaming placeholder
            const all = useChatStore.getState().messages
            const tail = all[all.length - 1]
            if (tail?.isStreaming && tail?.role === 'assistant' && !tail.content) {
              useChatStore.setState({ messages: all.slice(0, -1) })
            }
            addMessage({ id: '', role: 'error', content: payload.message as string || 'Unknown error', isError: true })
            setStreaming(false)
            setRunning(false)
            setCurReq(null)
            break
          }
          case 'turn_start': {
            setTurnCount((payload.turn as number) || 0)
            break
          }
          case 'usage': {
            break
          }
        }
      }

      const controller = createSSEStream(
        requestId,
        (event: string, data: unknown) => handleEvent(event, (data as Record<string, unknown>) || {}),
        () => {
          if (streamingContent) {
            useChatStore.getState().updateLastMessage(streamingContent)
          }
          setStreaming(false)
          setRunning(false)
          setCurReq(null)
        },
        () => {
          // Fall back to polling
          document.dispatchEvent(new CustomEvent('alaric-toast', { detail: 'SSE 连接失败，已切换到轮询模式' }))
          pollEvents(requestId, handleEvent)
        }
      )
      ;(window as unknown as Record<string, unknown>).__sseController = controller
    } catch (err) {
      // Remove stale streaming placeholder before adding error
      const msgs = useChatStore.getState().messages
      const last = msgs[msgs.length - 1]
      if (last?.isStreaming && last?.role === 'assistant') {
        useChatStore.setState({ messages: msgs.slice(0, -1) })
      }
      addMessage({ id: '', role: 'error', content: `请求失败: ${err}`, isError: true })
      setRunning(false)
      setStreaming(false)
      setCurReq(null)
    }
  }, [input, running, addMessage, setInput, setRunning, setStreaming, setCurReq, setTurnCount, appendToLastMessage])

  // Auto-focus + Ctrl+Enter send + new-session via custom events
  useEffect(() => {
    textareaRef.current?.focus()
    const handler = () => doSend()
    const focusHandler = () => textareaRef.current?.focus()
    const newSessionHandler = () => {
      // Abort running request, clear messages, reset state
      const chat = useChatStore.getState()
      if (chat.running) {
        const ctrl = (window as unknown as Record<string, unknown>).__sseController as AbortController | undefined
        if (ctrl) ctrl.abort()
      }
      chat.clearMessages()
      chat.setRunning(false)
      chat.setStreaming(false)
      chat.setCurReq(null)
      useSessionStore.getState().setCurrentSession(null) // clear session selection
    }
    document.addEventListener('alaric-send-message', handler)
    document.addEventListener('alaric-focus-input', focusHandler)
    document.addEventListener('alaric-new-session', newSessionHandler)
    return () => {
      document.removeEventListener('alaric-send-message', handler)
      document.removeEventListener('alaric-focus-input', focusHandler)
      document.removeEventListener('alaric-new-session', newSessionHandler)
    }
  }, [doSend])

  const saveFile = useCallback(async () => {
    const { activeTab, openTabs, markTabSaved, setDiagnostics } = useWorkspaceStore.getState()
    if (!activeTab || !openTabs[activeTab]) return
    try {
      await api.post('/workspace/save', { path: activeTab, content: openTabs[activeTab].content })
      markTabSaved(activeTab)
      // Fetch diagnostics after save
      api.get<{ diagnostics?: Array<{ line: number; column: number; message: string; severity: string }> }>('/status')
        .then((data) => {
          if (data.diagnostics) {
            setDiagnostics(data.diagnostics.map((d) => ({
              line: d.line, column: d.column, message: d.message,
              severity: (d.severity === 'error' ? 'error' : d.severity === 'warning' ? 'warning' : 'info') as 'error' | 'warning' | 'info',
            })))
          }
        }).catch(() => {})
    } catch {
      // ignore save errors for now
    }
  }, [])

  const abort = useCallback(async () => {
    const { curReq } = useChatStore.getState()
    const ctrl = (window as unknown as Record<string, unknown>).__sseController as AbortController | undefined
    if (ctrl) ctrl.abort()
    if (curReq) {
      await api.post('/abort', { request_id: curReq }).catch(() => {})
    }
    setRunning(false)
    setStreaming(false)
    setCurReq(null)
  }, [setRunning, setStreaming, setCurReq])

  const handleInput = (e: React.ChangeEvent<HTMLTextAreaElement>) => {
    setInput(e.target.value)
    const el = e.target
    el.style.height = 'auto'
    el.style.height = Math.min(el.scrollHeight, 200) + 'px'
  }

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      doSend()
    }
  }

  // Monaco editor content for active tab
  const activeContent = activeTab && openTabs[activeTab] ? openTabs[activeTab].content : ''

  return (
    <div className="border-t shrink-0" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <TabBar />
      {hasOpenTabs && activeTab && (
        <div className="border-b" style={{ borderColor: 'var(--border)' }}>
          <MonacoEditor
            value={activeContent}
            filename={activeTab}
            height="220px"
            onChange={(content) => {
              useWorkspaceStore.getState().updateTabContent(activeTab, content)
            }}
            onSend={doSend}
            onSave={saveFile}
            diagnostics={diagnostics}
          />
        </div>
      )}
      <ContextHints />
      <div className="flex items-end gap-2 rounded-lg p-2 m-2" style={{ background: 'var(--bg3)' }}>
        <textarea
          ref={textareaRef}
          value={input}
          onChange={handleInput}
          onKeyDown={handleKeyDown}
          placeholder={running ? '处理中...' : hasOpenTabs ? '编辑代码或输入指令... (Ctrl+Enter 发送)' : messages.length > 0 ? '继续对话... (Shift+Enter 换行)' : '描述任务，例如：帮我写一个 HTTP 服务...'}
          disabled={running}
          rows={hasOpenTabs ? 1 : 3}
          className="flex-1 bg-transparent border-none outline-none resize-none text-sm"
          style={{ color: 'var(--text)' }}
        />
        <div className="flex items-center gap-1">
          {running ? (
            <button onClick={abort} className="p-1.5 rounded transition-colors"
              style={{ background: 'var(--red)', color: '#fff' }}>
              <Square size={14} fill="#fff" />
            </button>
          ) : (
            <button onClick={doSend} className="p-1.5 rounded transition-colors"
              style={{ background: input.trim() || hasOpenTabs ? 'var(--accent)' : 'var(--bg3)', color: input.trim() || hasOpenTabs ? '#fff' : 'var(--text2)' }}>
              <Send size={14} />
            </button>
          )}
        </div>
      </div>
    </div>
  )
}

function pollEvents(
  requestId: string,
  handler: (event: string, payload: Record<string, unknown>) => void,
  after = 0,
  retryCount = 0
) {
  const MAX_RETRIES = 3
  const timer = setInterval(async () => {
    try {
      const data = await api.get<{ events?: Array<{ type: string; data?: unknown }>; done?: boolean }>(
        `/poll?request_id=${requestId}&after=${after}`
      )
      if (data.events) {
        for (const ev of data.events) {
          handler(ev.type, (ev.data as Record<string, unknown>) || {})
        }
        after += data.events.length
      }
      if (data.done) {
        clearInterval(timer)
        handler('done', {})
      }
    } catch {
      clearInterval(timer)
      // Auto-retry SSE with backoff
      if (retryCount < MAX_RETRIES) {
        const delay = Math.min(1000 * Math.pow(2, retryCount), 8000)
        document.dispatchEvent(new CustomEvent('alaric-toast', {
          detail: `连接中断，${delay / 1000}s 后自动重试 (${retryCount + 1}/${MAX_RETRIES})`
        }))
        setTimeout(() => {
          pollEvents(requestId, handler, after, retryCount + 1)
        }, delay)
      } else {
        document.dispatchEvent(new CustomEvent('alaric-toast', {
          detail: '连接失败，请检查网络后重试'
        }))
      }
    }
  }, Math.min(300 + retryCount * 200, 1000))
  return timer
}
