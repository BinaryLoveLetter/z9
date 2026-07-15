import { describe, it, expect, beforeEach } from 'vitest'
import {
  COLLABORATION_PANEL_VISIBLE_KEY,
  readInitialRightPanelVisible,
  RIGHT_PANEL_LAYOUT_VERSION,
  RIGHT_PANEL_LAYOUT_VERSION_KEY,
  RIGHT_PANEL_VISIBLE_KEY,
  WORK_MODE_KEY,
  useSettingsStore,
} from './settingsStore'

// Polyfill browser globals for Node test environment
if (typeof globalThis.document === 'undefined') {
  (globalThis as Record<string, unknown>).document = { documentElement: { className: '' } }
}

const localStore: Record<string, string> = {}
if (typeof globalThis.localStorage === 'undefined') {
  (globalThis as Record<string, unknown>).localStorage = {
    getItem: (key: string) => localStore[key] ?? null,
    setItem: (key: string, value: string) => { localStore[key] = value },
    removeItem: (key: string) => { delete localStore[key] },
    clear: () => { for (const key of Object.keys(localStore)) delete localStore[key] },
  }
}

beforeEach(() => {
  localStorage.clear()
  // Reset to defaults
  useSettingsStore.setState({
    workMode: 'coding',
    theme: 'dark',
    zenMode: false,
    workbenchEnabled: true,
    leftPanelVisible: true,
    rightPanelVisible: true,
    collaborationPanelVisible: false,
    inspectorCollapsed: false,
    terminalVisible: false,
    sidebarTab: 'sessions',
    mobileSidebarOpen: false,
    mobileInspectorOpen: false,
    isMobile: false,
    desktopNotify: true,
    verboseTools: true,
    memoryEnabled: true,
    approvalMode: 'manual',
    autoApproveSafe: false,
  })
})

describe('settingsStore theme', () => {
  it('toggleTheme switches between dark and light', () => {
    useSettingsStore.setState({ theme: 'dark' })
    useSettingsStore.getState().toggleTheme()
    expect(useSettingsStore.getState().theme).toBe('light')
    useSettingsStore.getState().toggleTheme()
    expect(useSettingsStore.getState().theme).toBe('dark')
  })
})

describe('settingsStore layout toggles', () => {
  it('migrates the old right panel default to hidden once', () => {
    localStorage.setItem(RIGHT_PANEL_VISIBLE_KEY, 'true')
    expect(readInitialRightPanelVisible()).toBe(false)
    expect(localStorage.getItem(RIGHT_PANEL_VISIBLE_KEY)).toBe('false')
    expect(localStorage.getItem(RIGHT_PANEL_LAYOUT_VERSION_KEY)).toBe(RIGHT_PANEL_LAYOUT_VERSION)
  })

  it('keeps the explicit right panel preference after migration', () => {
    localStorage.setItem(RIGHT_PANEL_LAYOUT_VERSION_KEY, RIGHT_PANEL_LAYOUT_VERSION)
    localStorage.setItem(RIGHT_PANEL_VISIBLE_KEY, 'true')
    expect(readInitialRightPanelVisible()).toBe(true)
  })

  it('toggleWorkbench flips workbenchEnabled', () => {
    useSettingsStore.setState({ workbenchEnabled: true })
    useSettingsStore.getState().toggleWorkbench()
    expect(useSettingsStore.getState().workbenchEnabled).toBe(false)
    useSettingsStore.getState().toggleWorkbench()
    expect(useSettingsStore.getState().workbenchEnabled).toBe(true)
  })

  it('toggleWorkbench exits daily mode when opening the workbench', () => {
    useSettingsStore.setState({ workMode: 'daily', workbenchEnabled: false })
    useSettingsStore.getState().toggleWorkbench()
    expect(useSettingsStore.getState().workbenchEnabled).toBe(true)
    expect(useSettingsStore.getState().workMode).toBe('coding')
    expect(localStorage.getItem(WORK_MODE_KEY)).toBe('coding')
  })

  it('toggleLeftPanel flips leftPanelVisible', () => {
    useSettingsStore.setState({ leftPanelVisible: true })
    useSettingsStore.getState().toggleLeftPanel()
    expect(useSettingsStore.getState().leftPanelVisible).toBe(false)
  })

  it('toggleRightPanel flips rightPanelVisible', () => {
    useSettingsStore.setState({ rightPanelVisible: true })
    useSettingsStore.getState().toggleRightPanel()
    expect(useSettingsStore.getState().rightPanelVisible).toBe(false)
    expect(localStorage.getItem(RIGHT_PANEL_VISIBLE_KEY)).toBe('false')
  })

  it('toggles the collaboration evidence panel without changing work mode', () => {
    useSettingsStore.setState({ workMode: 'daily', collaborationPanelVisible: false })
    useSettingsStore.getState().toggleCollaborationPanel()
    expect(useSettingsStore.getState().collaborationPanelVisible).toBe(true)
    expect(useSettingsStore.getState().workMode).toBe('daily')
    expect(localStorage.getItem(COLLABORATION_PANEL_VISIBLE_KEY)).toBe('true')
  })

  it('toggleInspector flips inspectorCollapsed', () => {
    useSettingsStore.setState({ inspectorCollapsed: false })
    useSettingsStore.getState().toggleInspector()
    expect(useSettingsStore.getState().inspectorCollapsed).toBe(true)
  })

  it('toggleTerminal flips terminalVisible', () => {
    useSettingsStore.setState({ terminalVisible: false })
    useSettingsStore.getState().toggleTerminal()
    expect(useSettingsStore.getState().terminalVisible).toBe(true)
  })

  it('toggleZenMode flips zenMode', () => {
    useSettingsStore.setState({ zenMode: false })
    useSettingsStore.getState().toggleZenMode()
    expect(useSettingsStore.getState().zenMode).toBe(true)
  })
})

