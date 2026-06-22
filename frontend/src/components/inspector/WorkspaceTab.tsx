import { useCallback, useState, useEffect } from 'react'
import { AlertCircle, FolderOpen, Search } from 'lucide-react'
import { api } from '../../services/api'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { useTranslation } from '../../i18n'
import { detectLang } from '../../utils/language'
import FileTree, { type FileTreeEntry } from '../common/FileTree'

interface Entry { name: string; path: string; is_dir?: boolean; type?: string; children?: Entry[]; size?: number; truncated?: boolean }
interface WorkspaceFileResponse {
  content?: string
  lines?: string[]
  hash?: string
  size?: number
  line_count?: number
  truncated?: boolean
  can_edit?: boolean
  edit_blocked_reason?: string
  redacted?: boolean
}

let rootTreeRequest: Promise<FileTreeEntry[]> | null = null

function normalizeEntry(entry: Entry): FileTreeEntry {
  const isDir = entry.is_dir ?? entry.type === 'dir'
  return {
    name: entry.name,
    path: entry.path,
    isDir,
    children: entry.children?.map(normalizeEntry),
    childrenLoaded: isDir ? Boolean(entry.children && !entry.truncated) : true,
    truncated: entry.truncated,
  }
}

function updateTreeEntry(entries: FileTreeEntry[], path: string, updater: (entry: FileTreeEntry) => FileTreeEntry): FileTreeEntry[] {
  return entries.map((entry) => {
    if (entry.path === path) return updater(entry)
    if (!entry.children?.length) return entry
    return { ...entry, children: updateTreeEntry(entry.children, path, updater) }
  })
}

function fetchRootWorkspaceTree(): Promise<FileTreeEntry[]> {
  return api.get<{ entries?: Entry[] }>('/workspace/tree?depth=1')
    .then((data) => data.entries?.map(normalizeEntry) ?? [])
}

export function preloadWorkspaceTree(): Promise<FileTreeEntry[]> {
  if (!rootTreeRequest) {
    rootTreeRequest = fetchRootWorkspaceTree().catch((error) => {
      rootTreeRequest = null
      throw error
    })
  }
  return rootTreeRequest
}

export default function WorkspaceTab() {
  const { t } = useTranslation()
  const [tree, setTree] = useState<FileTreeEntry[]>([])
  const [search, setSearch] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const openTab = useWorkspaceStore((s) => s.openTab)

  useEffect(() => {
    let cancelled = false
    preloadWorkspaceTree()
      .then((entries) => {
        if (!cancelled) {
          setTree(entries)
          setLoading(false)
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : t('workspace.loadFailed'))
          setLoading(false)
        }
      })
    return () => {
      cancelled = true
    }
  }, [t])

  const handleToggleDir = useCallback((entry: FileTreeEntry, expanded: boolean) => {
    if (!expanded || !entry.isDir || entry.loading || entry.childrenLoaded) return
    setTree((prev) => updateTreeEntry(prev, entry.path, (item) => ({ ...item, loading: true })))
    api.get<{ entries?: Entry[] }>(`/workspace/tree?path=${encodeURIComponent(entry.path)}&depth=0`)
      .then((data) => {
        const children = data.entries?.map(normalizeEntry) ?? []
        setTree((prev) => updateTreeEntry(prev, entry.path, (item) => ({
          ...item,
          children,
          childrenLoaded: true,
          loading: false,
          truncated: false,
        })))
      })
      .catch(() => {
        setTree((prev) => updateTreeEntry(prev, entry.path, (item) => ({ ...item, loading: false })))
      })
  }, [])

  const handleSelect = useCallback((entry: FileTreeEntry) => {
    if (entry.isDir) return
    api.get<WorkspaceFileResponse>(`/workspace/file?path=${encodeURIComponent(entry.path)}`)
      .then((data) => {
        const content = data.content ?? (Array.isArray(data.lines) ? data.lines.join('\n') : '')
        openTab(entry.path, content, detectLang(entry.name), data.hash, {
          size: data.size,
          lineCount: data.line_count,
          truncated: data.truncated,
          canEdit: data.can_edit,
          editBlockedReason: data.edit_blocked_reason,
          redacted: data.redacted,
        })
        document.dispatchEvent(new CustomEvent('alaric-open-editor'))
      })
      .catch(() => {
        openTab(entry.path, '', detectLang(entry.name))
        document.dispatchEvent(new CustomEvent('alaric-open-editor'))
      })
  }, [openTab])

  return (
    <div className="p-2 space-y-2">
      <div className="ui-focus-ring flex min-h-8 items-center gap-1.5 rounded-md px-2" style={{ background: 'var(--bg3)' }}>
        <Search size={11} style={{ color: 'var(--text2)' }} />
        <input
          className="min-w-0 flex-1 bg-transparent border-none outline-none text-xs"
          style={{ color: 'var(--text)' }}
          aria-label={t('workspace.searchFiles')}
          placeholder={t('workspace.searchFiles')}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
      </div>
      {error && (
        <div className="ui-card-muted flex items-start gap-2 p-2 text-xs leading-relaxed" style={{ color: 'var(--red)' }}>
          <AlertCircle size={13} className="mt-0.5 shrink-0" />
          <span className="min-w-0 break-words">{error}</span>
        </div>
      )}
      {!loading && !error && tree.length === 0 && (
        <div className="ui-card-muted flex items-start gap-2 p-2 text-xs leading-relaxed" style={{ color: 'var(--text2)' }}>
          <FolderOpen size={13} className="mt-0.5 shrink-0" style={{ color: 'var(--accent)' }} />
          <span>{t('workspace.selectFilePrompt')}</span>
        </div>
      )}
      <div className="overflow-y-auto max-h-[calc(100vh-200px)]">
        {loading && (
          <div className="ui-card-muted p-2 text-xs" style={{ color: 'var(--text2)' }}>
            {t('workspace.loading')}
          </div>
        )}
        <FileTree tree={tree} onSelect={handleSelect} onToggleDir={handleToggleDir} search={search} />
      </div>
    </div>
  )
}
