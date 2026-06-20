import { memo, useState, useEffect, useCallback, useMemo } from 'react'
import { BookOpen, Star, Bug, Sparkles, Wrench, FileText, FlaskConical, Lightbulb, ChevronDown, ChevronRight, RefreshCw, Wand2 } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation, type TranslationKey } from '../../i18n'
import Skeleton from '../common/Skeleton'

interface ChronicleEntry {
  id: number
  content: string
  category: string
  source_session: string
  importance: number
  verified: boolean
  created_at?: number // Unix timestamp in seconds
}

type CategoryMeta = Record<string, { icon: typeof Bug; labelKey: TranslationKey; color: string }>

const categoryMetaDef: CategoryMeta = {
  bug_fix:   { icon: Bug,        labelKey: 'chronicle.bugFix',    color: 'var(--red)' },
  feature:   { icon: Sparkles,   labelKey: 'chronicle.feature',   color: 'var(--green)' },
  refactor:  { icon: Wrench,     labelKey: 'chronicle.refactor',  color: 'var(--orange)' },
  docs:      { icon: FileText,   labelKey: 'chronicle.docs',      color: 'var(--accent)' },
  test:      { icon: FlaskConical, labelKey: 'chronicle.test',    color: 'var(--purple)' },
  insight:   { icon: Lightbulb,  labelKey: 'chronicle.insight',   color: 'var(--orange)' },
  pattern:   { icon: Lightbulb,  labelKey: 'chronicle.pattern',   color: 'var(--orange)' },
  preference:{ icon: Star,       labelKey: 'chronicle.preference', color: 'var(--accent)' },
  general:   { icon: BookOpen,   labelKey: 'chronicle.general',   color: 'var(--text2)' },
}
const CHRONICLE_CATEGORIES = ['', 'bug_fix', 'feature', 'refactor', 'docs', 'test', 'insight', 'preference', 'general']

function formatDate(ts: number | string | undefined, t: (key: TranslationKey, fallback?: string) => string): string {
  if (!ts) return ''
  const ms = typeof ts === 'string' ? Date.parse(ts) : Number(ts) * 1000
  if (isNaN(ms)) return ''
  const d = new Date(ms)
  const now = new Date()
  const diff = now.getTime() - d.getTime()
  if (diff < 86400000) return t('chronicle.today')
  if (diff < 172800000) return t('chronicle.yesterday')
  return d.toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' })
}

function groupByDate(entries: ChronicleEntry[], t: (key: TranslationKey, fallback?: string) => string): Map<string, ChronicleEntry[]> {
  const groups = new Map<string, ChronicleEntry[]>()
  for (const e of entries) {
    const key = formatDate(e.created_at, t)
    const arr = groups.get(key) || []
    arr.push(e)
    groups.set(key, arr)
  }
  return groups
}

