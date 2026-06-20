import { useState } from 'react'
import { Code2, Copy, Trash2, Search, Plus, Tag, CornerDownLeft } from 'lucide-react'
import { useTranslation } from '../../i18n'
import { readJSONArray, writeJSON } from '../../utils/storage'
import { insertSnippetIntoComposer } from './snippetActions'
import { template } from '../../utils/template'

interface Snippet {
  id: string
  title: string
  code: string
  language: string
  tags: string[]
  createdAt: number
}

function loadSnippets(): Snippet[] {
  return readJSONArray<Snippet>('alaric-snippets')
}
function saveSnippets(s: Snippet[]) { writeJSON('alaric-snippets', s.slice(0, 100)) }

export default function SnippetsTab() {
  const { t } = useTranslation()
  const [snippets, setSnippets] = useState<Snippet[]>(loadSnippets)
  const [search, setSearch] = useState('')
  const [adding, setAdding] = useState(false)
  const [newTitle, setNewTitle] = useState('')
  const [newCode, setNewCode] = useState('')
  const [newLang, setNewLang] = useState('')
  const [newTags, setNewTags] = useState('')
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const canSaveSnippet = newTitle.trim() && newCode.trim()

  const filtered = snippets.filter((s) =>
    !search || s.title.includes(search) || s.code.includes(search) || s.tags.some((t) => t.includes(search))
  )

  const add = () => {
    if (!canSaveSnippet) return
    const title = newTitle.trim()
    const code = newCode.trim()

    const snippet: Snippet = {
      id: `snip-${Date.now()}`,
      title,
      code,
      language: newLang.trim() || 'plaintext',
      tags: newTags.split(',').map((t) => t.trim()).filter(Boolean),
      createdAt: Date.now(),
    }
    const updated = [snippet, ...snippets]
    setSnippets(updated); saveSnippets(updated)
    setNewTitle(''); setNewCode(''); setNewLang(''); setNewTags(''); setAdding(false)
  }

  const remove = (id: string) => {
    const updated = snippets.filter((s) => s.id !== id)
    setSnippets(updated); saveSnippets(updated)
  }

  const copySnippet = (code: string) => {
    navigator.clipboard.writeText(code).then(() => {
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('snippets.copied') }))
    }).catch(() => {})
  }

  const insertSnippet = (code: string) => {
    insertSnippetIntoComposer(code)
    document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('snippets.inserted') }))
  }

  const toggle = (id: string) => {
    setExpanded((prev) => { const next = new Set(prev); if (next.has(id)) next.delete(id); else next.add(id); return next })
  }

  return (
    <div className="flex flex-col h-full">
      <div className="flex items-center justify-between px-2 pt-2 pb-1">
        <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
          <Code2 size={13} style={{ color: 'var(--accent)' }} />
          {template(t('snippets.title'), { count: String(snippets.length) })}
        </div>
        <button type="button" aria-expanded={adding} onClick={() => setAdding(!adding)}
          className="flex items-center gap-1 text-xs px-2 py-0.5 rounded"
          style={{ background: adding ? 'var(--bg3)' : 'var(--accent)', color: adding ? 'var(--text2)' : '#fff' }}>
          <Plus size={10} />{adding ? t('snippets.cancel') : t('snippets.add')}
        </button>
      </div>

      {/* Add form */}
      {adding && (
        <div className="px-2 pb-2 space-y-1">
          <input value={newTitle} onChange={(e) => setNewTitle(e.target.value)} placeholder={t('snippets.titlePlaceholder')}
            aria-label={t('snippets.titlePlaceholder')}
            className="w-full px-2 py-1 rounded text-xs border-none outline-none" style={{ background: 'var(--bg3)', color: 'var(--text)' }} />
          <textarea value={newCode} onChange={(e) => setNewCode(e.target.value)} placeholder={t('snippets.codePlaceholder')} rows={3}
            aria-label={t('snippets.codePlaceholder')}
            className="w-full px-2 py-1 rounded text-xs font-mono border-none outline-none resize-none"
            style={{ background: 'var(--bg3)', color: 'var(--text)' }} />
          <div className="flex gap-1">
            <input value={newLang} onChange={(e) => setNewLang(e.target.value)} placeholder="go"
              aria-label={t('snippets.language')}
              className="w-20 px-2 py-1 rounded text-xs border-none outline-none" style={{ background: 'var(--bg3)', color: 'var(--text)' }} />
            <input value={newTags} onChange={(e) => setNewTags(e.target.value)} placeholder={t('snippets.tagsPlaceholder')}
              aria-label={t('snippets.tagsPlaceholder')}
              className="flex-1 px-2 py-1 rounded text-xs border-none outline-none" style={{ background: 'var(--bg3)', color: 'var(--text)' }} />
            <button type="button" onClick={add}
              disabled={!canSaveSnippet}
              aria-label={t('snippets.save')}
              aria-disabled={!canSaveSnippet}
              className="px-3 py-1 rounded text-xs font-medium disabled:opacity-50"
              style={{ background: canSaveSnippet ? 'var(--accent)' : 'var(--bg2)', color: canSaveSnippet ? '#fff' : 'var(--text2)' }}
            >
              {t('snippets.save')}
            </button>
          </div>
        </div>
      )}

      {/* Search */}
      <div className="px-2 pb-1">
        <div className="flex items-center gap-1.5 px-2 py-1 rounded text-xs" style={{ background: 'var(--bg3)' }}>
          <Search size={10} style={{ color: 'var(--text2)' }} />
          <input value={search} onChange={(e) => setSearch(e.target.value)}
            aria-label={t('snippets.search')}
            className="flex-1 bg-transparent border-none outline-none text-xs" style={{ color: 'var(--text)' }} placeholder={t('snippets.search')} />
        </div>
      </div>

      {/* List */}
      <div className="flex-1 overflow-y-auto px-2 pb-2 space-y-1">
        {filtered.map((s) => (
          <div key={s.id} className="rounded-lg p-2" style={{ background: 'var(--bg3)' }}>
            <button type="button" aria-expanded={expanded.has(s.id)} onClick={() => toggle(s.id)} className="w-full text-left flex items-center gap-1.5">
              <span className="text-xs font-medium truncate flex-1" style={{ color: 'var(--text)' }}>{s.title}</span>
              <span className="text-xs px-1 py-0.5 rounded shrink-0" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: '9px' }}>
                {s.language}
              </span>
            </button>
            {expanded.has(s.id) && (
              <div className="mt-1.5">
                <pre className="p-2 rounded text-xs font-mono overflow-x-auto max-h-40"
                  style={{ background: 'var(--code-bg)', color: 'var(--text)' }}>{s.code}</pre>
                <div className="flex items-center gap-1 mt-1">
                  {s.tags.map((t) => (
                    <span key={t} className="text-xs px-1.5 py-0.5 rounded-full" style={{ background: 'var(--bg)', color: 'var(--accent)', fontSize: '9px' }}>
                      <Tag size={7} className="inline mr-0.5" />{t}
                    </span>
                  ))}
                  <div className="flex-1" />
                  <button type="button" aria-label={t('snippets.insert')} onClick={() => insertSnippet(s.code)} className="p-0.5 rounded" style={{ color: 'var(--text2)' }} title={t('snippets.insert')}><CornerDownLeft size={10} /></button>
                  <button type="button" aria-label={t('snippets.copy')} onClick={() => copySnippet(s.code)} className="p-0.5 rounded" style={{ color: 'var(--text2)' }} title={t('snippets.copy')}><Copy size={10} /></button>
                  <button type="button" aria-label={t('snippets.delete')} onClick={() => remove(s.id)} className="p-0.5 rounded" style={{ color: 'var(--red)' }} title={t('snippets.delete')}><Trash2 size={10} /></button>
                </div>
              </div>
            )}
          </div>
        ))}
        {filtered.length === 0 && !adding && (
          <div className="text-xs text-center py-6" style={{ color: 'var(--text2)' }}>
            <Code2 size={24} className="mx-auto mb-2 opacity-25" />
            <p>{search ? t('snippets.noMatches') : t('snippets.empty')}</p>
            <p className="opacity-50 mt-1">{t('snippets.emptyHint')}</p>
          </div>
        )}
      </div>
    </div>
  )
}

