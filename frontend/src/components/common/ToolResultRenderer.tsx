import { useState } from 'react'
import { ChevronDown, ChevronRight, File, Terminal, Search, GitBranch } from 'lucide-react'

interface ToolResultRendererProps {
  toolName: string
  input?: Record<string, unknown>
  result?: string
  isError?: boolean
}

export default function ToolResultRenderer({ toolName, input, result, isError }: ToolResultRendererProps) {
  const [expanded, setExpanded] = useState(!isError)

  if (!result) return null

  // Choose renderer based on tool type
  if (toolName === 'bash' || toolName === 'shell') {
    return <BashResult result={result} isError={isError} expanded={expanded} onToggle={() => setExpanded(!expanded)} />
  }

  if (toolName === 'read' || toolName === 'read_file') {
    return <FileReadResult result={result} input={input} expanded={expanded} onToggle={() => setExpanded(!expanded)} />
  }

  if (toolName === 'grep' || toolName === 'search') {
    return <SearchResult result={result} input={input} expanded={expanded} onToggle={() => setExpanded(!expanded)} />
  }

  if (toolName === 'git_diff' || toolName === 'diff') {
    return <DiffResult result={result} expanded={expanded} onToggle={() => setExpanded(!expanded)} />
  }

  if (toolName === 'git_status') {
    return <GitStatusResult result={result} expanded={expanded} onToggle={() => setExpanded(!expanded)} />
  }

  // Default renderer
  return <DefaultResult result={result} expanded={expanded} onToggle={() => setExpanded(!expanded)} />
}

// Bash command result renderer
function BashResult({ result, isError, expanded, onToggle }: { result: string; isError?: boolean; expanded: boolean; onToggle: () => void }) {
  const lines = result.split('\n')
  const hasOutput = lines.length > 0 && result.trim() !== ''

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs hover:opacity-80 transition-opacity"
        style={{ background: 'var(--bg3)' }}
      >
        <Terminal size={12} style={{ color: isError ? 'var(--red)' : 'var(--green)' }} />
        <span className="font-medium" style={{ color: 'var(--text)' }}>
          {isError ? 'Command Failed' : 'Command Output'}
        </span>
        <span className="ml-auto" style={{ color: 'var(--text2)' }}>
          {lines.length} lines
        </span>
        {expanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
      </button>
      {expanded && hasOutput && (
        <div className="px-3 pb-2 overflow-x-auto max-h-64">
          <pre className="text-xs font-mono whitespace-pre-wrap" style={{ color: 'var(--text)', lineHeight: 1.5 }}>
            {result}
          </pre>
        </div>
      )}
    </div>
  )
}

// File read result renderer
function FileReadResult({ result, input, expanded, onToggle }: { result: string; input?: Record<string, unknown>; expanded: boolean; onToggle: () => void }) {
  const filePath = (input?.file_path || input?.path || 'unknown') as string
  const lines = result.split('\n')

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs hover:opacity-80 transition-opacity"
        style={{ background: 'var(--bg3)' }}
      >
        <File size={12} style={{ color: 'var(--accent)' }} />
        <span className="font-mono font-medium" style={{ color: 'var(--text)' }}>
          {filePath}
        </span>
        <span className="ml-auto" style={{ color: 'var(--text2)' }}>
          {lines.length} lines
        </span>
        {expanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
      </button>
      {expanded && (
        <div className="px-3 pb-2 overflow-x-auto max-h-96">
          <pre className="text-xs font-mono whitespace-pre-wrap" style={{ color: 'var(--text)', lineHeight: 1.6 }}>
            {lines.map((line, i) => (
              <div key={i} className="flex">
                <span className="w-10 shrink-0 text-right pr-2 select-none" style={{ color: 'var(--text2)', opacity: 0.5 }}>
                  {i + 1}
                </span>
                <span>{line}</span>
              </div>
            ))}
          </pre>
        </div>
      )}
    </div>
  )
}

