import { memo, useMemo } from 'react'
import { ChevronDown, ChevronRight, Wrench, CheckCircle, XCircle } from 'lucide-react'
import { useTranslation } from '../../i18n'
import ToolResultRenderer from './ToolResultRenderer'

interface ToolCardProps {
  name: string
  input?: Record<string, unknown>
  result?: string
  isError?: boolean
  isResult?: boolean
  collapsed: boolean
  onToggle: () => void
}

function ToolCard({ name, input, result, isError, isResult, collapsed, onToggle }: ToolCardProps) {
  const { t } = useTranslation()
  const iconColor = isResult ? (isError ? 'var(--red)' : 'var(--green)') : 'var(--accent)'
  const StatusIcon = isResult ? (isError ? XCircle : CheckCircle) : Wrench
  const inputSummary = useMemo(() => {
    if (!input || isResult) return null
    const entries = Object.entries(input)
    const preview = entries.slice(0, 2).map(([key, value]) => {
      const text = typeof value === 'string' ? value : JSON.stringify(value)
      return `${key}=${text.length > 25 ? text.slice(0, 25) + '...' : text}`
    }).join(', ')
    const extra = entries.length > 2 ? ` +${entries.length - 2}` : ''
    return `${preview}${extra}`
  }, [input, isResult])

  return (
    <div className="rounded-lg my-2 overflow-hidden animate-fade-in text-xs"
      style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }}>
      <button type="button" aria-expanded={!collapsed} onClick={onToggle}
        className="w-full flex items-center gap-2 px-3 py-2 text-left hover:opacity-80 transition-opacity">
        <StatusIcon size={13} style={{ color: iconColor }} />
        <span className="font-mono font-medium" style={{ color: 'var(--text)' }}>{name}</span>
        {inputSummary && (
          <span className="truncate" style={{ color: 'var(--text2)', fontSize: '11px' }}>
            {inputSummary}
          </span>
        )}
        <span className="ml-auto shrink-0" style={{ color: isResult ? (isError ? 'var(--red)' : 'var(--green)') : 'var(--text2)', fontSize: '10px' }}>
          {isResult ? (isError ? t('tool.failed') : t('tool.done')) : t('tool.running')}
        </span>
        <span style={{ color: 'var(--text2)', opacity: 0.5 }}>{collapsed ? <ChevronRight size={10} /> : <ChevronDown size={10} />}</span>
      </button>
      {!collapsed && isResult && result && (
        <ToolResultRenderer toolName={name} input={input} result={result} isError={isError} />
      )}
    </div>
  )
}

export default memo(ToolCard)
