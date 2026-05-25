import { create } from 'zustand'

export interface FileEntry {
  name: string
  path: string
  isDir: boolean
  children?: FileEntry[]
  size?: number
  modTime?: string
}

interface WorkspaceState {
  tree: FileEntry[]
  selectedFile: string | null
  fileContent: string | null
  openTabs: Record<string, { content: string; lang: string; saved: boolean; hash?: string }>
  activeTab: string | null
  diagnostics: Array<{ line: number; column: number; message: string; severity: 'error' | 'warning' | 'info' }>
  setTree: (tree: FileEntry[]) => void
  selectFile: (path: string, content: string) => void
  openTab: (filename: string, content: string, lang: string, hash?: string) => void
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
  openTab: (filename, content, lang, hash) =>
    set((s) => ({
      openTabs: { ...s.openTabs, [filename]: { content, lang, saved: true, hash } },
      activeTab: filename,
    })),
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
  activateTab: (filename) => set({ activeTab: filename }),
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