// Search result renderer
function SearchResult({ result, input, expanded, onToggle }: { result: string; input?: Record<string, unknown>; expanded: boolean; onToggle: () => void }) {
  const pattern = (input?.pattern || '') as string
  const lines = result.split('\n').filter(l => l.trim())

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs hover:opacity-80 transition-opacity"
        style={{ background: 'var(--bg3)' }}
      >
        <Search size={12} style={{ color: 'var(--orange)' }} />
        <span className="font-medium" style={{ color: 'var(--text)' }}>
          Search: {pattern}
        </span>
        <span className="ml-auto" style={{ color: 'var(--text2)' }}>
          {lines.length} matches
        </span>
        {expanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
      </button>
      {expanded && (
        <div className="px-3 pb-2 overflow-x-auto max-h-64">
          <pre className="text-xs font-mono whitespace-pre-wrap" style={{ color: 'var(--text)', lineHeight: 1.5 }}>
            {result}
          </pre>
        </div>
      )}
    </div>
  )
}

// Diff result renderer
function DiffResult({ result, expanded, onToggle }: { result: string; expanded: boolean; onToggle: () => void }) {
  const lines = result.split('\n')
  const added = lines.filter(l => l.startsWith('+')).length
  const removed = lines.filter(l => l.startsWith('-')).length

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs hover:opacity-80 transition-opacity"
        style={{ background: 'var(--bg3)' }}
      >
        <GitBranch size={12} style={{ color: 'var(--accent)' }} />
        <span className="font-medium" style={{ color: 'var(--text)' }}>
          Diff
        </span>
        <span className="ml-auto flex gap-2" style={{ fontSize: '10px' }}>
          <span style={{ color: 'var(--green)' }}>+{added}</span>
          <span style={{ color: 'var(--red)' }}>-{removed}</span>
        </span>
        {expanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
      </button>
      {expanded && (
        <div className="px-3 pb-2 overflow-x-auto max-h-64">
          <pre className="text-xs font-mono whitespace-pre-wrap" style={{ lineHeight: 1.5 }}>
            {lines.map((line, i) => {
              let color = 'var(--text)'
              if (line.startsWith('+')) color = 'var(--green)'
              else if (line.startsWith('-')) color = 'var(--red)'
              else if (line.startsWith('@@')) color = 'var(--accent)'
              return <div key={i} style={{ color }}>{line}</div>
            })}
          </pre>
        </div>
      )}
    </div>
  )
}

// Git status renderer
function GitStatusResult({ result, expanded, onToggle }: { result: string; expanded: boolean; onToggle: () => void }) {
  const lines = result.split('\n').filter(l => l.trim())

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs hover:opacity-80 transition-opacity"
        style={{ background: 'var(--bg3)' }}
      >
        <GitBranch size={12} style={{ color: 'var(--green)' }} />
        <span className="font-medium" style={{ color: 'var(--text)' }}>
          Git Status
        </span>
        <span className="ml-auto" style={{ color: 'var(--text2)' }}>
          {lines.length} changes
        </span>
        {expanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
      </button>
      {expanded && (
        <div className="px-3 pb-2 overflow-x-auto">
          <pre className="text-xs font-mono whitespace-pre-wrap" style={{ color: 'var(--text)', lineHeight: 1.5 }}>
            {result}
          </pre>
        </div>
      )}
    </div>
  )
}

// Default result renderer
function DefaultResult({ result, expanded, onToggle }: { result: string; expanded: boolean; onToggle: () => void }) {
  const truncated = result.length > 3000 ? result.slice(0, 3000) + '\n...(truncated)' : result

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs hover:opacity-80 transition-opacity"
        style={{ background: 'var(--bg3)' }}
      >
        <span className="font-medium" style={{ color: 'var(--text)' }}>
          Result
        </span>
        <span className="ml-auto" style={{ color: 'var(--text2)' }}>
          {result.length} chars
        </span>
        {expanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
      </button>
      {expanded && (
        <div className="px-3 pb-2 overflow-x-auto max-h-64">
          <pre className="text-xs font-mono whitespace-pre-wrap" style={{ color: 'var(--text)', lineHeight: 1.5 }}>
            {truncated}
          </pre>
        </div>
      )}
    </div>
  )
}
