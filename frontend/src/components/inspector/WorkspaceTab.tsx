import { useState, useEffect } from 'react'
import { api } from '../../services/api'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { detectLang } from '../editor/MonacoEditor'
import FileTree, { type FileTreeEntry } from '../common/FileTree'

interface Entry { name: string; path: string; is_dir: boolean; children?: Entry[]; size?: number }

export default function WorkspaceTab() {
  const [tree, setTree] = useState<FileTreeEntry[]>([])
  const [search, setSearch] = useState('')
  const openTab = useWorkspaceStore((s) => s.openTab)

  useEffect(() => {
    api.get<{ entries?: Entry[] }>('/workspace/tree').then((data) => {
      if (data.entries) setTree(data.entries as unknown as FileTreeEntry[])
    }).catch(() => {})
  }, [])

  const handleSelect = (entry: FileTreeEntry) => {
    if (entry.isDir) return
    api.get<{ content?: string; hash?: string }>(`/workspace/file?path=${encodeURIComponent(entry.path)}`)
      .then((data) => {
        openTab(entry.path, data.content || '', detectLang(entry.name))
        if (data.hash) {
          useWorkspaceStore.setState((s) => {
            const tab = s.openTabs[entry.path]
            if (tab) return { openTabs: { ...s.openTabs, [entry.path]: { ...tab, hash: data.hash } } }
            return {}
          })
        }
      })
      .catch(() => { openTab(entry.path, '', detectLang(entry.name)) })
  }

  return (
    <div className="p-2">
      <input className="w-full px-2 py-1.5 rounded text-xs mb-2 border-none outline-none"
        style={{ background: 'var(--bg3)', color: 'var(--text)' }}
        placeholder="搜索文件..." value={search} onChange={(e) => setSearch(e.target.value)} />
      <div className="overflow-y-auto max-h-[calc(100vh-200px)]">
        <FileTree tree={tree} onSelect={handleSelect} search={search} />
      </div>
    </div>
  )
}
