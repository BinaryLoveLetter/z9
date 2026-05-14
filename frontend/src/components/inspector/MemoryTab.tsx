import { useState, useEffect } from 'react'
import { Brain, Trash2, Edit3 } from 'lucide-react'
import { api } from '../../services/api'

interface Memory {
  key: string
  value: string
  source: string
}

export default function MemoryTab() {
  const [memories, setMemories] = useState<Memory[]>([])
  const [loading, setLoading] = useState(false)

  const load = () => {
    setLoading(true)
    api.get<{ memories?: Memory[] }>('/status').then((data) => {
      if (data.memories) setMemories(data.memories)
    }).catch(() => {}).finally(() => setLoading(false))
  }

  useEffect(() => { load() }, [])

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
              <button className="p-0.5 rounded" style={{ color: 'var(--text2)' }}><Edit3 size={10} /></button>
              <button className="p-0.5 rounded" style={{ color: 'var(--red)' }}><Trash2 size={10} /></button>
            </div>
          </div>
          <div className="text-xs" style={{ color: 'var(--text2)' }}>{m.value}</div>
          {m.source && <div className="text-xs mt-0.5" style={{ color: 'var(--text2)', fontStyle: 'italic' }}>来源: {m.source}</div>}
        </div>
      ))}
    </div>
  )
}
