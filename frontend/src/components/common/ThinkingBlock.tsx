import { useState } from 'react'
import { Brain, ChevronDown, ChevronRight } from 'lucide-react'

interface ThinkingBlockProps {
  content: string
  isStreaming?: boolean
}

export default function ThinkingBlock({ content, isStreaming }: ThinkingBlockProps) {
  const [expanded, setExpanded] = useState(false)

  if (!content) return null

  const truncated = content.length > 200 ? content.slice(0, 200) + '...' : content
  const displayContent = expanded ? content : truncated

  return (
    <div className="my-2 rounded-lg overflow-hidden animate-fade-in" style={{ background: 'var(--bg3)', border: '1px solid var(--border)' }}>
      <button
        onClick={() => setExpanded(!expanded)}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs hover:opacity-80 transition-opacity"
      >
        <Brain size={14} style={{ color: 'var(--purple)' }} />
        <span className="font-medium" style={{ color: 'var(--text)' }}>
          {isStreaming ? 'Thinking...' : 'Thinking'}
        </span>
        <span className="ml-auto" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          {content.length} chars
        </span>
        {expanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
      </button>
      {expanded && (
        <div className="px-3 pb-2 overflow-x-auto max-h-48">
          <pre className="text-xs font-mono whitespace-pre-wrap" style={{ color: 'var(--text2)', lineHeight: 1.5, fontStyle: 'italic' }}>
            {displayContent}
          </pre>
        </div>
      )}
    </div>
  )
}
