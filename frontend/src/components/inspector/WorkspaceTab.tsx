import { useState, useEffect } from 'react'
import { Folder, File, ChevronRight, ChevronDown } from 'lucide-react'
import { api } from '../../services/api'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { detectLang } from '../editor/MonacoEditor'

interface Entry {
  name: string
  path: string
  is_dir: boolean
  children?: Entry[]
  size?: number
}

export default function WorkspaceTab() {
  const [tree, setTree] = useState<Entry[]>([])
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [search, setSearch] = useState('')
  const openTab = useWorkspaceStore((s) => s.openTab)

  useEffect(() => {
    api.get<{ entries?: Entry[] }>('/workspace/tree').then((data) => {
      if (data.entries) setTree(data.entries)
    }).catch(() => {})
  }, [])

  const toggle = (path: string) => {
    setExpanded((prev) => {
      const next = new Set(prev)
      if (next.has(path)) next.delete(path)
      else next.add(path)
      return next
    })
  }

  const handleFileClick = (entry: Entry) => {
    if (entry.is_dir) {
      toggle(entry.path)
      return
    }
    // Fetch file content and open in editor tab
    api.get<{ content?: string }>(`/workspace/file?path=${encodeURIComponent(entry.path)}`).then((data) => {
      const content = data.content || ''
      const lang = detectLang(entry.name)
      openTab(entry.name, content, lang)
    }).catch(() => {
      // Open with empty content on error
      openTab(entry.name, '', detectLang(entry.name))
    })
  }

  const renderEntry = (entry: Entry, depth: number) => {
    const isExpanded = expanded.has(entry.path)
    const isDir = entry.is_dir
    const matchSearch = !search || entry.name.toLowerCase().includes(search.toLowerCase())

    if (search && !matchSearch && !isDir) return null

    return (
      <div key={entry.path}>
        <button
          onClick={() => handleFileClick(entry)}
          className="flex items-center gap-1 w-full text-left px-2 py-1 text-xs rounded transition-colors hover:opacity-80"
          style={{ paddingLeft: `${8 + depth * 12}px`, color: 'var(--text2)' }}
        >
          {isDir ? (
            <>
              {isExpanded ? <ChevronDown size={10} /> : <ChevronRight size={10} />}
              <Folder size={12} style={{ color: 'var(--accent)' }} />
            </>
          ) : (
            <>
              <span className="w-2.5" />
              <File size={12} />
            </>
          )}
          <span className="truncate" style={{ color: isDir ? 'var(--text)' : 'var(--text2)' }}>{entry.name}</span>
        </button>
        {isDir && isExpanded && entry.children?.map((child) => renderEntry(child, depth + 1))}
        {search && !matchSearch && isDir && entry.children?.map((child) => renderEntry(child, depth + 1))}
      </div>
    )
  }

  return (
    <div className="p-2">
      <input
        className="w-full px-2 py-1.5 rounded text-xs mb-2 border-none outline-none"
        style={{ background: 'var(--bg3)', color: 'var(--text)' }}
        placeholder="搜索文件..."
        value={search}
        onChange={(e) => setSearch(e.target.value)}
      />
      <div className="overflow-y-auto max-h-[calc(100vh-200px)]">
        {tree.map((entry) => renderEntry(entry, 0))}
      </div>
    </div>
  )
}
