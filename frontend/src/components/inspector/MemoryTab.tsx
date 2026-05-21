import { useState, useEffect, useCallback } from 'react'
import { Brain, Trash2, Edit3, Check, X, Sparkles, Globe, Code, FolderTree, Shield, Bookmark, Plus } from 'lucide-react'
import { api } from '../../services/api'
import Skeleton from '../common/Skeleton'

interface Memory {
  key: string
  value: string
  source: string
}

// Category definitions for the memory palace
const categories = [
  { id: 'language', icon: Globe, label: '语言偏好', color: 'var(--accent)',
    match: (k: string, v: string) =>
      k.includes('language') || k.includes('lang') || v.includes('中文') || v.includes('简体') || v.includes('回复') },
  { id: 'style', icon: Code, label: '代码风格', color: 'var(--green)',
    match: (k: string) =>
      k.includes('style') || k.includes('code') || k.includes('pattern') || k.includes('test') || k.includes('format') },
  { id: 'structure', icon: FolderTree, label: '项目结构', color: 'var(--orange)',
    match: (k: string) =>
      k.includes('structure') || k.includes('dir') || k.includes('package') || k.includes('module') || k.includes('file') },
  { id: 'security', icon: Shield, label: '安全约束', color: 'var(--red)',
    match: (k: string, v: string) =>
      k.includes('security') || k.includes('safety') || k.includes('env') || v.includes('.env') || v.includes('API key') || v.includes('密码') },
  { id: 'workflow', icon: Bookmark, label: '工作流偏好', color: 'var(--purple)',
    match: (k: string) =>
      k.includes('workflow') || k.includes('process') || k.includes('review') || k.includes('commit') || k.includes('deploy') },
]

