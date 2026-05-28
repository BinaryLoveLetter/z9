import { useState, useEffect } from 'react'
import { api } from '../../services/api'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { useTranslation } from '../../i18n'
import { detectLang } from '../editor/MonacoEditor'
import FileTree, { type FileTreeEntry } from '../common/FileTree'

interface Entry { name: string; path: string; is_dir?: boolean; type?: string; children?: Entry[]; size?: number }
interface WorkspaceFileResponse { content?: string; lines?: string[]; hash?: string }

function normalizeEntry(entry: Entry): FileTreeEntry {
  return {
    name: entry.name,
    path: entry.path,
    isDir: entry.is_dir ?? entry.type === 'dir',
    children: entry.children?.map(normalizeEntry),
  }
}

export default function WorkspaceTab() {
  const { t } = useTranslation()
  const [tree, setTree] = useState<FileTreeEntry[]>([])
  const [search, setSearch] = useState('')
  const openTab = useWorkspaceStore((s) => s.openTab)

  useEffect(() => {
    api.get<{ entries?: Entry[] }>('/workspace/tree').then((data) => {
      if (data.entries) setTree(data.entries.map(normalizeEntry))
    }).catch(() => {})
  }, [])

  const handleSelect = (entry: FileTreeEntry) => {
    if (entry.isDir) return
    api.get<WorkspaceFileResponse>(`/workspace/file?path=${encodeURIComponent(entry.path)}`)
      .then((data) => {
        const content = data.content ?? (Array.isArray(data.lines) ? data.lines.join('\n') : '')
        openTab(entry.path, content, detectLang(entry.name), data.hash)
        document.dispatchEvent(new CustomEvent('alaric-open-editor'))
      })
      .catch(() => {
        openTab(entry.path, '', detectLang(entry.name))
        document.dispatchEvent(new CustomEvent('alaric-open-editor'))
      })
  }

  return (
    <div className="p-2">
      <input className="w-full px-2 py-1.5 rounded text-xs mb-2 border-none outline-none"
        style={{ background: 'var(--bg3)', color: 'var(--text)' }}
        placeholder={t('workspace.searchFiles')} value={search} onChange={(e) => setSearch(e.target.value)} />
      <div className="overflow-y-auto max-h-[calc(100vh-200px)]">
        <FileTree tree={tree} onSelect={handleSelect} search={search} />
      </div>
    </div>
  )
}
