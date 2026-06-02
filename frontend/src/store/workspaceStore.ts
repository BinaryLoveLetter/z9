import { create } from 'zustand'

export const WORKSPACE_OPEN_TAB_LIMIT = 12
export const WORKSPACE_OPEN_TAB_CONTENT_LIMIT = 512 * 1024

let workspaceTabAccessCounter = 0

export interface FileEntry {
  name: string
  path: string
  isDir: boolean
  children?: FileEntry[]
  size?: number
  modTime?: string
}

export interface WorkspaceTabMetadata {
  size?: number
  lineCount?: number
  truncated?: boolean
  canEdit?: boolean
  editBlockedReason?: string
  redacted?: boolean
}

export interface WorkspaceOpenTab {
  content: string
  lang: string
  saved: boolean
  hash?: string
  metadata?: WorkspaceTabMetadata
  lastAccessed: number
}

interface WorkspaceState {
  tree: FileEntry[]
  selectedFile: string | null
  fileContent: string | null
  openTabs: Record<string, WorkspaceOpenTab>
  activeTab: string | null
  diagnostics: Array<{ line: number; column: number; message: string; severity: 'error' | 'warning' | 'info' }>
  setTree: (tree: FileEntry[]) => void
  selectFile: (path: string, content: string) => void
  openTab: (filename: string, content: string, lang: string, hash?: string, metadata?: WorkspaceTabMetadata) => void
  closeTab: (filename: string) => void
  activateTab: (filename: string) => void
  updateTabContent: (filename: string, content: string) => void
  markTabSaved: (filename: string) => void
  setDiagnostics: (diags: Array<{ line: number; column: number; message: string; severity: 'error' | 'warning' | 'info' }>) => void
}

export const useWorkspaceStore = create<WorkspaceState>((set) => ({
  tree: [],
  selectedFile: null,
  fileContent: null,
  openTabs: {},
  activeTab: null,
  diagnostics: [],
  setTree: (tree) => set({ tree }),
  selectFile: (path, content) => set({ selectedFile: path, fileContent: content }),
  openTab: (filename, content, lang, hash, metadata) =>
    set((s) => {
      const nextTabs = {
        ...s.openTabs,
        [filename]: { content, lang, saved: true, hash, metadata, lastAccessed: nextWorkspaceTabAccess() },
      }
      return {
        openTabs: pruneWorkspaceTabs(nextTabs, filename),
        activeTab: filename,
      }
    }),
  closeTab: (filename) =>
    set((s) => {
      const tabs = { ...s.openTabs }
      delete tabs[filename]
      const keys = Object.keys(tabs)
      return {
        openTabs: tabs,
        activeTab: s.activeTab === filename ? (keys[0] || null) : s.activeTab,
      }
    }),
  activateTab: (filename) => set((s) => {
    const tab = s.openTabs[filename]
    if (!tab) return s
    return {
      openTabs: {
        ...s.openTabs,
        [filename]: { ...tab, lastAccessed: nextWorkspaceTabAccess() },
      },
      activeTab: filename,
    }
  }),
  updateTabContent: (filename, content) =>
    set((s) => {
      if (!s.openTabs[filename]) return s
      return {
        openTabs: {
          ...s.openTabs,
          [filename]: { ...s.openTabs[filename], content, saved: false },
        },
      }
    }),
  markTabSaved: (filename) =>
    set((s) => {
      if (!s.openTabs[filename]) return s
      return {
        openTabs: {
          ...s.openTabs,
          [filename]: { ...s.openTabs[filename], saved: true },
        },
      }
    }),
  setDiagnostics: (diags) => set({ diagnostics: diags }),
}))

function nextWorkspaceTabAccess() {
  workspaceTabAccessCounter += 1
  return workspaceTabAccessCounter
}

export function pruneWorkspaceTabs(tabs: Record<string, WorkspaceOpenTab>, activeTab: string | null): Record<string, WorkspaceOpenTab> {
  let next = { ...tabs }
  while (Object.keys(next).length > WORKSPACE_OPEN_TAB_LIMIT || workspaceTabsContentSize(next) > WORKSPACE_OPEN_TAB_CONTENT_LIMIT) {
    const evictable = Object.entries(next)
      .filter(([filename, tab]) => filename !== activeTab && tab.saved)
      .sort((a, b) => a[1].lastAccessed - b[1].lastAccessed)
    if (evictable.length === 0) break
    const [filename] = evictable[0]
    const { [filename]: _removed, ...rest } = next
    next = rest
  }
  return next
}

function workspaceTabsContentSize(tabs: Record<string, WorkspaceOpenTab>): number {
  return Object.values(tabs).reduce((total, tab) => total + tab.content.length, 0)
}
