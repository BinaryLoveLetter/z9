import { ChevronDown, ChevronRight, Wrench, CheckCircle, XCircle } from 'lucide-react'

interface ToolCardProps {
  name: string
  input?: Record<string, unknown>
  result?: string
  isError?: boolean
  isResult?: boolean
  collapsed: boolean
  onToggle: () => void
}

export default function ToolCard({ name, input, result, isError, isResult, collapsed, onToggle }: ToolCardProps) {
  const bgColor = isError ? 'rgba(248,81,73,0.06)' : 'var(--bg2)'
  const borderColor = isError ? 'var(--red)' : isResult ? 'var(--green)' : 'var(--accent)'
  const Icon = isResult ? (isError ? XCircle : CheckCircle) : Wrench
  const iconColor = isResult ? (isError ? 'var(--red)' : 'var(--green)') : 'var(--accent)'

  return (
    <div className="rounded-lg my-1.5 overflow-hidden animate-fade-in text-xs"
      style={{ background: bgColor, border: `1px solid ${borderColor}`, borderLeft: `3px solid ${borderColor}` }}>
      <button
        onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-left transition-colors hover:opacity-90"
      >
        {collapsed ? <ChevronRight size={12} /> : <ChevronDown size={12} />}
        <Icon size={13} style={{ color: iconColor }} />
        <span style={{ color: 'var(--text)', fontFamily: 'var(--font-mono)' }}>{name}</span>
        {input && !isResult && (
          <span className="truncate ml-2" style={{ color: 'var(--text2)', fontSize: '11px' }}>
            {Object.entries(input).slice(0, 2).map(([k, v]) => {
              const s = typeof v === 'string' ? v : JSON.stringify(v)
              return `${k}=${s.length > 30 ? s.slice(0, 30) + '…' : s}`
            }).join(', ')}
            {Object.keys(input).length > 2 && ` +${Object.keys(input).length - 2}`}
          </span>
        )}
        {isResult && (
          <span className="ml-auto" style={{ color: isError ? 'var(--red)' : 'var(--green)' }}>
            {isError ? 'Failed' : 'Done'}
          </span>
        )}
      </button>
      {!collapsed && result && (
        <div className="px-3 py-2 border-t overflow-x-auto max-h-48" style={{ borderColor: 'var(--border)', fontFamily: 'var(--font-mono)' }}>
          <pre className="whitespace-pre-wrap">{result.substring(0, 2000)}</pre>
        </div>
      )}
    </div>
  )
}
