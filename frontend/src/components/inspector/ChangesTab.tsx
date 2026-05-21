import { useState, useEffect } from 'react'
import { GitBranch, Plus, Minus, X } from 'lucide-react'
import { api } from '../../services/api'
import { useSettingsStore } from '../../store/settingsStore'
import Skeleton from '../common/Skeleton'

interface Change {
  file: string
  kind: string
  additions: number
  deletions: number
}

export default function ChangesTab() {
  const [changes, setChanges] = useState<Change[]>([])
  const [loading, setLoading] = useState(false)
  const [diffFile, setDiffFile] = useState<string | null>(null)
  const [diffContent, setDiffContent] = useState('')
  const diffEnabled = useSettingsStore((s) => s.diffEditorEnabled)

  useEffect(() => {
    const timer = setTimeout(() => {
      setLoading(true)
      api.get<{ files?: Change[] }>('/git/diff?source=all')
        .then((data) => { if (data.files) setChanges(data.files) })
        .catch(() => {}).finally(() => setLoading(false))
    }, 0)
    return () => clearTimeout(timer)
  }, [])

  const showDiff = async (file: string) => {
    if (!diffEnabled) return
    setDiffFile(file)
    try {
      const resp = await fetch(`/api/git/diff?file=${encodeURIComponent(file)}`)
      setDiffContent(await resp.text())
    } catch { setDiffContent('加载 diff 失败') }
  }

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
      {loading && <Skeleton lines={2} />}
      {!loading && changes.length === 0 && (
        <div className="text-xs p-2" style={{ color: 'var(--text2)' }}>无变更</div>
      )}
      {changes.map((ch) => (
        <button key={ch.file} onClick={() => showDiff(ch.file)}
          className="w-full flex items-center gap-2 px-2 py-1.5 rounded text-xs text-left transition-colors hover:opacity-80"
          style={{ background: 'var(--bg3)', cursor: diffEnabled ? 'pointer' : 'default' }}>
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
        </button>
      ))}

      {/* Diff viewer */}
      {diffFile && (
        <div className="mt-2">
          <div className="flex items-center justify-between mb-1">
            <span className="text-xs font-mono" style={{ color: 'var(--text)' }}>{diffFile}</span>
            <button onClick={() => { setDiffFile(null); setDiffContent('') }} className="p-0.5 rounded" style={{ color: 'var(--text2)' }}>
              <X size={12} />
            </button>
          </div>
          <pre className="text-xs font-mono p-2 rounded overflow-x-auto max-h-60"
            style={{ background: 'var(--code-bg)', color: 'var(--text)', border: '1px solid var(--border)' }}>
            {diffContent || '加载中...'}
          </pre>
        </div>
      )}
    </div>
  )
}
