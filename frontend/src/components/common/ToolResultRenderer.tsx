import { memo, useCallback, useMemo, useState } from 'react'
import { ChevronDown, ChevronRight, File, Terminal, Search, GitBranch } from 'lucide-react'

interface ToolResultRendererProps {
  toolName: string
  input?: Record<string, unknown>
  result?: string
  isError?: boolean
}

const MAX_RENDERED_TOOL_LINES = 400

function getVisibleLines(lines: string[], showAll: boolean) {
  return showAll || lines.length <= MAX_RENDERED_TOOL_LINES ? lines : lines.slice(0, MAX_RENDERED_TOOL_LINES)
}

const HiddenLinesToggle = memo(function HiddenLinesToggle({ hiddenLineCount, onShowAll }: { hiddenLineCount: number; onShowAll: () => void }) {
  if (hiddenLineCount <= 0) return null
  return (
    <button
      type="button"
      onClick={onShowAll}
      className="mt-2 rounded px-2 py-1 text-xs hover:opacity-80"
      style={{ background: 'var(--bg3)', border: '1px solid var(--border)', color: 'var(--text2)' }}
    >
      Show all {hiddenLineCount} hidden lines
    </button>
  )
})

function ToolResultRenderer({ toolName, input, result, isError }: ToolResultRendererProps) {
  const [expanded, setExpanded] = useState(!isError)
  const toggleExpanded = useCallback(() => setExpanded((value) => !value), [])

  if (!result) return null

  // Choose renderer based on tool type
  if (toolName === 'bash' || toolName === 'shell') {
    return <BashResult result={result} isError={isError} expanded={expanded} onToggle={toggleExpanded} />
  }

  if (toolName === 'read' || toolName === 'read_file') {
    return <FileReadResult result={result} input={input} expanded={expanded} onToggle={toggleExpanded} />
  }

  if (toolName === 'grep' || toolName === 'search') {
    return <SearchResult result={result} input={input} expanded={expanded} onToggle={toggleExpanded} />
  }

  if (toolName === 'git_diff' || toolName === 'diff') {
    return <DiffResult result={result} expanded={expanded} onToggle={toggleExpanded} />
  }

  if (toolName === 'git_status') {
    return <GitStatusResult result={result} expanded={expanded} onToggle={toggleExpanded} />
  }

  // Default renderer
  return <DefaultResult result={result} expanded={expanded} onToggle={toggleExpanded} />
}

// Bash command result renderer
const BashResult = memo(function BashResult({ result, isError, expanded, onToggle }: { result: string; isError?: boolean; expanded: boolean; onToggle: () => void }) {
  const [showAll, setShowAll] = useState(false)
  const showAllLines = useCallback(() => setShowAll(true), [])
  const { lines, lineCount, hasOutput } = useMemo(() => {
    const lines = result.split('\n')
    return { lines, lineCount: lines.length, hasOutput: lines.length > 0 && result.trim() !== '' }
  }, [result])
  const visibleText = useMemo(() => getVisibleLines(lines, showAll).join('\n'), [lines, showAll])
  const hiddenLineCount = showAll ? 0 : Math.max(0, lineCount - MAX_RENDERED_TOOL_LINES)

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        type="button"
        aria-expanded={expanded}
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs hover:opacity-80 transition-opacity"
        style={{ background: 'var(--bg3)' }}
      >
        <Terminal size={12} style={{ color: isError ? 'var(--red)' : 'var(--green)' }} />
        <span className="font-medium" style={{ color: 'var(--text)' }}>
          {isError ? 'Command Failed' : 'Command Output'}
        </span>
        <span className="ml-auto" style={{ color: 'var(--text2)' }}>
          {lineCount} lines
        </span>
        {expanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
      </button>
      {expanded && hasOutput && (
        <div className="px-3 pb-2 overflow-x-auto max-h-64">
          <pre className="text-xs font-mono whitespace-pre-wrap" style={{ color: 'var(--text)', lineHeight: 1.5 }}>
            {visibleText}
          </pre>
          <HiddenLinesToggle hiddenLineCount={hiddenLineCount} onShowAll={showAllLines} />
        </div>
      )}
    </div>
  )
})

// File read result renderer
const FileReadResult = memo(function FileReadResult({ result, input, expanded, onToggle }: { result: string; input?: Record<string, unknown>; expanded: boolean; onToggle: () => void }) {
  const [showAll, setShowAll] = useState(false)
  const showAllLines = useCallback(() => setShowAll(true), [])
  const filePath = (input?.file_path || input?.path || 'unknown') as string
  const lines = useMemo(() => result.split('\n'), [result])
  const visibleLines = useMemo(() => getVisibleLines(lines, showAll), [lines, showAll])
  const hiddenLineCount = showAll ? 0 : Math.max(0, lines.length - MAX_RENDERED_TOOL_LINES)

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        type="button"
        aria-expanded={expanded}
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
            {visibleLines.map((line, i) => (
              <div key={i} className="flex">
                <span className="w-10 shrink-0 text-right pr-2 select-none" style={{ color: 'var(--text2)', opacity: 0.5 }}>
                  {i + 1}
                </span>
                <span>{line}</span>
              </div>
            ))}
          </pre>
          <HiddenLinesToggle hiddenLineCount={hiddenLineCount} onShowAll={showAllLines} />
        </div>
      )}
    </div>
  )
})

