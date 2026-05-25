import { create } from 'zustand'
import { readAuthToken, readString, writeString } from '../utils/storage'
import { withTraceHeader } from '../utils/trace'

export type ApprovalMode = 'manual' | 'review-only' | 'auto'
type Theme = 'dark' | 'light'

interface SettingsState {
  // Appearance
  theme: Theme
  themeAuto: boolean
  // Layout
  workbenchEnabled: boolean
  leftPanelVisible: boolean
  rightPanelVisible: boolean
  inspectorCollapsed: boolean
  terminalVisible: boolean
  sidebarTab: string
  // Mobile
  mobileSidebarOpen: boolean
  mobileInspectorOpen: boolean
  isMobile: boolean

  // Preferences
  desktopNotify: boolean
  verboseTools: boolean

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

  // Feature toggles (UI-only)
  diffEditorEnabled: boolean
  onboardingEnabled: boolean
  contextMenuEnabled: boolean
  dataExportEnabled: boolean

  // Zen mode
  zenMode: boolean

  // Approval mode
  approvalMode: ApprovalMode
  autoApproveSafe: boolean
  autoRunHeavyValidation: boolean

  // Actions
  toggleTheme: () => void
  setThemeAuto: (v: boolean) => void
  toggleWorkbench: () => void
  toggleLeftPanel: () => void
  toggleRightPanel: () => void
  toggleInspector: () => void
  toggleTerminal: () => void
  toggleZenMode: () => void
  toggleDesktopNotify: () => void
  toggleVerboseTools: () => void
  setSidebarTab: (tab: string) => void
  openWorkbenchPanel: (tab: string) => void
  setMobileSidebarOpen: (v: boolean) => void
  setMobileInspectorOpen: (v: boolean) => void
  setIsMobile: (v: boolean) => void
  toggleSetting: (key: keyof SettingsState) => void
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
  autoRunHeavyValidation: false,
}

function postSettings(patch: Record<string, unknown>) {
  const token = readAuthToken()
  return fetch('/api/settings', {
    method: 'POST',
    headers: withTraceHeader({ 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) }),
    body: JSON.stringify(patch),
  })
}

function readTheme(): Theme {
  return readString('alaric-theme', 'dark') === 'light' ? 'light' : 'dark'
}

export const useSettingsStore = create<SettingsState>((set) => ({
  // Appearance / Layout — local only (no server sync needed)
  theme: readTheme(),
  themeAuto: readString('alaric-theme-auto') === 'true',
  workbenchEnabled: readString('alaric-workbench-enabled', 'true') !== 'false',
  leftPanelVisible: readString('alaric-left-panel-visible', 'true') !== 'false',
  rightPanelVisible: readString('alaric-right-panel-visible', 'true') !== 'false',
  inspectorCollapsed: readString('alaric-inspector-collapsed') === 'true',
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
      writeString('alaric-theme', next)
      document.documentElement.className = next
      return { theme: next }
    }),
  setThemeAuto: (v) => { writeString('alaric-theme-auto', String(v)); set({ themeAuto: v }) },
  toggleWorkbench: () =>
    set((s) => {
      const next = !s.workbenchEnabled
      writeString('alaric-workbench-enabled', String(next))
      return { workbenchEnabled: next }
    }),
  toggleLeftPanel: () =>
    set((s) => {
      const next = !s.leftPanelVisible
      writeString('alaric-left-panel-visible', String(next))
      return { leftPanelVisible: next }
    }),
  toggleRightPanel: () =>
    set((s) => {
      const next = !s.rightPanelVisible
      writeString('alaric-right-panel-visible', String(next))
      return { rightPanelVisible: next }
    }),
  toggleInspector: () =>
    set((s) => {
      writeString('alaric-inspector-collapsed', String(!s.inspectorCollapsed))
      return { inspectorCollapsed: !s.inspectorCollapsed }
    }),
  toggleTerminal: () => set((s) => ({ terminalVisible: !s.terminalVisible })),
  toggleZenMode: () => set((s) => ({ zenMode: !s.zenMode })),
  toggleDesktopNotify: () => set((s) => ({ desktopNotify: !s.desktopNotify })),
  toggleVerboseTools: () => set((s) => ({ verboseTools: !s.verboseTools })),
  setSidebarTab: (tab) => set({ sidebarTab: tab }),
  openWorkbenchPanel: (tab) =>
    set(() => {
      writeString('alaric-workbench-enabled', 'true')
      writeString('alaric-right-panel-visible', 'true')
      return { workbenchEnabled: true, rightPanelVisible: true, sidebarTab: tab }
    }),
  setMobileSidebarOpen: (v) => set(() => ({ mobileSidebarOpen: v, mobileInspectorOpen: false })),
  setMobileInspectorOpen: (v) => set(() => ({ mobileInspectorOpen: v, mobileSidebarOpen: false })),
  setIsMobile: (v) => set({ isMobile: v }),

  // Toggle a feature flag — syncs to server, reverts local state on failure
  toggleSetting: (key) => {
    const state = useSettingsStore.getState()
    const val = state[key]
    if (typeof val !== 'boolean') return
    const next = !val
    const serverKey = String(key).replace(/Enabled$/, '_enabled').replace(/[A-Z]/g, (c: string) => '_' + c.toLowerCase())
    set({ [key]: next } as Partial<SettingsState>)
    postSettings({ [serverKey]: next }).then((res) => {
      if (!res.ok) set({ [key]: val as never } as Partial<SettingsState>)
    }).catch(() => { set({ [key]: val as never } as Partial<SettingsState>) })
  },

  setApprovalMode: (mode) => {
    const prev = useSettingsStore.getState().approvalMode
    set({ approvalMode: mode })
    postSettings({ approval_mode: mode }).then((res) => {
      if (!res.ok) set({ approvalMode: prev })
    }).catch(() => { set({ approvalMode: prev }) })
  },

  // Load settings from server on startup
  loadFromServer: async () => {
    try {
      const token = readAuthToken()
      const res = await fetch('/api/settings', {
        headers: withTraceHeader(token ? { Authorization: `Bearer ${token}` } : {}),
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
        autoRunHeavyValidation: data.auto_run_heavy_validation ?? defaults.autoRunHeavyValidation,
      })
    } catch { /* server not available, use defaults */ }
  },

  syncToServer: async (patch) => {
    postSettings(patch).catch(() => {})
  },
}))
