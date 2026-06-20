import { useState } from 'react'
import { useChatStore } from '../../store/chatStore'
import type { ChatMessage } from '../../store/chatStore'
import { useTranslation, type TranslationKey } from '../../i18n'
import { ChevronDown, ChevronRight, Copy, FileText, User, Bot, Wrench, AlertCircle } from 'lucide-react'
import { template } from '../../utils/template'

export default function TranscriptTab() {
  const { t } = useTranslation()
  const messages = useChatStore((s) => s.messages)
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [showAll, setShowAll] = useState(false)

  const toggle = (id: string) => {
    setExpanded((prev) => { const next = new Set(prev); if (next.has(id)) next.delete(id); else next.add(id); return next })
  }

  const copyTranscript = () => {
    const text = messages.map((m) => {
      const role = m.role === 'user' ? '👤 User' : m.role === 'assistant' ? '🤖 Alaric' : m.role === 'tool' ? `🔧 ${m.toolName}` : m.role === 'tool_result' ? `📋 ${m.toolName} result` : `⚠️ ${m.role}`
      const content = m.content || (m.toolInput ? JSON.stringify(m.toolInput, null, 2) : '')
      return `[${role}]\n${content}\n`
    }).join('\n---\n')
    navigator.clipboard.writeText(text).then(() => {
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('transcript.copied') }))
    }).catch(() => {})
  }

  const visible = showAll ? messages : messages.slice(-50)

  return (
    <div className="flex flex-col h-full">
      <div className="flex items-center justify-between px-2 pt-2 pb-1">
        <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
          <FileText size={13} style={{ color: 'var(--accent)' }} />
          {t('transcript.title')}
          <span className="opacity-50">{template(t('transcript.count'), { count: String(messages.length) })}</span>
        </div>
        <div className="flex items-center gap-1">
          {messages.length > 50 && (
            <button type="button" onClick={() => setShowAll(!showAll)} className="text-xs px-1.5 py-0.5 rounded" style={{ color: 'var(--accent)', fontSize: '10px' }}>
              {showAll ? t('transcript.recent') : template(t('transcript.all'), { count: String(messages.length) })}
            </button>
          )}
          <button
            type="button"
            aria-label={t('transcript.copyAll')}
            onClick={copyTranscript}
            className="p-0.5 rounded"
            style={{ color: 'var(--text2)' }}
            title={t('transcript.copyAll')}>
            <Copy size={12} />
          </button>
        </div>
      </div>

      <div className="flex-1 overflow-y-auto px-2 pb-2">
        {messages.length === 0 && (
          <div className="text-xs text-center py-8" style={{ color: 'var(--text2)' }}>
            <FileText size={28} className="mx-auto mb-2 opacity-25" />
            <p>{t('transcript.empty')}</p>
          </div>
        )}

        {visible.map((m, idx) => {
          const isExpanded = expanded.has(m.id)
          return (
            <TranscriptItem key={m.id} msg={m} idx={idx + 1}
              isExpanded={isExpanded} onToggle={() => toggle(m.id)} t={t} />
          )
        })}
      </div>
    </div>
  )
}

function TranscriptItem({ msg, idx, isExpanded, onToggle, t }: { msg: ChatMessage; idx: number; isExpanded: boolean; onToggle: () => void; t: (key: TranslationKey, fallback?: string) => string }) {
  const roleIcon = msg.role === 'user' ? <User size={10} /> : msg.role === 'assistant' ? <Bot size={10} /> : msg.role === 'tool' ? <Wrench size={10} /> : msg.role === 'tool_result' ? <FileText size={10} /> : <AlertCircle size={10} />
  const roleColor = msg.role === 'user' ? 'var(--accent)' : msg.role === 'assistant' ? 'var(--green)' : msg.role === 'tool' ? 'var(--orange)' : msg.role === 'tool_result' ? 'var(--accent)' : 'var(--red)'
  const roleLabel = msg.role === 'user' ? t('transcript.user') : msg.role === 'assistant' ? t('transcript.assistant') : msg.role === 'tool' ? msg.toolName || t('transcript.tool') : msg.role === 'tool_result' ? template(t('transcript.toolResult'), { tool: msg.toolName || t('transcript.tool') }) : msg.role

  return (
    <div className="rounded-lg mb-1 overflow-hidden text-xs" style={{ background: 'var(--bg3)' }}>
      <button type="button" aria-expanded={isExpanded} onClick={onToggle} className="w-full flex items-center gap-1.5 px-2 py-1.5 text-left hover:opacity-80">
        <span className="font-mono shrink-0" style={{ color: 'var(--text2)', fontSize: '9px', width: 24 }}>#{idx}</span>
        <span style={{ color: roleColor }}>{roleIcon}</span>
        <span className="font-medium truncate" style={{ color: 'var(--text)' }}>{roleLabel}</span>
        <span className="ml-auto shrink-0" style={{ color: 'var(--text2)' }}>
          {isExpanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
        </span>
      </button>

      {isExpanded && (
        <div className="px-2 pb-2" style={{ borderTop: '1px solid var(--border)' }}>
          {/* Content */}
          {msg.content && (
            <pre className="whitespace-pre-wrap text-xs mt-1.5 p-2 rounded font-mono max-h-60 overflow-y-auto"
              style={{ background: 'var(--code-bg)', color: 'var(--text)', lineHeight: 1.5, fontSize: '10px' }}>
              {msg.content.length > 2000 ? msg.content.slice(0, 2000) + '\n…' : msg.content}
            </pre>
          )}
          {/* Tool input */}
          {msg.toolInput && Object.keys(msg.toolInput).length > 0 && (
            <div className="mt-1.5">
              <div className="text-xs font-medium mb-0.5" style={{ color: 'var(--text2)', fontSize: '9px' }}>{t('transcript.input')}</div>
              <pre className="p-2 rounded font-mono max-h-40 overflow-y-auto"
                style={{ background: 'var(--code-bg)', color: 'var(--text)', fontSize: '10px', lineHeight: 1.4 }}>
                {JSON.stringify(msg.toolInput, null, 2)}
              </pre>
            </div>
          )}
          {/* Tool result */}
          {msg.toolResult && (
            <div className="mt-1.5">
              <div className="text-xs font-medium mb-0.5" style={{ color: 'var(--text2)', fontSize: '9px' }}>{t('transcript.result')}</div>
              <pre className="p-2 rounded font-mono max-h-40 overflow-y-auto"
                style={{ background: 'var(--code-bg)', color: 'var(--text)', fontSize: '10px', lineHeight: 1.4 }}>
                {msg.toolResult.length > 1500 ? msg.toolResult.slice(0, 1500) + '\n…' : msg.toolResult}
              </pre>
            </div>
          )}
          {/* Error */}
          {msg.isError && (
            <div className="mt-1.5 px-2 py-1 rounded text-xs" style={{ background: 'rgba(248,81,73,0.08)', color: 'var(--red)' }}>
              {msg.content}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

