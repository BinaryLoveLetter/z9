import { useState, useEffect } from 'react'
import { BookOpen, Star } from 'lucide-react'
import { api } from '../../services/api'

interface ChronicleEntry {
  id: number
  content: string
  category: string
  source_session: string
  importance: number
  verified: boolean
}

export default function ChronicleTab() {
  const [entries, setEntries] = useState<ChronicleEntry[]>([])
  const [loading, setLoading] = useState(false)
  const [filter, setFilter] = useState('')

  useEffect(() => {
    setLoading(true)
    api.get<{ entries?: ChronicleEntry[] }>(`/chronicle?category=${filter}`).then((data) => {
      if (data.entries) setEntries(data.entries)
    }).catch(() => {}).finally(() => setLoading(false))
  }, [filter])

  const categories = ['', 'bug_fix', 'pattern', 'preference', 'general']

  return (
    <div className="p-2">
      <div className="flex items-center gap-1.5 mb-2 text-xs font-medium" style={{ color: 'var(--text)' }}>
        <BookOpen size={13} style={{ color: 'var(--accent)' }} />
        Chronicle 记忆
      </div>
      <div className="flex gap-1 mb-2 flex-wrap">
        {categories.map((c) => (
          <button key={c} onClick={() => setFilter(c)} className="text-xs px-2 py-0.5 rounded"
            style={{ background: filter === c ? 'var(--accent)' : 'var(--bg3)', color: filter === c ? '#fff' : 'var(--text2)' }}>
            {c || '全部'}
          </button>
        ))}
      </div>
      {loading && <div className="text-xs" style={{ color: 'var(--text2)' }}>加载中...</div>}
      {!loading && entries.length === 0 && (
        <div className="text-xs p-2" style={{ color: 'var(--text2)' }}>暂无结构化记忆</div>
      )}
      {entries.map((e) => (
        <div key={e.id} className="rounded p-2 mb-1.5" style={{ background: 'var(--bg3)' }}>
          <div className="flex items-center justify-between mb-0.5">
            <span className="text-xs px-1.5 py-0.5 rounded" style={{ background: 'var(--bg)', color: 'var(--text2)' }}>{e.category}</span>
            <div className="flex items-center gap-1">
              {Array.from({ length: e.importance }).map((_, i) => (
                <Star key={i} size={8} style={{ color: 'var(--orange)' }} />
              ))}
              {e.verified && <span className="text-xs" style={{ color: 'var(--green)' }}>✓</span>}
            </div>
          </div>
          <div className="text-xs mt-1" style={{ color: 'var(--text)' }}>{e.content}</div>
        </div>
      ))}
    </div>
  )
}
