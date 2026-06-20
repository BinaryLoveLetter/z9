import { memo, useState, useEffect, useCallback, useMemo } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { api } from '../../services/api'
import { ClipboardCheck, FileText, GitPullRequest, Wand2 } from 'lucide-react'
import { readJSONArray, writeJSON } from '../../utils/storage'
import { useTranslation, type TranslationKey } from '../../i18n'
import { template } from '../../utils/template'

interface Digest {
  id: string
  createdAt: number
  title: string
  summary: string
  whatWasDone: string[]
  filesChanged: string[]
  suggestions: string[]
  stats: {
    messages: number
    turns: number
    tools: number
    errors: number
  }
}

function loadDigests(): Digest[] {
  return readJSONArray<Digest>('alaric-digests')
}

function saveDigests(digests: Digest[]) {
  writeJSON('alaric-digests', digests.slice(0, 50))
}

function DigestTab() {
  const { t, locale } = useTranslation()
  const messages = useChatStore((s) => s.messages)
  const openTabs = useWorkspaceStore((s) => s.openTabs)
  const tabNames = useMemo(() => Object.keys(openTabs), [openTabs])
  const [digests, setDigests] = useState<Digest[]>(loadDigests)
  const [generating, setGenerating] = useState(false)
  const [selected, setSelected] = useState<Digest | null>(null)
  const [copied, setCopied] = useState('')

  // Generate new digest from current session
  const generateDigest = useCallback(async () => {
    if (messages.length === 0) return
    setGenerating(true)

    try {
      // Let backend enrich with git diff if available
      let gitInfo = ''
      try {
        const gitData = await api.get<{ files?: Array<{ file: string; kind: string; additions: number; deletions: number }> }>('/git/diff?source=worktree')
        if (gitData.files?.length) {
          gitInfo = `\n## ${t('digest.gitChangesHeading')}\n` + gitData.files.map((f: { file: string; kind: string; additions: number; deletions: number }) =>
            `- ${f.file} (${gitKindLabel(f.kind, t)}, +${f.additions}/-${f.deletions})`
          ).join('\n')
        }
      } catch (err) { console.warn('[DigestTab] git diff 摘要获取失败', err) }

      const userMessages = messages.filter((m) => m.role === 'user')
      const toolCalls = messages.filter((m) => m.role === 'tool')
      const errors = messages.filter((m) => m.role === 'error')
      // Build the digest
      const digest: Digest = {
        id: `digest-${Date.now()}`,
        createdAt: Date.now(),
        title: userMessages[0]?.content?.slice(0, 60) || t('digest.untitled'),
        summary: [
          template(t('digest.summaryStats'), { messages: String(messages.length), tools: String(toolCalls.length) }),
          errors.length > 0 ? template(t('digest.errors'), { count: String(errors.length) }) : t('digest.noErrors'),
          tabNames.length > 0 ? template(t('digest.filesInvolved'), { count: String(tabNames.length) }) : '',
          gitInfo ? gitInfo : '',
        ].filter(Boolean).join('\n'),
        whatWasDone: extractActions(messages, t),
        filesChanged: tabNames,
        suggestions: generateSuggestions(messages, toolCalls, t),
        stats: {
          messages: messages.length,
          turns: messages.filter((m) => m.role === 'user').length,
          tools: toolCalls.length,
          errors: errors.length,
        },
      }

      const updated = [digest, ...digests]
      setDigests(updated)
      saveDigests(updated)
      setSelected(digest)
    } catch (err) { console.warn('[DigestTab] 摘要生成失败', err) }
    setGenerating(false)
  }, [digests, messages, tabNames, t])

  // Auto-generate digest when conversation completes
  useEffect(() => {
    const handler = () => {
      // Use setTimeout to let the messages settle (streaming cleanup)
      setTimeout(() => generateDigest(), 500)
    }
    document.addEventListener('alaric-digest-auto', handler)
    return () => document.removeEventListener('alaric-digest-auto', handler)
  }, [messages.length, generateDigest])

  const copyDigest = (d: Digest, format: 'plain' | 'issue' | 'pr') => {
    let text = ''
    switch (format) {
      case 'plain':
        text = `## 📋 ${t('digest.reportTitle')}
**${d.title}**
${formatDateTime(d.createdAt, locale)}

### ${t('digest.whatDone')}
${d.whatWasDone.map((a) => `- ${a}`).join('\n')}

### ${t('digest.filesChanged')}
${d.filesChanged.length > 0 ? d.filesChanged.map((f) => `- 📝 ${f}`).join('\n') : '—'}

### ${t('digest.stats')}
${template(t('digest.exportStats'), { messages: String(d.stats.messages), turns: String(d.stats.turns), tools: String(d.stats.tools), errors: String(d.stats.errors) })}

### ${t('digest.suggestions')}
${d.suggestions.map((s) => `- ${s}`).join('\n')}
`
        break
      case 'issue':
        text = `## ${d.title}
${d.summary}

### ${t('digest.completedContent')}
${d.whatWasDone.map((a) => `- [x] ${a}`).join('\n')}

### ${t('digest.filesChanged')}
${d.filesChanged.map((f) => `- ${f}`).join('\n') || '—'}

> 🤖 ${t('digest.generatedBy')}
`
        break
      case 'pr':
        text = `## Summary
${d.summary}

## What Changed
${d.whatWasDone.map((a) => `- ${a}`).join('\n')}

## Files
${d.filesChanged.map((f) => `- ${f}`).join('\n') || 'N/A'}

## ${t('digest.testPlan')}
- [ ] ${t('digest.verifyPassed')}
- [ ] ${t('digest.noRegression')}

> 🤖 Generated by Alaric
`
        break
    }

    navigator.clipboard.writeText(text).then(() => {
      setCopied(format)
      setTimeout(() => setCopied(''), 2000)
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('common.copiedToClipboard') }))
    }).catch(() => {})
  }

  // If viewing a specific digest
  if (selected) {
    return (
      <div className="p-2 space-y-3 text-xs h-full flex flex-col">
        <div className="flex items-center justify-between">
          <button type="button" onClick={() => setSelected(null)} className="text-xs" style={{ color: 'var(--accent)' }}>
            {t('digest.back')}
          </button>
          <span className="text-xs" style={{ color: 'var(--text2)' }}>
            {formatDateTime(selected.createdAt, locale)}
          </span>
        </div>

        <div className="text-sm font-bold" style={{ color: 'var(--text)' }}>{selected.title}</div>
        <div style={{ color: 'var(--text2)' }}>{selected.summary}</div>

        {/* What was done */}
        <div>
          <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>{t('digest.whatDone')}</div>
          {selected.whatWasDone.map((a, i) => (
            <div key={i} className="flex items-start gap-1.5 py-0.5">
              <span style={{ color: 'var(--green)' }}>✓</span>
              <span style={{ color: 'var(--text2)' }}>{a}</span>
            </div>
          ))}
        </div>

        {/* Files */}
        {selected.filesChanged.length > 0 && (
          <div>
            <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>{t('digest.filesChanged')}</div>
            {selected.filesChanged.map((f) => (
              <div key={f} className="text-xs py-0.5" style={{ color: 'var(--accent)', fontFamily: 'var(--font-mono)' }}>
                📝 {f}
              </div>
            ))}
          </div>
        )}

        {/* Stats */}
        <div className="flex gap-3 text-xs" style={{ color: 'var(--text2)' }}>
          <span>💬 {selected.stats.messages}</span>
          <span>🔄 {selected.stats.turns}</span>
          <span>🔧 {selected.stats.tools}</span>
          {selected.stats.errors > 0 && <span style={{ color: 'var(--red)' }}>⚠️ {selected.stats.errors}</span>}
        </div>

        {/* Suggestions */}
        <div>
          <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>{t('digest.suggestions')}</div>
          {selected.suggestions.map((s, i) => (
            <div key={i} className="text-xs py-0.5 flex items-start gap-1" style={{ color: 'var(--text2)' }}>
              <span style={{ color: 'var(--accent)' }}>💡</span>
              {s}
            </div>
          ))}
        </div>

        {/* Export */}
        <div className="mt-auto pt-2 space-y-1" style={{ borderTop: '1px solid var(--border)' }}>
          <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>{t('digest.export')}</div>
          <div className="flex gap-1">
            {([
              ['plain', t('digest.plainText'), FileText],
              ['issue', 'Issue', ClipboardCheck],
              ['pr', t('digest.prDescription'), GitPullRequest],
            ] as [string, string, React.ComponentType<{size?: number}>][]).map(([fmt, label, Icon]) => (
              <button
                key={fmt as string}
                type="button"
                aria-pressed={copied === fmt}
                onClick={() => copyDigest(selected, fmt as 'plain' | 'issue' | 'pr')}
                className="flex-1 flex items-center justify-center gap-1 py-1.5 rounded text-xs transition-colors hover:opacity-80"
                style={{ background: copied === fmt ? 'var(--green)' : 'var(--bg3)', color: copied === fmt ? '#fff' : 'var(--text2)' }}>
                <Icon size={10} />
                {copied === fmt ? t('digest.copied') : label}
              </button>
            ))}
          </div>
        </div>
      </div>
    )
  }

  // Digest list view
  return (
    <div className="flex flex-col h-full">
      <div className="flex items-center justify-between px-2 pt-2 pb-1">
        <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
          <ClipboardCheck size={13} style={{ color: 'var(--accent)' }} />
          {t('digest.title')}
        </div>
        <button
          type="button"
          aria-busy={generating}
          onClick={generateDigest}
          disabled={generating || messages.length === 0}
          className="flex items-center gap-1 text-xs px-2 py-0.5 rounded transition-colors"
          style={{ background: messages.length > 0 ? 'var(--accent)' : 'var(--bg3)', color: messages.length > 0 ? '#fff' : 'var(--text2)', opacity: generating ? 0.6 : 1 }}>
          <Wand2 size={10} />
          {generating ? t('digest.generating') : t('digest.generate')}
        </button>
      </div>

      <div className="flex-1 overflow-y-auto px-2 pb-2">
        {messages.length === 0 && digests.length === 0 && (
          <div className="text-xs text-center py-8" style={{ color: 'var(--text2)' }}>
            <ClipboardCheck size={28} className="mx-auto mb-2 opacity-25" />
            <p>{t('digest.empty')}</p>
            <p className="opacity-50 mt-1">{t('digest.emptyHintAction')}</p>
            <p className="opacity-50">{t('digest.emptyHintAuto')}</p>
          </div>
        )}

        {digests.map((d) => (
          <button
            key={d.id}
            type="button"
            onClick={() => setSelected(d)}
            className="w-full text-left rounded-lg p-2.5 mb-1.5 transition-colors hover:opacity-90"
            style={{ background: 'var(--bg3)' }}>
            <div className="flex items-center gap-2">
              <span className="text-xs font-medium flex-1 truncate" style={{ color: 'var(--text)' }}>
                {d.title}
              </span>
              <span className="text-xs shrink-0" style={{ color: 'var(--text2)', fontSize: '10px' }}>
                {formatDate(d.createdAt, locale)}
              </span>
            </div>
            <div className="text-xs mt-1 line-clamp-2" style={{ color: 'var(--text2)' }}>
              {d.summary}
            </div>
            <div className="flex items-center gap-2 mt-1.5 text-xs" style={{ color: 'var(--text2)', fontSize: '10px' }}>
              <span>💬 {d.stats.messages}</span>
              <span>🔧 {d.stats.tools}</span>
              {d.stats.errors > 0 && <span style={{ color: 'var(--red)' }}>⚠️ {d.stats.errors}</span>}
            </div>
          </button>
        ))}
      </div>
    </div>
  )
}