function ChronicleTab() {
  const { t } = useTranslation()
  const [entries, setEntries] = useState<ChronicleEntry[]>([])
  const [loading, setLoading] = useState(false)
  const [generating, setGenerating] = useState(false)
  const [filter, setFilter] = useState('')
  const [expanded, setExpanded] = useState<Set<number>>(new Set())

  const categoryMeta = useMemo(() => Object.fromEntries(
    Object.entries(categoryMetaDef).map(([k, v]) => [k, { ...v, label: t(v.labelKey) }])
  ), [t])

  const loadEntries = useCallback((cat: string) => {
    setLoading(true)
    api.get<{ entries?: ChronicleEntry[] }>(`/chronicle?category=${cat}`).then((data) => {
      if (data.entries) setEntries(data.entries)
    }).catch(() => {}).finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    const timer = setTimeout(() => loadEntries(filter), 0)
    return () => clearTimeout(timer)
  }, [filter, loadEntries])

  const toggle = useCallback((id: number) => {
    setExpanded((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id); else next.add(id)
      return next
    })
  }, [])

  const generateSummary = useCallback(async () => {
    setGenerating(true)
    try {
      await api.post('/chronicle/generate', {})
      loadEntries(filter)
    } catch (err) { console.warn('[ChronicleTab] 编年史生成失败', err) }
    setGenerating(false)
  }, [filter, loadEntries])

  const refreshEntries = useCallback(() => { loadEntries(filter) }, [filter, loadEntries])
  const groupedEntries = useMemo(() => Array.from(groupByDate(entries, t).entries()), [entries, t])

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="flex items-center justify-between px-2 pt-2 pb-1">
        <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
          <BookOpen size={13} style={{ color: 'var(--accent)' }} />
          {t('chronicle.title')}
        </div>
        <div className="flex items-center gap-1">
          <button
            type="button"
            onClick={generateSummary}
            disabled={generating}
            className="flex items-center gap-1 text-xs px-2 py-0.5 rounded transition-colors"
            style={{ background: 'var(--accent)', color: '#fff', opacity: generating ? 0.6 : 1 }}
            title={t('chronicle.aiHint')}
          >
            <Wand2 size={10} />
            {generating ? t('chronicle.generating') : t('chronicle.generate')}
          </button>
          <button
            type="button"
            aria-label={t('chronicle.refresh')}
            onClick={refreshEntries}
            className="p-0.5 rounded transition-colors"
            style={{ color: 'var(--text2)' }}
            title={t('chronicle.refresh')}
          >
            <RefreshCw size={12} />
          </button>
        </div>
      </div>

      {/* Category filter chips */}
      <div className="flex gap-1 px-2 pb-2 flex-wrap">
        {CHRONICLE_CATEGORIES.map((c) => {
          const meta = categoryMeta[c]
          return (
            <button
              key={c}
              type="button"
              aria-pressed={filter === c}
              onClick={() => setFilter(c)}
              className="text-xs px-1.5 py-0.5 rounded-full transition-colors"
              style={{
                background: filter === c ? 'var(--accent)' : 'var(--bg3)',
                color: filter === c ? '#fff' : 'var(--text2)',
              }}>
              {c ? (meta?.label || c) : t('chronicle.all')}
            </button>
          )
        })}
      </div>

      {/* Timeline entries */}
      <div className="flex-1 overflow-y-auto px-2 pb-2">
        {loading && <Skeleton lines={3} />}
        {!loading && entries.length === 0 && (
          <div className="text-xs text-center py-6" style={{ color: 'var(--text2)' }}>
            <BookOpen size={24} className="mx-auto mb-2 opacity-30" />
            <p>{t('chronicle.empty')}</p>
            <p className="opacity-50 mt-1">{t('chronicle.emptyHint')}</p>
          </div>
        )}

        {groupedEntries.map(([dateLabel, dayEntries]) => (
          <div key={dateLabel} className="mb-3">
            {/* Date divider */}
            <div className="flex items-center gap-2 mb-2">
              <div className="flex-1" style={{ height: 1, background: 'var(--border)' }} />
              <span className="text-xs shrink-0" style={{ color: 'var(--text2)', fontSize: '10px' }}>
                {dateLabel}
              </span>
              <div className="w-8" style={{ height: 1, background: 'var(--border)' }} />
            </div>

            {/* Day entries */}
            <div className="relative pl-4" style={{ borderLeft: '2px solid var(--border)' }}>
              {dayEntries.map((e) => {
                const meta = categoryMeta[e.category] || categoryMeta.general
                const CatIcon = meta.icon
                const isExpanded = expanded.has(e.id)
                return (
                  <div key={e.id} className="relative pb-3 last:pb-0">
                    {/* Timeline dot */}
                    <div className="absolute -left-[9px] top-1 w-4 h-4 rounded-full flex items-center justify-center"
                      style={{ background: 'var(--bg2)', border: `2px solid ${meta.color}` }}>
                      <CatIcon size={8} style={{ color: meta.color }} />
                    </div>

                    {/* Story card */}
                    <div className="ml-3 rounded-lg p-2 transition-colors"
                      style={{ background: 'var(--bg3)' }}>
                      <button type="button" aria-expanded={isExpanded} onClick={() => toggle(e.id)} className="w-full text-left">
                        <div className="flex items-center gap-1.5">
                          <span className="text-xs font-medium truncate" style={{ color: 'var(--text)' }}>
                            {meta.label}
                          </span>
                          {/* Importance stars */}
                          <div className="flex gap-0.5 ml-auto shrink-0">
                            {Array.from({ length: Math.min(e.importance, 5) }).map((_, i) => (
                              <Star key={i} size={7} fill="var(--orange)" color="var(--orange)" />
                            ))}
                          </div>
                          {e.verified && (
                            <span className="text-xs shrink-0" style={{ color: 'var(--green)' }}>✓</span>
                          )}
                          {isExpanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
                        </div>
                      </button>

                      {/* Expandable content */}
                      {isExpanded && (
                        <div className="mt-1.5 pt-1.5 text-xs leading-relaxed"
                          style={{ borderTop: '1px solid var(--border)', color: 'var(--text2)' }}>
                          {e.content}
                          {e.source_session && typeof e.source_session === 'string' && (
                            <div className="mt-1 opacity-50" style={{ fontSize: '10px' }}>
                              Session: {e.source_session.slice(0, 8)}…
                            </div>
                          )}
                        </div>
                      )}
                    </div>
                  </div>
                )
              })}
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

export default memo(ChronicleTab)
