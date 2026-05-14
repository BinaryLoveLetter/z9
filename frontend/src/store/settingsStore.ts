import { create } from 'zustand'

interface SettingsState {
  theme: 'dark' | 'light'
  inspectorCollapsed: boolean
  terminalVisible: boolean
  sidebarTab: 'sessions' | 'status' | 'agent'
  toggleTheme: () => void
  toggleInspector: () => void
  toggleTerminal: () => void
  setSidebarTab: (tab: 'sessions' | 'status' | 'agent') => void
}

export const useSettingsStore = create<SettingsState>((set) => ({
  theme: (localStorage.getItem('alaric-theme') as 'dark' | 'light') || 'dark',
  inspectorCollapsed: localStorage.getItem('alaric-inspector-collapsed') === 'true',
  terminalVisible: false,
  sidebarTab: 'sessions',
  toggleTheme: () =>
    set((s) => {
      const next = s.theme === 'dark' ? 'light' : 'dark'
      localStorage.setItem('alaric-theme', next)
      document.documentElement.className = next
      return { theme: next }
    }),
  toggleInspector: () =>
    set((s) => {
      localStorage.setItem('alaric-inspector-collapsed', String(!s.inspectorCollapsed))
      return { inspectorCollapsed: !s.inspectorCollapsed }
    }),
  toggleTerminal: () => set((s) => ({ terminalVisible: !s.terminalVisible })),
  setSidebarTab: (tab) => set({ sidebarTab: tab }),
}))
