import { useState, useEffect } from 'react'
import { GitBranch, Plus, Minus } from 'lucide-react'
import { api } from '../../services/api'

interface Change {
  file: string
  kind: string
  additions: number
  deletions: number
}

export default function ChangesTab() {
  const [changes, setChanges] = useState<Change[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    setLoading(true)
    api.get<{ files?: Change[] }>('/git/diff?source=worktree')
      .then((data) => {
        if (data.files) setChanges(data.files)
      })
      .catch(() => {})
      .finally(() => setLoading(false))
  }, [])

  const kindColor = (kind: string) => {
    switch (kind) {
      case 'added': return 'var(--green)'
      case 'modified': return 'var(--orange)'
      case 'deleted': return 'var(--red)'
      default: return 'var(--text2)'
    }
  }

  return (
    <div className="p-2">
      <div className="flex items-center gap-2 mb-2">
        <GitBranch size={14} style={{ color: 'var(--text2)' }} />
        <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>Git 变更</span>
      </div>
      {loading && <div className="text-xs p-2" style={{ color: 'var(--text2)' }}>加载中...</div>}
      {!loading && changes.length === 0 && (
        <div className="text-xs p-2" style={{ color: 'var(--text2)' }}>无变更</div>
      )}
      {changes.map((ch) => (
        <div key={ch.file} className="flex items-center gap-2 px-2 py-1.5 rounded text-xs" style={{ background: 'var(--bg3)' }}>
          <span className="text-xs px-1 py-0.5 rounded" style={{ background: kindColor(ch.kind), color: '#fff' }}>
            {ch.kind === 'added' ? 'A' : ch.kind === 'deleted' ? 'D' : 'M'}
          </span>
          <span className="flex-1 truncate" style={{ fontFamily: 'var(--font-mono)', color: 'var(--text)' }}>
            {ch.file}
          </span>
          {ch.additions > 0 && (
            <span className="flex items-center gap-0.5 text-xs" style={{ color: 'var(--green)' }}>
              <Plus size={10} />{ch.additions}
            </span>
          )}
          {ch.deletions > 0 && (
            <span className="flex items-center gap-0.5 text-xs" style={{ color: 'var(--red)' }}>
              <Minus size={10} />{ch.deletions}
            </span>
          )}
        </div>
      ))}
    </div>
  )
}
