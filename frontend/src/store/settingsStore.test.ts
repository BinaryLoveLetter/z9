import { describe, it, expect, beforeEach } from 'vitest'
import { useSettingsStore } from './settingsStore'

// Polyfill browser globals for Node test environment
if (typeof globalThis.document === 'undefined') {
  (globalThis as Record<string, unknown>).document = { documentElement: { className: '' } }
}

beforeEach(() => {
  // Reset to defaults
  useSettingsStore.setState({
    theme: 'dark',
    zenMode: false,
    workbenchEnabled: true,
    leftPanelVisible: true,
    rightPanelVisible: true,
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
  it('toggleWorkbench flips workbenchEnabled', () => {
    useSettingsStore.setState({ workbenchEnabled: true })
    useSettingsStore.getState().toggleWorkbench()
    expect(useSettingsStore.getState().workbenchEnabled).toBe(false)
    useSettingsStore.getState().toggleWorkbench()
    expect(useSettingsStore.getState().workbenchEnabled).toBe(true)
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
})

describe('settingsStore preferences', () => {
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
