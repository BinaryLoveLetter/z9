import { create } from 'zustand'

export type ApprovalMode = 'manual' | 'review-only' | 'auto'

interface SettingsState {
  // Appearance
  theme: 'dark' | 'light'
  // Layout
  inspectorCollapsed: boolean
  terminalVisible: boolean
  sidebarTab: string
  // Mobile
  mobileSidebarOpen: boolean
  mobileInspectorOpen: boolean
  isMobile: boolean

  // Feature toggles (synced with server .alaric/settings.json)
  storylineEnabled: boolean
  achievementsEnabled: boolean
  mcpEnabled: boolean
  healthReportEnabled: boolean
  digestEnabled: boolean
  contextHintsEnabled: boolean
  reviewEnabled: boolean
  warRoomEnabled: boolean
  workshopEnabled: boolean
  memoryEnabled: boolean
  releaseNotesEnabled: boolean

  // Zen mode
  zenMode: boolean

  // Approval mode
  approvalMode: ApprovalMode
  autoApproveSafe: boolean

  // Actions
  toggleTheme: () => void
  setThemeAuto: (v: boolean) => void
  toggleInspector: () => void
  toggleTerminal: () => void
  toggleZenMode: () => void
  toggleDesktopNotify: () => void
  toggleVerboseTools: () => void
  setSidebarTab: (tab: string) => void
  setMobileSidebarOpen: (v: boolean) => void
  setMobileInspectorOpen: (v: boolean) => void
  setIsMobile: (v: boolean) => void
  toggleSetting: (key: string) => void
  setApprovalMode: (mode: ApprovalMode) => void
  // Sync from server
  loadFromServer: () => Promise<void>
  syncToServer: (patch: Record<string, unknown>) => Promise<void>
}

// Defaults — server is the source of truth, these are fallback
const defaults = {
  zenMode: false,
  desktopNotify: true,
  verboseTools: true,
  diffEditorEnabled: true,
  onboardingEnabled: true,
  contextMenuEnabled: true,
  dataExportEnabled: true,
  storylineEnabled: true,
  achievementsEnabled: true,
  mcpEnabled: true,
  healthReportEnabled: true,
  digestEnabled: true,
  contextHintsEnabled: true,
  reviewEnabled: false,
  warRoomEnabled: false,
  workshopEnabled: false,
  memoryEnabled: false,
  releaseNotesEnabled: false,
  approvalMode: 'manual' as ApprovalMode,
  autoApproveSafe: false,
}

function postSettings(patch: Record<string, unknown>) {
  const token = localStorage.getItem('alaric_token') || ''
  return fetch('/api/settings', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) },
    body: JSON.stringify(patch),
  })
}

export const useSettingsStore = create<SettingsState>((set, get) => ({
  // Appearance / Layout — local only (no server sync needed)
  theme: (localStorage.getItem('alaric-theme') as 'dark' | 'light') || 'dark',
  themeAuto: localStorage.getItem("alaric-theme-auto") === "true",
  inspectorCollapsed: localStorage.getItem('alaric-inspector-collapsed') === 'true',
  terminalVisible: false,
  sidebarTab: 'sessions',
  mobileSidebarOpen: false,
  mobileInspectorOpen: false,
  isMobile: false,

  // Feature toggles — start with defaults, server overwrites
  ...defaults,

  // Actions
  toggleTheme: () =>
    set((s) => {
      const next = s.theme === 'dark' ? 'light' : 'dark'
      localStorage.setItem('alaric-theme', next)
      document.documentElement.className = next
      return { theme: next }
    }),
  setThemeAuto: (v) => { localStorage.setItem("alaric-theme-auto", String(v)); set({ themeAuto: v }) },
  toggleInspector: () =>
    set((s) => {
      localStorage.setItem('alaric-inspector-collapsed', String(!s.inspectorCollapsed))
      return { inspectorCollapsed: !s.inspectorCollapsed }
    }),
  toggleTerminal: () => set((s) => ({ terminalVisible: !s.terminalVisible })),
  toggleZenMode: () => set((s) => ({ zenMode: !s.zenMode })),
  toggleDesktopNotify: () => set((s) => ({ desktopNotify: !s.desktopNotify })),
  toggleVerboseTools: () => set((s) => ({ verboseTools: !s.verboseTools })),
  setSidebarTab: (tab) => set({ sidebarTab: tab }),
  setMobileSidebarOpen: (v) => set(() => ({ mobileSidebarOpen: v, mobileInspectorOpen: false })),
  setMobileInspectorOpen: (v) => set(() => ({ mobileInspectorOpen: v, mobileSidebarOpen: false })),
  setIsMobile: (v) => set({ isMobile: v }),

  // Toggle a feature flag — updates local state AND syncs to server file
  toggleSetting: (key) =>
    set((s) => {
      const val = s[key as keyof SettingsState]
      if (typeof val !== 'boolean') return {}
      const next = !val
      // Sync to server (fire-and-forget)
      postSettings({ [key.replace(/Enabled$/, '_enabled').replace(/[A-Z]/g, (c) => '_' + c.toLowerCase())]: next })
        .catch(() => {})
      return { [key]: next } as Partial<SettingsState>
    }),

  setApprovalMode: (mode) => {
    postSettings({ approval_mode: mode }).catch(() => {})
    set({ approvalMode: mode })
  },

  // Load settings from server on startup
  loadFromServer: async () => {
    try {
      const token = localStorage.getItem('alaric_token') || ''
      const res = await fetch('/api/settings', {
        headers: token ? { Authorization: `Bearer ${token}` } : {},
      })
      if (!res.ok) return
      const data = await res.json()
      set({
        storylineEnabled: data.storyline_enabled ?? defaults.storylineEnabled,
        achievementsEnabled: data.achievements_enabled ?? defaults.achievementsEnabled,
        mcpEnabled: data.mcp_enabled ?? defaults.mcpEnabled,
        healthReportEnabled: data.health_report_enabled ?? defaults.healthReportEnabled,
        digestEnabled: data.digest_enabled ?? defaults.digestEnabled,
        contextHintsEnabled: data.context_hints_enabled ?? defaults.contextHintsEnabled,
        reviewEnabled: data.review_enabled ?? defaults.reviewEnabled,
        warRoomEnabled: data.war_room_enabled ?? defaults.warRoomEnabled,
        workshopEnabled: data.workshop_enabled ?? defaults.workshopEnabled,
        memoryEnabled: data.memory_enabled ?? defaults.memoryEnabled,
        releaseNotesEnabled: data.release_notes_enabled ?? defaults.releaseNotesEnabled,
        approvalMode: data.approval_mode || defaults.approvalMode,
        autoApproveSafe: data.auto_approve_safe ?? defaults.autoApproveSafe,
      })
    } catch { /* server not available, use defaults */ }
  },

  syncToServer: async (patch) => {
    postSettings(patch).catch(() => {})
  },
}))
