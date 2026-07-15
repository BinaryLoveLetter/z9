import { create } from 'zustand'
import { readString, writeString } from '../utils/storage'
import { withTraceHeader } from '../utils/trace'
import { fetchWithAuth } from '../services/auth'

export type ApprovalMode = 'manual' | 'review-only' | 'auto'
export type WorkMode = 'coding' | 'daily'
type Theme = 'dark' | 'light'

interface SettingsState {
  // Work mode
  workMode: WorkMode
  // Appearance
  theme: Theme
  themeAuto: boolean
  // Layout
  workbenchEnabled: boolean
  leftPanelVisible: boolean
  rightPanelVisible: boolean
  collaborationPanelVisible: boolean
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
  memoryEnabled: boolean

  // Feature toggles (UI-only)
  diffEditorEnabled: boolean
  onboardingEnabled: boolean
  contextMenuEnabled: boolean
  dataExportEnabled: boolean

  // PR Automation
  prAutomationEnabled: boolean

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
  toggleCollaborationPanel: () => void
  toggleInspector: () => void
  toggleTerminal: () => void
  toggleZenMode: () => void
  toggleDesktopNotify: () => void
  toggleVerboseTools: () => void
  setWorkMode: (mode: WorkMode) => void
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

export const RIGHT_PANEL_VISIBLE_KEY = 'alaric-right-panel-visible'
export const COLLABORATION_PANEL_VISIBLE_KEY = 'alaric-collaboration-panel-visible'
export const RIGHT_PANEL_LAYOUT_VERSION_KEY = 'alaric-right-panel-layout-version'
export const RIGHT_PANEL_LAYOUT_VERSION = 'hidden-default-v1'
export const WORK_MODE_KEY = 'alaric-work-mode'

function readWorkMode(): WorkMode {
  return readString(WORK_MODE_KEY, 'coding') === 'daily' ? 'daily' : 'coding'
}

export function readInitialRightPanelVisible(): boolean {
  if (readString(RIGHT_PANEL_LAYOUT_VERSION_KEY) !== RIGHT_PANEL_LAYOUT_VERSION) {
    writeString(RIGHT_PANEL_LAYOUT_VERSION_KEY, RIGHT_PANEL_LAYOUT_VERSION)
    writeString(RIGHT_PANEL_VISIBLE_KEY, 'false')
    return false
  }
  return readString(RIGHT_PANEL_VISIBLE_KEY, 'false') === 'true'
}

// Defaults — server is the source of truth, these are fallback
const defaults = {
  zenMode: false,
  desktopNotify: true,
  verboseTools: true,
  diffEditorEnabled: true,
  onboardingEnabled: false,
  contextMenuEnabled: true,
  dataExportEnabled: true,
  storylineEnabled: true,
  achievementsEnabled: true,
  mcpEnabled: true,
  healthReportEnabled: true,
  digestEnabled: true,
  contextHintsEnabled: true,
  memoryEnabled: true,
  approvalMode: 'manual' as ApprovalMode,
  autoApproveSafe: false,
  autoRunHeavyValidation: false,
  prAutomationEnabled: false,
}

function postSettings(patch: Record<string, unknown>) {
  return fetchWithAuth('/api/settings', {
    method: 'POST',
    headers: withTraceHeader({ 'Content-Type': 'application/json' }),
    body: JSON.stringify(patch),
  })
}

function readTheme(): Theme {
  return readString('alaric-theme', 'dark') === 'light' ? 'light' : 'dark'
}

const initialWorkMode = readWorkMode()

export const useSettingsStore = create<SettingsState>((set) => ({
  // Appearance / Layout — local only (no server sync needed)
  workMode: initialWorkMode,
  theme: readTheme(),
  themeAuto: readString('alaric-theme-auto') === 'true',
  workbenchEnabled: initialWorkMode === 'daily' ? false : readString('alaric-workbench-enabled', 'true') !== 'false',
  leftPanelVisible: initialWorkMode === 'daily' ? false : readString('alaric-left-panel-visible', 'true') !== 'false',
  rightPanelVisible: initialWorkMode === 'daily' ? false : readInitialRightPanelVisible(),
  collaborationPanelVisible: readString(COLLABORATION_PANEL_VISIBLE_KEY, 'false') === 'true',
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
      if (next) writeString(WORK_MODE_KEY, 'coding')
      return { workbenchEnabled: next, workMode: next ? 'coding' : s.workMode }
    }),
  toggleLeftPanel: () =>
    set((s) => {
      const next = !s.leftPanelVisible
      writeString('alaric-left-panel-visible', String(next))
      if (next) writeString(WORK_MODE_KEY, 'coding')
      return { leftPanelVisible: next, workMode: next ? 'coding' : s.workMode }
    }),
  toggleRightPanel: () =>
    set((s) => {
      const next = !s.rightPanelVisible
      writeString(RIGHT_PANEL_VISIBLE_KEY, String(next))
      if (next) writeString(WORK_MODE_KEY, 'coding')
      return { rightPanelVisible: next, workMode: next ? 'coding' : s.workMode }
    }),
  toggleCollaborationPanel: () =>
    set((s) => {
      const next = !s.collaborationPanelVisible
      writeString(COLLABORATION_PANEL_VISIBLE_KEY, String(next))
      return { collaborationPanelVisible: next }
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
  setWorkMode: (mode) =>
    set(() => {
      writeString(WORK_MODE_KEY, mode)
      if (mode === 'daily') {
        return {
          workMode: mode,
          workbenchEnabled: false,
          leftPanelVisible: false,
          rightPanelVisible: false,
          terminalVisible: false,
          mobileSidebarOpen: false,
          mobileInspectorOpen: false,
        }
      }
      writeString('alaric-workbench-enabled', 'true')
      writeString('alaric-left-panel-visible', 'true')
      return {
        workMode: mode,
        workbenchEnabled: true,
        leftPanelVisible: true,
        rightPanelVisible: readInitialRightPanelVisible(),
        zenMode: false,
      }
    }),
  setSidebarTab: (tab) => set({ sidebarTab: tab }),
  openWorkbenchPanel: (tab) =>
    set(() => {
      writeString(WORK_MODE_KEY, 'coding')
      writeString('alaric-workbench-enabled', 'true')
      writeString(RIGHT_PANEL_VISIBLE_KEY, 'true')
      return { workMode: 'coding', workbenchEnabled: true, rightPanelVisible: true, sidebarTab: tab }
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
      const res = await fetchWithAuth('/api/settings', {
        headers: withTraceHeader(),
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
        memoryEnabled: data.memory_enabled ?? defaults.memoryEnabled,
        approvalMode: data.approval_mode || defaults.approvalMode,
        autoApproveSafe: data.auto_approve_safe ?? defaults.autoApproveSafe,
        autoRunHeavyValidation: data.auto_run_heavy_validation ?? defaults.autoRunHeavyValidation,
        prAutomationEnabled: data.pr_automation_enabled ?? defaults.prAutomationEnabled,
      })
    } catch (err) { console.warn('[settingsStore] 服务器设置加载失败', err) }
  },

  syncToServer: async (patch) => {
    postSettings(patch).catch(() => {})
  },
}))
