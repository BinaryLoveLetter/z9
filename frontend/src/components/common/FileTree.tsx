import { useState } from 'react'
import { Folder, File, ChevronRight, ChevronDown } from 'lucide-react'

export interface FileTreeEntry {
  name: string
  path: string
  isDir: boolean
  children?: FileTreeEntry[]
}

interface FileTreeProps {
  tree: FileTreeEntry[]
  onSelect: (entry: FileTreeEntry) => void
  search?: string
  className?: string
}

export default function FileTree({ tree, onSelect, search = '', className }: FileTreeProps) {
  const [expanded, setExpanded] = useState<Set<string>>(new Set())

  const toggle = (path: string) => {
    setExpanded((prev) => {
      const next = new Set(prev)
      if (next.has(path)) next.delete(path); else next.add(path)
      return next
    })
  }

  const renderEntry = (entry: FileTreeEntry, depth: number): React.ReactNode => {
    const isExpanded = expanded.has(entry.path)
    const matchSearch = !search || entry.name.toLowerCase().includes(search.toLowerCase())
    if (search && !matchSearch && !entry.isDir) return null

    return (
      <div key={entry.path}>
        <button
          onClick={() => { if (entry.isDir) toggle(entry.path); else onSelect(entry) }}
          className="flex items-center gap-1 w-full text-left px-2 py-1 text-xs rounded transition-colors hover:opacity-80"
          style={{ paddingLeft: `${8 + depth * 12}px`, color: 'var(--text2)' }}>
          {entry.isDir ? (
            <>{isExpanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
              <Folder size={12} style={{ color: 'var(--accent)' }} /></>
          ) : (
            <><span className="w-2.5" /><File size={12} /></>
          )}
          <span className="truncate" style={{ color: entry.isDir ? 'var(--text)' : 'var(--text2)' }}>{entry.name}</span>
        </button>
        {entry.isDir && isExpanded && entry.children?.map((child) => renderEntry(child, depth + 1))}
        {search && !matchSearch && entry.isDir && entry.children?.map((child) => renderEntry(child, depth + 1))}
      </div>
    )
  }

  return <div className={className}>{tree.map((entry) => renderEntry(entry, 0))}</div>
}
