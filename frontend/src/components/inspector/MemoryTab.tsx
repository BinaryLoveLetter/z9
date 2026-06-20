import { useState, useEffect, useCallback } from 'react'
import { Brain, Trash2, Edit3, Check, X, Sparkles, Globe, Code, FolderTree, Shield, Bookmark, Plus, Archive, AlertTriangle } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation, type TranslationKey } from '../../i18n'
import Skeleton from '../common/Skeleton'

interface Memory {
  key: string
  value: string
  source: string
}

const categories: MemoryCategory[] = [
  { id: 'language', icon: Globe, labelKey: 'memory.langPref', color: 'var(--accent)',
    match: (k: string, v: string) =>
      k.includes('language') || k.includes('lang') || v.includes('中文') || v.includes('简体') || v.includes('回复') || v.includes('chinese') || v.includes('simplified') || v.includes('reply') },
  { id: 'style', icon: Code, labelKey: 'memory.codeStyle', color: 'var(--green)',
    match: (k: string) =>
      k.includes('style') || k.includes('code') || k.includes('pattern') || k.includes('test') || k.includes('format') },
  { id: 'structure', icon: FolderTree, labelKey: 'memory.projectStruct', color: 'var(--orange)',
    match: (k: string) =>
      k.includes('structure') || k.includes('dir') || k.includes('package') || k.includes('module') || k.includes('file') },
  { id: 'security', icon: Shield, labelKey: 'memory.security', color: 'var(--red)',
    match: (k: string, v: string) =>
      k.includes('security') || k.includes('safety') || k.includes('env') || v.includes('.env') || v.includes('API key') || v.includes('密码') || v.includes('password') },
  { id: 'workflow', icon: Bookmark, labelKey: 'memory.workflow', color: 'var(--purple)',
    match: (k: string) =>
      k.includes('workflow') || k.includes('process') || k.includes('review') || k.includes('commit') || k.includes('deploy') },
]

type MemoryCategory = {
  id: string
  icon: LucideIcon
  labelKey: TranslationKey
  color: string
  match: (key: string, value: string) => boolean
}

type Translate = (key: TranslationKey, fallback?: string) => string

