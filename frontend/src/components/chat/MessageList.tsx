import { useChatStore } from '../../store/chatStore'
import type { ChatMessage } from '../../store/chatStore'
import { Bot, User, AlertCircle, Copy, RefreshCw } from 'lucide-react'
import MarkdownRenderer from '../common/Markdown'
import ToolCard from '../common/ToolCard'
import MascotAvatar from '../common/MascotAvatar'
import { useState, useEffect } from 'react'

const MAX_VISIBLE = 200

export default function MessageList() {
  const messages = useChatStore((s) => s.messages)
  const count = messages.length
  const [showAll, setShowAll] = useState(false)

  // Update page title only when message count changes
  useEffect(() => {
    document.title = count > 0 ? `Alaric · ${count} 条消息` : 'Alaric'
  }, [count])

  // Virtual scroll: only render last N messages for performance
  const visible = messages.length > MAX_VISIBLE && !showAll
    ? messages.slice(messages.length - MAX_VISIBLE)
    : messages

  return (
    <div className="px-4 py-3 space-y-3">
      {messages.length > MAX_VISIBLE && !showAll && (
        <button
          onClick={() => setShowAll(true)}
          className="w-full text-center text-xs py-1 rounded transition-colors hover:opacity-80"
          style={{ color: 'var(--accent)', cursor: 'pointer' }}
        >
          显示全部 {messages.length} 条消息（当前仅显示最近 {MAX_VISIBLE} 条）
        </button>
      )}
      {showAll && messages.length > MAX_VISIBLE && (
        <button
          onClick={() => setShowAll(false)}
          className="w-full text-center text-xs py-1 rounded transition-colors hover:opacity-80"
          style={{ color: 'var(--text2)', cursor: 'pointer' }}
        >
          收起历史消息，仅显示最近 {MAX_VISIBLE} 条
        </button>
      )}
      {visible.map((msg) => (
        <MessageBlock key={msg.id} msg={msg} />
      ))}
    </div>
  )
}

function formatTime(ts: number): string {
  const diff = Date.now() - ts
  const sec = Math.floor(diff / 1000)
  if (sec < 60) return '刚刚'
  const min = Math.floor(sec / 60)
  if (min < 60) return `${min}分钟前`
  const hour = Math.floor(min / 60)
  if (hour < 24) return `${hour}小时前`
  return new Date(ts).toLocaleDateString('zh-CN')
}

function MessageBlock({ msg }: { msg: ChatMessage }) {
  const [collapsed, setCollapsed] = useState(false)
  const [hovered, setHovered] = useState(false)
  const [, setTick] = useState(0)

  // Refresh relative timestamps every 30s
  useEffect(() => {
    const timer = setInterval(() => setTick((t) => t + 1), 30000)
    return () => clearInterval(timer)
  }, [])

  const copyText = () => {
    navigator.clipboard.writeText(msg.content).then(() => {
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: '已复制' }))
    }).catch(() => {})
  }

  const retry = () => {
    // Re-send this user message
    if (msg.content) {
      useChatStore.getState().setInput(msg.content)
      document.dispatchEvent(new CustomEvent('alaric-send-message'))
    }
  }

  if (msg.role === 'tool' || msg.role === 'tool_result') {
    return (
      <ToolCard
        name={msg.toolName || 'tool'}
        input={msg.toolInput}
        result={msg.toolResult || msg.content}
        isError={msg.isError}
        isResult={msg.role === 'tool_result'}
        collapsed={collapsed}
        onToggle={() => setCollapsed(!collapsed)}
      />
    )
  }

  const isUser = msg.role === 'user'
  const isError = msg.role === 'error'
  const isAssistant = msg.role === 'assistant'

  const Icon = isUser ? User : isError ? AlertCircle : Bot
  const bgColor = isError ? 'rgba(248,81,73,0.08)' : isUser ? 'var(--bg2)' : 'transparent'
  const borderColor = isError ? 'var(--red)' : isUser ? 'var(--accent)' : 'var(--border)'

  return (
    <div className="flex gap-3 animate-fade-in group" onMouseEnter={() => setHovered(true)} onMouseLeave={() => setHovered(false)}>
      {/* Avatar: mascot when streaming (thinking), icon otherwise */}
      {isAssistant && msg.isStreaming ? (
        <div className="shrink-0 mt-0.5" style={{ width: 22, height: 22 }}>
          <MascotAvatar active size={22} />
        </div>
      ) : (
        <div className="w-6 h-6 rounded-full flex items-center justify-center shrink-0 mt-0.5"
          style={{ background: isUser ? 'var(--accent)' : isError ? 'var(--red)' : 'var(--purple)' }}>
          <Icon size={13} color="#fff" />
        </div>
      )}
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2">
          <div className="text-xs font-medium mb-1 flex-1" style={{ color: 'var(--text2)' }}>
            {isUser ? 'You' : isError ? 'Error' : 'Alaric'}
            {msg.timestamp && <span className="ml-2" style={{ opacity: 0.5, fontSize: '10px' }}>{formatTime(msg.timestamp)}</span>}
            {msg.turnNumber && <span className="ml-2">Turn {msg.turnNumber}</span>}
          </div>
          {hovered && !msg.isStreaming && (
            <div className="flex items-center gap-1 mb-1">
              <button onClick={copyText} className="p-0.5 rounded transition-colors hover:opacity-80" style={{ color: 'var(--text2)' }} title="复制">
                <Copy size={11} />
              </button>
              {isUser && (
                <button onClick={retry} className="p-0.5 rounded transition-colors hover:opacity-80" style={{ color: 'var(--text2)' }} title="重新发送">
                  <RefreshCw size={11} />
                </button>
              )}
            </div>
          )}
        </div>
        <div className="rounded-lg p-3 text-sm leading-relaxed" style={{ background: bgColor, borderLeft: `3px solid ${borderColor}` }}>
          {isUser ? (
            <p className="whitespace-pre-wrap">{msg.content}</p>
          ) : (
            <MarkdownRenderer content={msg.content} />
          )}
        </div>
      </div>
    </div>
  )
}
