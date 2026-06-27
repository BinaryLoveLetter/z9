import { memo, useState } from 'react'
import { Folder, File, ChevronRight, ChevronDown } from 'lucide-react'

export interface FileTreeEntry {
  name: string
  path: string
  isDir: boolean
  children?: FileTreeEntry[]
  childrenLoaded?: boolean
  loading?: boolean
  truncated?: boolean
}

interface FileTreeProps {
  tree: FileTreeEntry[]
  onSelect: (entry: FileTreeEntry) => void
  onToggleDir?: (entry: FileTreeEntry, expanded: boolean) => void
  search?: string
  className?: string
}

function FileTreeInner({ tree, onSelect, onToggleDir, search = '', className }: FileTreeProps) {
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const normalizedSearch = search.trim().toLowerCase()

  const toggle = (entry: FileTreeEntry) => {
    const nextExpanded = !expanded.has(entry.path)
    setExpanded((prev) => {
      const next = new Set(prev)
      if (next.has(entry.path)) next.delete(entry.path); else next.add(entry.path)
      return next
    })
    onToggleDir?.(entry, nextExpanded)
  }

  const renderEntry = (entry: FileTreeEntry, depth: number): React.ReactNode => {
    const isExpanded = expanded.has(entry.path)
    const matchSearch = !normalizedSearch || entry.name.toLowerCase().includes(normalizedSearch)
    if (normalizedSearch && !matchSearch && !entry.isDir) return null

    return (
      <div key={entry.path}>
        <button
          type="button"
          aria-expanded={entry.isDir ? isExpanded : undefined}
          onClick={() => { if (entry.isDir) toggle(entry); else onSelect(entry) }}
          className="ui-focus-ring flex items-center gap-1 w-full text-left px-2 py-1 text-xs rounded transition-colors hover:bg-[var(--bg3)]"
          style={{ paddingLeft: `${8 + depth * 12}px`, color: 'var(--text2)' }}>
          {entry.isDir ? (
            <>{isExpanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
              <Folder size={12} style={{ color: 'var(--accent)' }} /></>
          ) : (
            <><span className="w-2.5" /><File size={12} /></>
          )}
          <span className="truncate" style={{ color: entry.isDir ? 'var(--text)' : 'var(--text2)' }}>
            {entry.name}{entry.loading ? ' ...' : ''}
          </span>
        </button>
        {entry.isDir && isExpanded && entry.children?.map((child) => renderEntry(child, depth + 1))}
        {normalizedSearch && !matchSearch && entry.isDir && entry.children?.map((child) => renderEntry(child, depth + 1))}
      </div>
    )
  }

  return <div className={className}>{tree.map((entry) => renderEntry(entry, 0))}</div>
}

const FileTree = memo(FileTreeInner)
export default FileTree
