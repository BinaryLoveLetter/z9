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
  theme: (localStorage.getItem('z9-theme') as 'dark' | 'light') || 'dark',
  inspectorCollapsed: localStorage.getItem('z9-inspector-collapsed') === 'true',
  terminalVisible: false,
  sidebarTab: 'sessions',
  toggleTheme: () =>
    set((s) => {
      const next = s.theme === 'dark' ? 'light' : 'dark'
      localStorage.setItem('z9-theme', next)
      document.documentElement.className = next
      return { theme: next }
    }),
  toggleInspector: () =>
    set((s) => {
      localStorage.setItem('z9-inspector-collapsed', String(!s.inspectorCollapsed))
      return { inspectorCollapsed: !s.inspectorCollapsed }
    }),
  toggleTerminal: () => set((s) => ({ terminalVisible: !s.terminalVisible })),
  setSidebarTab: (tab) => set({ sidebarTab: tab }),
}))
