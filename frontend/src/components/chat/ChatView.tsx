import { useRef, useEffect } from 'react'
import { useChatStore } from '../../store/chatStore'
import MessageList from './MessageList'
import InputArea from './InputArea'
import TaskLauncher from './TaskLauncher'

export default function ChatView() {
  const messages = useChatStore((s) => s.messages)
  const running = useChatStore((s) => s.running)
  const bottomRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages, running])

  return (
    <main className="flex-1 flex flex-col min-w-0" style={{ background: 'var(--bg)' }}>
      <div className="flex-1 overflow-y-auto" id="messages-container">
        {messages.length === 0 && <TaskLauncher />}
        <MessageList />
        <div ref={bottomRef} />
      </div>
      <InputArea />
    </main>
  )
}
