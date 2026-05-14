import { useRef, useCallback } from 'react'
import { Send, Square } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { api, createSSEStream } from '../../services/api'
import TabBar from '../editor/TabBar'
import MonacoEditor from '../editor/MonacoEditor'

export default function InputArea() {
  const { input, setInput, running, setRunning, addMessage, setCurReq, setStreaming, setTurnCount } = useChatStore()
  const { openTabs, activeTab } = useWorkspaceStore()
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const hasOpenTabs = Object.keys(openTabs).length > 0

  const doSend = useCallback(async () => {
    const text = input.trim()
    if (!text || running) return

    setInput('')
    setRunning(true)
    setStreaming(true)
    addMessage({ id: '', role: 'user', content: text })

    try {
      const data: Record<string, unknown> = await api.post('/start', { message: text })
      const requestId = data.request_id as string
      setCurReq(requestId)

      const controller = createSSEStream(
        requestId,
        (event: string, data: unknown) => {
          const payload = (data as Record<string, unknown>) || {}
          switch (event) {
            case 'delta':
              setStreaming(true)
              break
            case 'content_done':
              setStreaming(false)
              setRunning(false)
              setCurReq(null)
              break
            case 'error':
              addMessage({ id: '', role: 'error', content: payload.message as string || 'Unknown error', isError: true })
              setStreaming(false)
              setRunning(false)
              setCurReq(null)
              break
            case 'turn_start':
              setTurnCount((payload.turn as number) || 0)
              break
          }
        },
        () => {
          setStreaming(false)
          setRunning(false)
          setCurReq(null)
        },
        () => {
          pollEvents(requestId, (event: string, payload: Record<string, unknown>) => {
            switch (event) {
              case 'delta': setStreaming(true); break
              case 'content_done':
                setStreaming(false); setRunning(false); setCurReq(null); break
              case 'error':
                addMessage({ id: '', role: 'error', content: payload.message as string || 'Unknown error', isError: true })
                setStreaming(false); setRunning(false); setCurReq(null); break
              case 'turn_start': setTurnCount((payload.turn as number) || 0); break
            }
          })
        }
      )
      ;(window as unknown as Record<string, unknown>).__sseController = controller
    } catch (err) {
      addMessage({ id: '', role: 'error', content: `请求失败: ${err}`, isError: true })
      setRunning(false)
      setStreaming(false)
      setCurReq(null)
    }
  }, [input, running])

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
  }, [])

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
      {/* File tabs bar when files are open */}
      <TabBar />

      {/* Monaco editor for open files */}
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
          />
        </div>
      )}

      {/* Chat input area */}
      <div className="flex items-end gap-2 rounded-lg p-2 m-2" style={{ background: 'var(--bg3)' }}>
        <textarea
          ref={textareaRef}
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={running ? '处理中...' : '输入消息或任务描述...'}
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
  after = 0
) {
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
        handler('content_done', {})
      }
    } catch {
      clearInterval(timer)
    }
  }, 300)
  return timer
}
