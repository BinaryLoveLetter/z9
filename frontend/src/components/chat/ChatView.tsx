import { useRef, useEffect, useState } from 'react'
import { useChatStore } from '../../store/chatStore'
import MessageList from './MessageList'
import InputArea from './InputArea'
import TaskLauncher from './TaskLauncher'
import SessionTabs from './SessionTabs'
import { ChevronDown } from 'lucide-react'

export default function ChatView() {
  const messages = useChatStore((s) => s.messages)
  const running = useChatStore((s) => s.running)
  const bottomRef = useRef<HTMLDivElement>(null)
  const containerRef = useRef<HTMLDivElement>(null)
  const [showScrollBtn, setShowScrollBtn] = useState(false)

  // Auto-scroll to bottom on new messages
  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages, running])

  // Track scroll position to show/hide "scroll to bottom" button
  useEffect(() => {
    const el = containerRef.current
    if (!el) return
    const check = () => {
      const dist = el.scrollHeight - el.scrollTop - el.clientHeight
      setShowScrollBtn(dist > 120)
    }
    el.addEventListener('scroll', check, { passive: true })
    check()
    return () => el.removeEventListener('scroll', check)
  }, [])

  const scrollToBottom = () => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }

  return (
    <main className="flex-1 flex flex-col min-w-0 relative" style={{ background: 'var(--bg)' }}>
      <SessionTabs />
      <div ref={containerRef} className="flex-1 overflow-y-auto" id="messages-container">
        {messages.length === 0 && <TaskLauncher />}
        <MessageList />
        <div ref={bottomRef} />
      </div>
      {showScrollBtn && (
        <button
          onClick={scrollToBottom}
          className="absolute bottom-[60px] right-4 z-10 w-8 h-8 rounded-full flex items-center justify-center shadow-lg transition-all hover:scale-110"
          style={{ background: 'var(--accent)', color: '#fff' }}
          title="回到底部"
        >
          <ChevronDown size={16} />
        </button>
      )}
      <InputArea />
    </main>
  )
}
