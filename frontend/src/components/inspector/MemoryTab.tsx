import { useState, useEffect } from 'react'
import { Brain, Trash2, Edit3, Check, X } from 'lucide-react'
import { api } from '../../services/api'

interface Memory {
  key: string
  value: string
  source: string
}

export default function MemoryTab() {
  const [memories, setMemories] = useState<Memory[]>([])
  const [loading, setLoading] = useState(false)
  const [editingKey, setEditingKey] = useState<string | null>(null)
  const [editValue, setEditValue] = useState('')

  const load = () => {
    setLoading(true)
    api.get<{ memories?: Memory[] }>('/status').then((data) => {
      if (data.memories) setMemories(data.memories)
    }).catch(() => {}).finally(() => setLoading(false))
  }

  useEffect(() => { load() }, [])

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

  return (
    <div className="p-2">
      <div className="flex items-center justify-between mb-2">
        <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
          <Brain size={13} style={{ color: 'var(--purple)' }} />
          对话记忆
        </div>
        <button onClick={load} className="text-xs px-2 py-0.5 rounded" style={{ color: 'var(--text2)', background: 'var(--bg3)' }}>刷新</button>
      </div>
      {loading && <div className="text-xs" style={{ color: 'var(--text2)' }}>加载中...</div>}
      {!loading && memories.length === 0 && (
        <div className="text-xs p-2" style={{ color: 'var(--text2)' }}>暂无跨会话记忆</div>
      )}
      {memories.map((m) => (
        <div key={m.key} className="rounded p-2 mb-1.5" style={{ background: 'var(--bg3)' }}>
          <div className="flex items-center justify-between mb-0.5">
            <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>{m.key}</span>
            <div className="flex items-center gap-1">
              {editingKey === m.key ? (
                <>
                  <button onClick={() => saveEdit(m.key)} className="p-0.5 rounded" style={{ color: 'var(--green)' }}><Check size={10} /></button>
                  <button onClick={() => setEditingKey(null)} className="p-0.5 rounded" style={{ color: 'var(--text2)' }}><X size={10} /></button>
                </>
              ) : (
                <>
                  <button onClick={() => startEdit(m)} className="p-0.5 rounded" style={{ color: 'var(--text2)' }}><Edit3 size={10} /></button>
                  <button onClick={() => remove(m.key)} className="p-0.5 rounded" style={{ color: 'var(--red)' }}><Trash2 size={10} /></button>
                </>
              )}
            </div>
          </div>
          {editingKey === m.key ? (
            <textarea
              value={editValue}
              onChange={(e) => setEditValue(e.target.value)}
              className="w-full bg-transparent border rounded p-1 text-xs resize-none"
              style={{ borderColor: 'var(--border)', color: 'var(--text)' }}
              rows={2}
              autoFocus
              onKeyDown={(e) => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); saveEdit(m.key) } }}
            />
          ) : (
            <div className="text-xs" style={{ color: 'var(--text2)' }}>{m.value}</div>
          )}
          {m.source && <div className="text-xs mt-0.5" style={{ color: 'var(--text2)', fontStyle: 'italic' }}>来源: {m.source}</div>}
        </div>
      ))}
    </div>
  )
}
