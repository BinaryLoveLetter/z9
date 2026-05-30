import { ChevronDown, ChevronRight, Wrench, CheckCircle, XCircle } from 'lucide-react'
import { useTranslation } from '../../i18n'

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
  const { t } = useTranslation()
  const iconColor = isResult ? (isError ? 'var(--red)' : 'var(--green)') : 'var(--accent)'
  const StatusIcon = isResult ? (isError ? XCircle : CheckCircle) : Wrench

  return (
    <div className="rounded-lg my-2 overflow-hidden animate-fade-in text-xs"
      style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }}>
      <button onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-left hover:opacity-80 transition-opacity">
        <StatusIcon size={13} style={{ color: iconColor }} />
        <span className="font-mono font-medium" style={{ color: 'var(--text)' }}>{name}</span>
        {input && !isResult && (
          <span className="truncate" style={{ color: 'var(--text2)', fontSize: '11px' }}>
            {Object.entries(input).slice(0, 2).map(([k, v]) => {
              const s = typeof v === 'string' ? v : JSON.stringify(v)
              return `${k}=${s.length > 25 ? s.slice(0, 25) + '…' : s}`
            }).join(', ')}
            {Object.keys(input).length > 2 && ` +${Object.keys(input).length - 2}`}
          </span>
        )}
        <span className="ml-auto shrink-0" style={{ color: isResult ? (isError ? 'var(--red)' : 'var(--green)') : 'var(--text2)', fontSize: '10px' }}>
          {isResult ? (isError ? t('tool.failed') : t('tool.done')) : t('tool.running')}
        </span>
        <span style={{ color: 'var(--text2)', opacity: 0.5 }}>{collapsed ? <ChevronRight size={10} /> : <ChevronDown size={10} />}</span>
      </button>
      {!collapsed && result && (
        <div className="px-3 pb-2 overflow-x-auto max-h-48" style={{ borderTop: '1px solid var(--border)' }}>
          <pre className="whitespace-pre-wrap text-xs font-mono mt-1.5 p-2 rounded"
            style={{ background: 'var(--code-bg)', color: 'var(--text)', lineHeight: 1.5 }}>
            {result.length > 3000 ? result.slice(0, 3000) + '\n…(truncated)' : result}
          </pre>
        </div>
      )}
    </div>
  )
}