// Search result renderer
const SearchResult = memo(function SearchResult({ result, input, expanded, onToggle }: { result: string; input?: Record<string, unknown>; expanded: boolean; onToggle: () => void }) {
  const [showAll, setShowAll] = useState(false)
  const showAllLines = useCallback(() => setShowAll(true), [])
  const pattern = (input?.pattern || '') as string
  const { lines, lineCount } = useMemo(() => {
    const lines = result.split('\n')
    return { lines, lineCount: lines.filter(l => l.trim()).length }
  }, [result])
  const visibleText = useMemo(() => getVisibleLines(lines, showAll).join('\n'), [lines, showAll])
  const hiddenLineCount = showAll ? 0 : Math.max(0, lines.length - MAX_RENDERED_TOOL_LINES)

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        type="button"
        aria-expanded={expanded}
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs hover:opacity-80 transition-opacity"
        style={{ background: 'var(--bg3)' }}
      >
        <Search size={12} style={{ color: 'var(--orange)' }} />
        <span className="font-medium" style={{ color: 'var(--text)' }}>
          Search: {pattern}
        </span>
        <span className="ml-auto" style={{ color: 'var(--text2)' }}>
          {lineCount} matches
        </span>
        {expanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
      </button>
      {expanded && (
        <div className="px-3 pb-2 overflow-x-auto max-h-64">
          <pre className="text-xs font-mono whitespace-pre-wrap" style={{ color: 'var(--text)', lineHeight: 1.5 }}>
            {visibleText}
          </pre>
          <HiddenLinesToggle hiddenLineCount={hiddenLineCount} onShowAll={showAllLines} />
        </div>
      )}
    </div>
  )
})

// Diff result renderer
const DiffResult = memo(function DiffResult({ result, expanded, onToggle }: { result: string; expanded: boolean; onToggle: () => void }) {
  const [showAll, setShowAll] = useState(false)
  const showAllLines = useCallback(() => setShowAll(true), [])
  const { lines, added, removed } = useMemo(() => {
    const nextLines = result.split('\n')
    return {
      lines: nextLines,
      added: nextLines.filter(l => l.startsWith('+')).length,
      removed: nextLines.filter(l => l.startsWith('-')).length,
    }
  }, [result])
  const visibleLines = useMemo(() => getVisibleLines(lines, showAll), [lines, showAll])
  const hiddenLineCount = showAll ? 0 : Math.max(0, lines.length - MAX_RENDERED_TOOL_LINES)

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        type="button"
        aria-expanded={expanded}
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
            {visibleLines.map((line, i) => {
              let color = 'var(--text)'
              if (line.startsWith('+')) color = 'var(--green)'
              else if (line.startsWith('-')) color = 'var(--red)'
              else if (line.startsWith('@@')) color = 'var(--accent)'
              return <div key={i} style={{ color }}>{line}</div>
            })}
          </pre>
          <HiddenLinesToggle hiddenLineCount={hiddenLineCount} onShowAll={showAllLines} />
        </div>
      )}
    </div>
  )
})

// Git status renderer
const GitStatusResult = memo(function GitStatusResult({ result, expanded, onToggle }: { result: string; expanded: boolean; onToggle: () => void }) {
  const [showAll, setShowAll] = useState(false)
  const showAllLines = useCallback(() => setShowAll(true), [])
  const { lines, lineCount } = useMemo(() => {
    const lines = result.split('\n')
    return { lines, lineCount: lines.filter(l => l.trim()).length }
  }, [result])
  const visibleText = useMemo(() => getVisibleLines(lines, showAll).join('\n'), [lines, showAll])
  const hiddenLineCount = showAll ? 0 : Math.max(0, lines.length - MAX_RENDERED_TOOL_LINES)

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        type="button"
        aria-expanded={expanded}
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-xs hover:opacity-80 transition-opacity"
        style={{ background: 'var(--bg3)' }}
      >
        <GitBranch size={12} style={{ color: 'var(--green)' }} />
        <span className="font-medium" style={{ color: 'var(--text)' }}>
          Git Status
        </span>
        <span className="ml-auto" style={{ color: 'var(--text2)' }}>
          {lineCount} changes
        </span>
        {expanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
      </button>
      {expanded && (
        <div className="px-3 pb-2 overflow-x-auto">
          <pre className="text-xs font-mono whitespace-pre-wrap" style={{ color: 'var(--text)', lineHeight: 1.5 }}>
            {visibleText}
          </pre>
          <HiddenLinesToggle hiddenLineCount={hiddenLineCount} onShowAll={showAllLines} />
        </div>
      )}
    </div>
  )
})

// Default result renderer
const DefaultResult = memo(function DefaultResult({ result, expanded, onToggle }: { result: string; expanded: boolean; onToggle: () => void }) {
  const truncated = useMemo(() => result.length > 3000 ? result.slice(0, 3000) + '\n...(truncated)' : result, [result])

  return (
    <div className="mt-2 rounded-lg overflow-hidden" style={{ background: 'var(--code-bg)', border: '1px solid var(--border)' }}>
      <button
        type="button"
        aria-expanded={expanded}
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
})

export default memo(ToolResultRenderer)