// ----- Helpers -----

function extractActions(messages: import('../../store/chatStore').ChatMessage[], t: (key: TranslationKey, fallback?: string) => string): string[] {
  const actions: string[] = []
  const toolCalls = messages.filter((m) => m.role === 'tool')
  const toolNames = [...new Set(toolCalls.map((t) => t.toolName).filter(Boolean))] as string[]

  // Map tool usage to human-readable actions
  const toolActionMap: Record<string, string> = {
    read: t('digest.action.read'),
    write: t('digest.action.write'),
    edit: t('digest.action.edit'),
    bash: t('digest.action.bash'),
    grep: t('digest.action.grep'),
    glob: t('digest.action.glob'),
    ls: t('digest.action.ls'),
  }

  for (const name of toolNames) {
    const count = toolCalls.filter((t) => t.toolName === name).length
    const base = toolActionMap[name] || template(t('digest.action.usedTool'), { tool: name })
    actions.push(template(t('digest.action.count'), { action: base, count: String(count) }))
  }

  if (actions.length === 0 && messages.length > 0) {
    actions.push(t('digest.action.chatOnly'))
  }

  return actions
}

function generateSuggestions(
  messages: import('../../store/chatStore').ChatMessage[],
  toolCalls: import('../../store/chatStore').ChatMessage[],
  t: (key: TranslationKey, fallback?: string) => string
): string[] {
  const suggestions: string[] = []
  const toolNames = [...new Set(toolCalls.map((t) => t.toolName).filter(Boolean))] as string[]

  if (toolNames.includes('bash')) {
    suggestions.push(t('digest.suggestion.runTests'))
  }
  if (toolNames.includes('write') || toolNames.includes('edit')) {
    suggestions.push(t('digest.suggestion.reviewChanges'))
  }
  if (messages.filter((m) => m.role === 'user').length > 5) {
    suggestions.push(t('digest.suggestion.chronicle'))
  }
  suggestions.push(t('digest.suggestion.commit'))

  return suggestions.length > 0 ? suggestions : [t('digest.suggestion.fallback')]
}

function gitKindLabel(kind: string, t: (key: TranslationKey, fallback?: string) => string) {
  if (kind === 'added') return t('changes.added')
  if (kind === 'deleted') return t('changes.deleted')
  if (kind === 'modified') return t('changes.modified')
  return kind || t('file.kind.change')
}

function formatDateTime(value: number, locale: string) {
  return new Date(value).toLocaleString(locale === 'en' ? 'en-US' : 'zh-CN')
}

function formatDate(value: number, locale: string) {
  return new Date(value).toLocaleDateString(locale === 'en' ? 'en-US' : 'zh-CN')
}

export default memo(DigestTab)