describe('settingsStore mobile', () => {
  it('setMobileSidebarOpen closes inspector', () => {
    useSettingsStore.setState({ mobileInspectorOpen: true })
    useSettingsStore.getState().setMobileSidebarOpen(true)
    expect(useSettingsStore.getState().mobileSidebarOpen).toBe(true)
    expect(useSettingsStore.getState().mobileInspectorOpen).toBe(false)
  })

  it('setMobileInspectorOpen closes sidebar', () => {
    useSettingsStore.setState({ mobileSidebarOpen: true })
    useSettingsStore.getState().setMobileInspectorOpen(true)
    expect(useSettingsStore.getState().mobileInspectorOpen).toBe(true)
    expect(useSettingsStore.getState().mobileSidebarOpen).toBe(false)
  })
})

describe('settingsStore sidebar', () => {
  it('setSidebarTab updates tab', () => {
    useSettingsStore.getState().setSidebarTab('workspace')
    expect(useSettingsStore.getState().sidebarTab).toBe('workspace')
  })

  it('openWorkbenchPanel explicitly opens the right inspector tab', () => {
    useSettingsStore.setState({ workMode: 'daily', workbenchEnabled: false, rightPanelVisible: false, sidebarTab: 'sessions' })
    useSettingsStore.getState().openWorkbenchPanel('diagnostics')
    expect(useSettingsStore.getState().workMode).toBe('coding')
    expect(useSettingsStore.getState().workbenchEnabled).toBe(true)
    expect(useSettingsStore.getState().rightPanelVisible).toBe(true)
    expect(useSettingsStore.getState().sidebarTab).toBe('diagnostics')
    expect(localStorage.getItem(RIGHT_PANEL_VISIBLE_KEY)).toBe('true')
  })
})

describe('settingsStore preferences', () => {
  it('setWorkMode daily stores the mode and hides coding panels', () => {
    useSettingsStore.setState({
      workMode: 'coding',
      workbenchEnabled: true,
      leftPanelVisible: true,
      rightPanelVisible: true,
      terminalVisible: true,
      mobileSidebarOpen: true,
      mobileInspectorOpen: true,
    })
    useSettingsStore.getState().setWorkMode('daily')
    expect(useSettingsStore.getState().workMode).toBe('daily')
    expect(useSettingsStore.getState().workbenchEnabled).toBe(false)
    expect(useSettingsStore.getState().leftPanelVisible).toBe(false)
    expect(useSettingsStore.getState().rightPanelVisible).toBe(false)
    expect(useSettingsStore.getState().terminalVisible).toBe(false)
    expect(useSettingsStore.getState().mobileSidebarOpen).toBe(false)
    expect(useSettingsStore.getState().mobileInspectorOpen).toBe(false)
    expect(localStorage.getItem(WORK_MODE_KEY)).toBe('daily')
  })

  it('setWorkMode coding restores the coding workbench shell', () => {
    localStorage.setItem(RIGHT_PANEL_LAYOUT_VERSION_KEY, RIGHT_PANEL_LAYOUT_VERSION)
    localStorage.setItem(RIGHT_PANEL_VISIBLE_KEY, 'true')
    useSettingsStore.setState({
      workMode: 'daily',
      workbenchEnabled: false,
      leftPanelVisible: false,
      rightPanelVisible: false,
      zenMode: true,
    })
    useSettingsStore.getState().setWorkMode('coding')
    expect(useSettingsStore.getState().workMode).toBe('coding')
    expect(useSettingsStore.getState().workbenchEnabled).toBe(true)
    expect(useSettingsStore.getState().leftPanelVisible).toBe(true)
    expect(useSettingsStore.getState().rightPanelVisible).toBe(true)
    expect(useSettingsStore.getState().zenMode).toBe(false)
    expect(localStorage.getItem(WORK_MODE_KEY)).toBe('coding')
  })

  it('toggleDesktopNotify flips value', () => {
    useSettingsStore.setState({ desktopNotify: true })
    useSettingsStore.getState().toggleDesktopNotify()
    expect(useSettingsStore.getState().desktopNotify).toBe(false)
  })

  it('toggleVerboseTools flips value', () => {
    useSettingsStore.setState({ verboseTools: true })
    useSettingsStore.getState().toggleVerboseTools()
    expect(useSettingsStore.getState().verboseTools).toBe(false)
  })
})
