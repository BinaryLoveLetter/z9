import { useRef, useCallback, useEffect, useState } from 'react'
import { Send, Square, Terminal } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'
import { useSessionStore } from '../../store/sessionStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { useSettingsStore } from '../../store/settingsStore'
import { trackConversationComplete, trackMessages, trackToolUsed } from '../../store/achievementStore'
import { api } from '../../services/api'
import { createSSEStream, pollEvents, showDesktopNotification } from '../../services/sse'
import ContextHints from './ContextHints'
import { getCustomCommands } from '../inspector/CommandsTab'

interface SlashCommand {
  name: string
  description: string
  type: string
  argument_hint?: string
}

export default function InputArea() {
  const { input, setInput, running, setRunning, addMessage, setCurReq, setStreaming, setTurnCount, messages } = useChatStore()
  const { openTabs } = useWorkspaceStore()
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const hasOpenTabs = Object.keys(openTabs).length > 0

  // Autocomplete state (unified for / commands and @ files)
  const [slashCommands, setSlashCommands] = useState<SlashCommand[]>([])
  const [fileList, setFileList] = useState<{ name: string; path: string; isDir: boolean }[]>([])
  const [acOpen, setAcOpen] = useState<'slash' | 'file' | null>(null)
  const [acIndex, setAcIndex] = useState(0)
  const [acQuery, setAcQuery] = useState('')
  const [pendingAutocomplete, setPendingAutocomplete] = useState<{ text: string; trigger: string; id: number } | null>(null)

  // Load commands and file tree on mount
  useEffect(() => {
    api.get<{ commands?: SlashCommand[] }>('/status').then((data) => {
      if (data.commands) setSlashCommands(data.commands.filter((c) => c.type === 'slash' || c.type === 'prompt'))
    }).catch(() => {})
    // Load file tree for @ mentions
    api.get<{ entries?: Array<{ name: string; path: string; is_dir: boolean; children?: unknown[] }> }>('/workspace/tree')
      .then((data) => {
        if (data.entries) {
          const flat: { name: string; path: string; isDir: boolean }[] = []
          const walk = (entries: typeof data.entries) => {
            for (const e of entries || []) {
              flat.push({ name: e.name, path: e.path, isDir: e.is_dir })
              if (e.children) walk(e.children as typeof data.entries)
            }
          }
          walk(data.entries)
          setFileList(flat)
        }
      }).catch(() => {})
  }, [])

  const doSend = useCallback(async () => {
    const text = input.trim()
    if (!text || running) return

    // ! shell mode: execute command directly without AI
    if (text.startsWith('!')) {
      const cmd = text.slice(1).trim()
      if (!cmd) return
      setInput('')
      setRunning(true)
      addMessage({ id: '', role: 'user', content: text })
      try {
        const result = await api.post<{ output?: string; error?: string }>('/status', { action: 'shell', command: cmd })
        addMessage({
          id: '',
          role: 'tool_result',
          content: result.output || result.error || '(no output)',
          toolName: 'shell',
          isError: !!result.error,
        })
      } catch (err) {
        addMessage({ id: '', role: 'error', content: `命令执行失败: ${err}`, isError: true })
      }
      setRunning(false)
      return
    }

    // Normal AI message
    setInput('')
    setRunning(true)
    setStreaming(true)
    addMessage({ id: '', role: 'user', content: text })
    // Show undo toast
    document.dispatchEvent(new CustomEvent('alaric-toast-undo', { detail: text.slice(0, 50) }))
    // Create placeholder for streaming assistant response
    addMessage({ id: '', role: 'assistant', content: '', isStreaming: true })

    try {
      const sid = useSessionStore.getState().currentSessionId || ''
      const data: Record<string, unknown> = await api.post('/start', { session_id: sid, message: text })
      const requestId = data.request_id as string
      const sessionId = data.session_id as string
      setCurReq(requestId)
      // Sync session_id to sessionStore
      if (sessionId) {
        useSessionStore.setState((s) => ({ currentSessionId: sessionId, sessions: s.sessions.some((x) => x.id === sessionId) ? s.sessions : [...s.sessions, { id: sessionId, title: text.slice(0, 30), messageCount: 1, createdAt: new Date().toISOString(), updatedAt: new Date().toISOString() }] }))
      }

      let streamingContent = ''
      const handleEvent = (event: string, payload: Record<string, unknown>) => {
        switch (event) {
          case 'delta': {
            const deltaText = (payload.text || payload.delta || '') as string
            if (deltaText) {
              streamingContent += deltaText
              // Append to last streaming assistant (not tool results)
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
            // Update last streaming assistant message (not tool results)
            const msgs = useChatStore.getState().messages
            for (let i = msgs.length - 1; i >= 0; i--) {
              if (msgs[i].role === 'assistant' && msgs[i].isStreaming) {
                msgs[i] = { ...msgs[i], content: streamingContent || ' ', isStreaming: false }
                useChatStore.setState({ messages: msgs })
                break
              }
            }
            setStreaming(false)
            setRunning(false)
            setCurReq(null)
            // Track achievements
            trackConversationComplete()
            trackMessages(useChatStore.getState().messages.length)
            // Auto-generate digest report
            document.dispatchEvent(new CustomEvent('alaric-digest-auto'))
            // Auto-generate title from first user message
            const latestMsgs = useChatStore.getState().messages
            const firstUser = latestMsgs.find((m) => m.role === 'user')
            // Desktop notification (if enabled)
            if (useSettingsStore.getState().desktopNotify && document.hidden) {
              const taskTitle = firstUser?.content?.slice(0, 60) || '任务完成'
              showDesktopNotification('Alaric', `✅ ${taskTitle}`)
            }
            if (firstUser?.content) {
              const title = firstUser.content.slice(0, 30).replace(/\n/g, ' ')
              const sid2 = useSessionStore.getState().currentSessionId || ''
              api.post('/session/title', { session_id: sid2, title }).catch(() => {})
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
            const closeMsgs = useChatStore.getState().messages
            for (let i = closeMsgs.length - 1; i >= 0; i--) {
              if (closeMsgs[i].role === 'assistant' && closeMsgs[i].isStreaming) {
                closeMsgs[i] = { ...closeMsgs[i], content: streamingContent, isStreaming: false }
                useChatStore.setState({ messages: closeMsgs })
                break
              }
            }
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
  }, [input, running, addMessage, setInput, setRunning, setStreaming, setCurReq, setTurnCount])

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
    const val = e.target.value
    setInput(val)

    const cursorPos = e.target.selectionStart || 0
    const textBeforeCursor = val.slice(0, cursorPos)

    // Detect / for commands
    const slashMatch = textBeforeCursor.match(/(?:^|\s)\/(\S*)$/)
    // Detect @ for file references
    const atMatch = textBeforeCursor.match(/(?:^|\s)@(\S*)$/)

    if (slashMatch && slashCommands.length > 0) {
      setAcQuery(slashMatch[1].toLowerCase())
      setAcIndex(0)
      setAcOpen('slash')
    } else if (atMatch && fileList.length > 0) {
      setAcQuery(atMatch[1].toLowerCase())
      setAcIndex(0)
      setAcOpen('file')
    } else {
      setAcOpen(null)
    }

    const el = e.target
    el.style.height = 'auto'
    el.style.height = Math.min(el.scrollHeight, 200) + 'px'
  }

  // Frontend-only commands (immediate execution, no backend needed)
  const frontendOnlyCommands: string[] = ['copy', 'export', 'zen']

  const builtinFrontendCommands: SlashCommand[] = [
    { name: 'copy', description: '复制最后一条 AI 回复到剪贴板', type: 'slash' },
    { name: 'export', description: '导出当前对话为 Markdown 文件', type: 'slash' },
    { name: 'zen', description: '切换 Zen 模式（全屏沉浸编码）', type: 'slash' },
  ]

  // Compute matching items — backend commands first, frontend-only appended
  const matchingFiles = acOpen === 'file'
    ? fileList.filter((f) => f.name.toLowerCase().includes(acQuery) || f.path.toLowerCase().includes(acQuery)).slice(0, 10)
    : []
  const customCommands: SlashCommand[] = getCustomCommands().map((c) => ({ name: c.name, description: c.description || '自定义命令', type: 'slash' as const }))
  const allCommands = [...builtinFrontendCommands, ...customCommands, ...slashCommands]
  const matchingCommands = acOpen === 'slash'
    ? (acQuery ? allCommands.filter((c) => c.name.includes(acQuery)) : allCommands).slice(0, 8)
    : []

  // Execute frontend-only commands (copy/export/zen)
  const executeFrontendCommand = (name: string) => {
    switch (name) {
      case 'copy': {
        const msgs = useChatStore.getState().messages
        const last = [...msgs].reverse().find((m) => m.role === 'assistant' && m.content)
        if (last) {
          navigator.clipboard.writeText(last.content).then(() => {
            document.dispatchEvent(new CustomEvent('alaric-toast', { detail: '已复制最后一条 AI 回复' }))
          }).catch(() => {})
        }
        break
      }
      case 'export': {
        const msgs = useChatStore.getState().messages
        const md = msgs.map((m) => {
          const role = m.role === 'user' ? 'You' : m.role === 'assistant' ? 'Alaric' : m.role === 'tool' ? `🔧 ${m.toolName || 'tool'}` : m.role
          return `### ${role}\n${m.content}\n`
        }).join('\n')
        const blob = new Blob([`# Alaric 对话记录\n\n${md}`], { type: 'text/markdown' })
        const url = URL.createObjectURL(blob)
        const a = document.createElement('a')
        a.href = url; a.download = `alaric-export-${new Date().toISOString().slice(0, 10)}.md`
        a.click(); URL.revokeObjectURL(url)
        document.dispatchEvent(new CustomEvent('alaric-toast', { detail: '对话已导出为 Markdown 文件' }))
        break
      }
      case 'zen':
        useSettingsStore.getState().toggleZenMode()
        break
    }
  }

  const insertAutocomplete = (text: string, trigger: string) => {
    // Frontend-only commands execute immediately (copy, export, zen)
    if (trigger === '/' && frontendOnlyCommands.includes(text)) {
      setAcOpen(null)
      executeFrontendCommand(text)
      return
    }
    // Custom command: insert the prompt text instead of the command name
    if (trigger === '/') {
      const custom = getCustomCommands().find((c) => c.name === text)
      if (custom) {
        setAcOpen(null)
        setInput(custom.prompt)
        setTimeout(() => { textareaRef.current?.focus(); doSend() }, 50)
        return
      }
    }
    // Backend commands and file refs: insert as text, user sends normally
    const el = textareaRef.current
    if (!el) return
    const val = el.value
    const cursorPos = el.selectionStart || 0
    const textBefore = val.slice(0, cursorPos)
    const textAfter = val.slice(cursorPos)
    const regex = new RegExp(`\\${trigger}(\\S*)$`)
    const newBefore = textBefore.replace(regex, trigger + text + ' ')
    const newVal = newBefore + textAfter
    setInput(newVal)
    setAcOpen(null)
    setTimeout(() => {
      el.focus()
      const newPos = newBefore.length
      el.setSelectionRange(newPos, newPos)
    }, 0)
  }

  useEffect(() => {
    if (!pendingAutocomplete) return
    const timer = setTimeout(() => {
      insertAutocomplete(pendingAutocomplete.text, pendingAutocomplete.trigger)
      setPendingAutocomplete(null)
    }, 0)
    return () => clearTimeout(timer)
  }, [pendingAutocomplete]) // eslint-disable-line react-hooks/exhaustive-deps

  // --- handleKeyDown with unified autocomplete nav ---
  const acItems = acOpen === 'file' ? matchingFiles : acOpen === 'slash' ? matchingCommands : []
  const handleKeyDown = (e: React.KeyboardEvent) => {
    // Autocomplete keyboard nav
    if (acOpen && acItems.length > 0) {
      if (e.key === 'ArrowDown') { e.preventDefault(); setAcIndex((i) => Math.min(i + 1, acItems.length - 1)); return }
      if (e.key === 'ArrowUp') { e.preventDefault(); setAcIndex((i) => Math.max(i - 1, 0)); return }
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault()
        const item = acItems[acIndex]
        const text = 'name' in item ? (item as SlashCommand).name : (item as typeof fileList[0]).path
        insertAutocomplete(text, acOpen === 'file' ? '@' : '/')
        return
      }
      if (e.key === 'Escape') { e.preventDefault(); setAcOpen(null); return }
      if (e.key === 'Tab') {
        e.preventDefault()
        const item = acItems[acIndex]
        const text = 'name' in item ? (item as SlashCommand).name : (item as typeof fileList[0]).path
        insertAutocomplete(text, acOpen === 'file' ? '@' : '/')
        return
      }
    }

    if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); doSend() }
  }

  // Monaco editor content for active tab

  return (
    <div className="border-t shrink-0" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <ContextHints />
      {/* Unified autocomplete dropdown */}
      {acOpen && acItems.length > 0 && (
        <div className="mx-2 mb-0 rounded-lg overflow-hidden border shadow-lg"
          style={{ background: 'var(--bg2)', borderColor: 'var(--border)', maxHeight: 260, overflowY: 'auto' }}>
          {acOpen === 'file' && matchingFiles.map((f, i) => (
            <button
              key={f.path}
              onMouseDown={(e) => { e.preventDefault(); setPendingAutocomplete({ text: f.path, trigger: '@', id: Date.now() }) }}
              className="w-full flex items-center gap-2 px-3 py-2 text-left text-xs transition-colors"
              style={{
                background: i === acIndex ? 'var(--bg3)' : 'transparent',
                color: i === acIndex ? 'var(--text)' : 'var(--text2)',
              }}>
              <span style={{ color: f.isDir ? 'var(--accent)' : 'var(--text2)', fontSize: '11px' }}>
                {f.isDir ? '📁' : '📄'}
              </span>
              <span className="font-mono truncate" style={{ color: 'var(--text)' }}>@{f.path}</span>
              <span className="ml-auto text-xs opacity-40" style={{ fontSize: '9px' }}>
                {f.isDir ? '目录' : '文件'}
              </span>
            </button>
          ))}
          {/* Line number hint when typing # */}
          {acOpen === 'file' && acQuery.includes('#') && (
            <div className="px-3 py-1.5 text-xs" style={{ color: 'var(--text2)', fontSize: '10px', background: 'var(--bg3)' }}>
              💡 行号引用：<code style={{ color: 'var(--accent)' }}>@文件#L10-20</code> 添加行号，如 <code style={{ color: 'var(--accent)' }}>@{matchingFiles[0]?.path}#L10</code>
            </div>
          )}
          {acOpen === 'slash' && matchingCommands.map((cmd, i) => (
            <button
              key={cmd.name}
              onMouseDown={(e) => { e.preventDefault(); setPendingAutocomplete({ text: cmd.name, trigger: '/', id: Date.now() }) }}
              className="w-full flex items-center gap-2 px-3 py-2 text-left text-xs transition-colors"
              style={{
                background: i === acIndex ? 'var(--bg3)' : 'transparent',
                color: i === acIndex ? 'var(--text)' : 'var(--text2)',
              }}>
              <Terminal size={10} style={{ color: 'var(--accent)', flexShrink: 0 }} />
              <span className="font-mono font-bold" style={{ color: 'var(--text)' }}>/{cmd.name}</span>
              {cmd.argument_hint && (
                <span style={{ color: 'var(--text2)', opacity: 0.6, fontSize: '10px' }}>{cmd.argument_hint}</span>
              )}
              <span className="flex-1" />
              <span className="truncate max-w-[140px]" style={{ fontSize: '10px', opacity: 0.5 }}>
                {cmd.description}
              </span>
            </button>
          ))}
          <div className="px-3 py-1 text-xs flex items-center gap-3" style={{ color: 'var(--text2)', fontSize: '9px', background: 'var(--bg2)', borderTop: '1px solid var(--border)' }}>
            <span>↑↓</span><span>↵/Tab</span><span>Esc</span>
            <span className="ml-auto">{acOpen === 'file' ? `@文件引用 (${matchingFiles.length})` : `命令 (${matchingCommands.length})`}</span>
          </div>
        </div>
      )}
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