export default function MemoryTab() {
  const [memories, setMemories] = useState<Memory[]>([])
  const [loading, setLoading] = useState(false)
  const [editingKey, setEditingKey] = useState<string | null>(null)
  const [editValue, setEditValue] = useState('')
  const [addingNew, setAddingNew] = useState(false)
  const [newKey, setNewKey] = useState('')
  const [newValue, setNewValue] = useState('')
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
    setMemories((prev) => prev.map((m) => m.key === key ? { ...m, value: editValue } : m))
    setEditingKey(null)
    api.post('/status', { action: 'update_memory', key, value: editValue }).catch(() => {})
  }

  const remove = (key: string) => {
    setMemories((prev) => prev.filter((m) => m.key !== key))
    api.post('/status', { action: 'delete_memory', key }).catch(() => {})
  }

  const addNew = () => {
    if (!newKey.trim() || !newValue.trim()) return
    setMemories((prev) => [{ key: newKey, value: newValue, source: 'manual' }, ...prev])
    api.post('/status', { action: 'update_memory', key: newKey, value: newValue }).catch(() => {})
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
          记忆宫殿
        </div>
        <div className="flex items-center gap-1">
          <button onClick={() => setAddingNew(!addingNew)}
            className="flex items-center gap-1 text-xs px-2 py-0.5 rounded transition-colors"
            style={{ background: addingNew ? 'var(--bg3)' : 'var(--accent)', color: addingNew ? 'var(--text2)' : '#fff' }}>
            <Plus size={10} />
            {addingNew ? '取消' : '添加'}
          </button>
          <button onClick={load} className="p-0.5 rounded transition-colors" style={{ color: 'var(--text2)' }} title="刷新">
            <Sparkles size={12} />
          </button>
        </div>
      </div>

      {/* Add new form */}
      {addingNew && (
        <div className="px-2 pb-2">
          <input
            value={newKey}
            onChange={(e) => setNewKey(e.target.value)}
            placeholder="偏好名称，如：preferred_language"
            className="w-full px-2 py-1 rounded text-xs mb-1 border-none outline-none"
            style={{ background: 'var(--bg3)', color: 'var(--text)' }}
          />
          <div className="flex items-center gap-1">
            <input
              value={newValue}
              onChange={(e) => setNewValue(e.target.value)}
              placeholder="偏好内容..."
              className="flex-1 px-2 py-1 rounded text-xs border-none outline-none"
              style={{ background: 'var(--bg3)', color: 'var(--text)' }}
              onKeyDown={(e) => { if (e.key === 'Enter') addNew() }}
            />
            <button onClick={addNew}
              className="px-2 py-1 rounded text-xs font-medium"
              style={{ background: 'var(--accent)', color: '#fff' }}>
              保存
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
            <p>记忆宫殿还是空的</p>
            <p className="opacity-50 mt-1">AI 会在对话中自动学习你的偏好</p>
            <p className="opacity-50">你也可以手动添加</p>
          </div>
        )}

        {/* Category sections */}
        {categorized.map((cat) => {
          if (cat.items.length === 0) return null
          const CatIcon = cat.icon
          const isExpanded = expandedCat.has(cat.id)
          return (
            <div key={cat.id}>
              <button onClick={() => toggleCat(cat.id)}
                className="flex items-center gap-1.5 w-full text-xs font-medium py-1"
                style={{ color: cat.color }}>
                <CatIcon size={11} />
                {cat.label}
                <span className="ml-auto text-xs opacity-60">{cat.items.length}</span>
              </button>
              {isExpanded && cat.items.map((m) => (
                <MemoryCard key={m.key} memory={m}
                  editing={editingKey === m.key}
                  editValue={editValue}
                  onEdit={(v) => setEditValue(v)}
                  onStartEdit={() => startEdit(m)}
                  onSave={() => saveEdit(m.key)}
                  onCancel={() => setEditingKey(null)}
                  onDelete={() => remove(m.key)}
                />
              ))}
            </div>
          )
        })}

        {/* Uncategorized */}
        {uncategorized.length > 0 && (
          <div>
            <div className="text-xs font-medium py-1" style={{ color: 'var(--text2)' }}>
              其他 ({uncategorized.length})
            </div>
            {uncategorized.map((m) => (
              <MemoryCard key={m.key} memory={m}
                editing={editingKey === m.key}
                editValue={editValue}
                onEdit={(v) => setEditValue(v)}
                onStartEdit={() => startEdit(m)}
                onSave={() => saveEdit(m.key)}
                onCancel={() => setEditingKey(null)}
                onDelete={() => remove(m.key)}
              />
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

function MemoryCard({ memory: m, editing, editValue, onEdit, onStartEdit, onSave, onCancel, onDelete }: {
  memory: Memory
  editing: boolean
  editValue: string
  onEdit: (v: string) => void
  onStartEdit: () => void
  onSave: () => void
  onCancel: () => void
  onDelete: () => void
}) {
  return (
    <div className="rounded-lg p-2 mb-1" style={{ background: 'var(--bg3)' }}>
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-1 flex-1 min-w-0">
          <span className="text-xs font-medium truncate" style={{ color: 'var(--text)' }}>
            {m.key.replace(/_/g, ' ')}
          </span>
          {m.source === 'auto' && (
            <span title="AI 自动学习" style={{ color: 'var(--accent)', fontSize: '10px' }}>🤖</span>
          )}
          {m.source === 'manual' && (
            <span title="手动添加" style={{ color: 'var(--text2)', fontSize: '10px' }}>✏️</span>
          )}
        </div>
        <div className="flex items-center gap-0.5 shrink-0">
          {editing ? (
            <>
              <button onClick={onSave} className="p-0.5 rounded" style={{ color: 'var(--green)' }}><Check size={10} /></button>
              <button onClick={onCancel} className="p-0.5 rounded" style={{ color: 'var(--text2)' }}><X size={10} /></button>
            </>
          ) : (
            <>
              <button onClick={onStartEdit} className="p-0.5 rounded" style={{ color: 'var(--text2)' }}><Edit3 size={10} /></button>
              <button onClick={onDelete} className="p-0.5 rounded" style={{ color: 'var(--red)' }}><Trash2 size={10} /></button>
            </>
          )}
        </div>
      </div>
      {editing ? (
        <textarea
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