export default function MemoryTab() {
  const { t } = useTranslation()
  const [memories, setMemories] = useState<Memory[]>([])
  const [loading, setLoading] = useState(false)
  const [editingKey, setEditingKey] = useState<string | null>(null)
  const [editValue, setEditValue] = useState('')
  const [addingNew, setAddingNew] = useState(false)
  const [newKey, setNewKey] = useState('')
  const [newValue, setNewValue] = useState('')
  const canAddMemory = newKey.trim() && newValue.trim()
  const [expandedCat, setExpandedCat] = useState<Set<string>>(new Set(categories.map((c) => c.id)))

  const load = useCallback(() => {
    setLoading(true)
    api.get<{ memories?: Memory[] }>('/status').then((data) => {
      if (data.memories) setMemories(data.memories)
    }).catch(() => {}).finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    const timer = setTimeout(load, 0)
    return () => clearTimeout(timer)
  }, [load])

  const startEdit = (m: Memory) => {
    setEditingKey(m.key)
    setEditValue(m.value)
  }

  const saveEdit = (key: string) => {
    const trimmedValue = editValue.trim()
    if (!trimmedValue) return
    setMemories((prev) => prev.map((m) => m.key === key ? { ...m, value: trimmedValue } : m))
    setEditingKey(null)
    api.post('/status', { action: 'update_memory', key, value: trimmedValue }).catch(() => {})
  }

  const remove = (key: string) => {
    setMemories((prev) => prev.filter((m) => m.key !== key))
    api.post('/status', { action: 'delete_memory', key }).catch(() => {})
  }

  const expire = (key: string) => {
    setMemories((prev) => prev.filter((m) => m.key !== key))
    api.post('/status', { action: 'expire_memory', key }).catch(() => {})
  }

  const markLowConfidence = (m: Memory) => {
    const value = m.value.startsWith('[low confidence]') ? m.value : `[low confidence] ${m.value}`
    setMemories((prev) => prev.map((item) => item.key === m.key ? { ...item, value, source: 'low_confidence' } : item))
    api.post('/status', { action: 'low_confidence_memory', key: m.key, value }).catch(() => {})
  }

  const addNew = () => {
    const trimmedKey = newKey.trim()
    const trimmedValue = newValue.trim()
    if (!trimmedKey || !trimmedValue) return
    setMemories((prev) => [{ key: trimmedKey, value: trimmedValue, source: 'manual' }, ...prev])
    api.post('/status', { action: 'update_memory', key: trimmedKey, value: trimmedValue }).catch(() => {})
    setNewKey('')
    setNewValue('')
    setAddingNew(false)
  }

  const toggleCat = (id: string) => {
    setExpandedCat((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id); else next.add(id)
      return next
    })
  }

  // Categorize memories
  const categorized = categories.map((cat) => ({
    ...cat,
    items: memories.filter((m) => cat.match(m.key, m.value)),
  }))
  const uncategorized = memories.filter((m) =>
    !categories.some((cat) => cat.match(m.key, m.value))
  )

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="flex items-center justify-between px-2 pt-2 pb-1">
        <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
          <Brain size={13} style={{ color: 'var(--purple)' }} />
          {t('memory.title')}
        </div>
        <div className="flex items-center gap-1">
          <button type="button" aria-expanded={addingNew} onClick={() => setAddingNew(!addingNew)}
            className="flex items-center gap-1 text-xs px-2 py-0.5 rounded transition-colors"
            style={{ background: addingNew ? 'var(--bg3)' : 'var(--accent)', color: addingNew ? 'var(--text2)' : '#fff' }}>
            <Plus size={10} />
            {addingNew ? t('memory.cancel') : t('memory.add')}
          </button>
          <button type="button" aria-label={t('memory.refresh')} onClick={load} className="p-0.5 rounded transition-colors" style={{ color: 'var(--text2)' }} title={t('memory.refresh')}>
            <Sparkles size={12} />
          </button>
        </div>
      </div>

      {/* Add new form */}
      {addingNew && (
        <div className="px-2 pb-2">
          <input
            aria-label={t('memory.keyPlaceholder')}
            value={newKey}
            onChange={(e) => setNewKey(e.target.value)}
            placeholder={t('memory.keyPlaceholder')}
            className="w-full px-2 py-1 rounded text-xs mb-1 border-none outline-none"
            style={{ background: 'var(--bg3)', color: 'var(--text)' }}
          />
          <div className="flex items-center gap-1">
            <input
              aria-label={t('memory.valuePlaceholder')}
              value={newValue}
              onChange={(e) => setNewValue(e.target.value)}
              placeholder={t('memory.valuePlaceholder')}
              className="flex-1 px-2 py-1 rounded text-xs border-none outline-none"
              style={{ background: 'var(--bg3)', color: 'var(--text)' }}
              onKeyDown={(e) => { if (e.key === 'Enter') addNew() }}
            />
            <button type="button" onClick={addNew}
              disabled={!canAddMemory}
              aria-label={t('memory.save')}
              aria-disabled={!canAddMemory}
              className="px-2 py-1 rounded text-xs font-medium disabled:opacity-50"
              style={{ background: canAddMemory ? 'var(--accent)' : 'var(--bg2)', color: canAddMemory ? '#fff' : 'var(--text2)' }}>
              {t('memory.save')}
            </button>
          </div>
        </div>
      )}

      {/* Memory Palace */}
      <div className="flex-1 overflow-y-auto px-2 pb-2 space-y-2">
        {loading && <Skeleton lines={3} />}
        {!loading && memories.length === 0 && (
          <div className="text-xs text-center py-8" style={{ color: 'var(--text2)' }}>
            <Brain size={28} className="mx-auto mb-2 opacity-25" />
            <p>{t('memory.empty')}</p>
            <p className="opacity-50 mt-1">{t('memory.emptyHintAuto')}</p>
            <p className="opacity-50">{t('memory.emptyHintManual')}</p>
          </div>
        )}

        {/* Category sections */}
        {categorized.map((cat) => {
          if (cat.items.length === 0) return null
          const CatIcon = cat.icon
          const isExpanded = expandedCat.has(cat.id)
          return (
            <div key={cat.id}>
              <button type="button" aria-expanded={isExpanded} onClick={() => toggleCat(cat.id)}
                className="flex items-center gap-1.5 w-full text-xs font-medium py-1"
                style={{ color: cat.color }}>
                <CatIcon size={11} />
                {t(cat.labelKey)}
                <span className="ml-auto text-xs opacity-60">{cat.items.length}</span>
              </button>
              {isExpanded && cat.items.map((m) => (
                <MemoryCard key={m.key} memory={m}
                  t={t}
                  editing={editingKey === m.key}
                  editValue={editValue}
                  onEdit={(v) => setEditValue(v)}
                  onStartEdit={() => startEdit(m)}
                  onSave={() => saveEdit(m.key)}
                  onCancel={() => setEditingKey(null)}
                  onDelete={() => remove(m.key)}
                  onExpire={() => expire(m.key)}
                  onLowConfidence={() => markLowConfidence(m)}
                />
              ))}
            </div>
          )
        })}

        {/* Uncategorized */}
        {uncategorized.length > 0 && (
          <div>
            <div className="text-xs font-medium py-1" style={{ color: 'var(--text2)' }}>
              {t('memory.other')} ({uncategorized.length})
            </div>
            {uncategorized.map((m) => (
              <MemoryCard key={m.key} memory={m}
                t={t}
                editing={editingKey === m.key}
                editValue={editValue}
                onEdit={(v) => setEditValue(v)}
                onStartEdit={() => startEdit(m)}
                onSave={() => saveEdit(m.key)}
                onCancel={() => setEditingKey(null)}
                onDelete={() => remove(m.key)}
                onExpire={() => expire(m.key)}
                onLowConfidence={() => markLowConfidence(m)}
              />
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

function MemoryCard({ memory: m, t, editing, editValue, onEdit, onStartEdit, onSave, onCancel, onDelete, onExpire, onLowConfidence }: {
  memory: Memory
  t: Translate
  editing: boolean
  editValue: string
  onEdit: (v: string) => void
  onStartEdit: () => void
  onSave: () => void
  onCancel: () => void
  onDelete: () => void
  onExpire: () => void
  onLowConfidence: () => void
}) {
  return (
    <div className="rounded-lg p-2 mb-1" style={{ background: 'var(--bg3)' }}>
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-1 flex-1 min-w-0">
          <span className="text-xs font-medium truncate" style={{ color: 'var(--text)' }}>
            {m.key.replace(/_/g, ' ')}
          </span>
          {m.source === 'auto' && (
            <span title={t('memory.autoLearned')} style={{ color: 'var(--accent)', fontSize: '10px' }}>🤖</span>
          )}
          {m.source === 'manual' && (
            <span title={t('memory.manualAdded')} style={{ color: 'var(--text2)', fontSize: '10px' }}>✏️</span>
          )}
          {m.source === 'low_confidence' && (
            <span title={t('memory.lowConfidence')} style={{ color: 'var(--orange)', fontSize: '10px' }}>?</span>
          )}
        </div>
        <div className="flex items-center gap-0.5 shrink-0">
          {editing ? (
            <>
              <button
                type="button"
                aria-label={t('memory.save')}
                disabled={!editValue.trim()}
                aria-disabled={!editValue.trim()}
                className="p-0.5 rounded disabled:opacity-50"
                style={{ color: editValue.trim() ? 'var(--green)' : 'var(--text2)' }}
                onClick={onSave}
              >
                <Check size={10} />
              </button>
              <button type="button" aria-label={t('memory.cancel')} onClick={onCancel} className="p-0.5 rounded" style={{ color: 'var(--text2)' }}><X size={10} /></button>
            </>
          ) : (
            <>
              <button type="button" aria-label={t('memory.markLowConfidence')} onClick={onLowConfidence} className="p-0.5 rounded" style={{ color: 'var(--orange)' }} title={t('memory.markLowConfidence')}><AlertTriangle size={10} /></button>
              <button type="button" aria-label={t('memory.expire')} onClick={onExpire} className="p-0.5 rounded" style={{ color: 'var(--text2)' }} title={t('memory.expire')}><Archive size={10} /></button>
              <button type="button" aria-label={t('memory.edit')} onClick={onStartEdit} className="p-0.5 rounded" style={{ color: 'var(--text2)' }}><Edit3 size={10} /></button>
              <button type="button" aria-label={t('memory.delete')} onClick={onDelete} className="p-0.5 rounded" style={{ color: 'var(--red)' }}><Trash2 size={10} /></button>
            </>
          )}
        </div>
      </div>
      {editing ? (
        <textarea
          aria-label={t('memory.valuePlaceholder')}
          value={editValue}
          onChange={(e) => onEdit(e.target.value)}
          className="w-full bg-transparent border rounded p-1 text-xs resize-none mt-1"
          style={{ borderColor: 'var(--border)', color: 'var(--text)' }}
          rows={2}
          autoFocus
          onKeyDown={(e) => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); onSave() } }}
        />
      ) : (
        <div className="text-xs mt-0.5" style={{ color: 'var(--text2)' }}>{m.value}</div>
      )}
    </div>
  )
}
