import { beforeEach, describe, expect, it, vi } from 'vitest'
import { insertSlashCommand, openWorkbenchTab } from './commandCenterActions'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'

if (typeof globalThis.document === 'undefined') {
  (globalThis as Record<string, unknown>).document = {
    dispatchEvent: () => true,
    documentElement: { className: '' },
  }
}

beforeEach(() => {
  useChatStore.setState({ input: '' })
  useSettingsStore.setState({
    workbenchEnabled: false,
    rightPanelVisible: false,
    sidebarTab: 'sessions',
    isMobile: false,
    mobileInspectorOpen: false,
    mobileSidebarOpen: false,
  })
})

describe('commandCenterActions', () => {
  it('inserts a slash command into the composer', () => {
    insertSlashCommand('status')
    expect(useChatStore.getState().input).toBe('/status')
  })

  it('opens a workbench tab without running a task', () => {
    openWorkbenchTab('diagnostics')
    const state = useSettingsStore.getState()
    expect(state.workbenchEnabled).toBe(true)
    expect(state.rightPanelVisible).toBe(true)
    expect(state.sidebarTab).toBe('diagnostics')
  })

  it('opens the mobile inspector when a panel command runs on mobile', () => {
    const spy = vi.spyOn(document, 'dispatchEvent')
    useSettingsStore.setState({ isMobile: true, mobileSidebarOpen: true })
    openWorkbenchTab('changes')
    const state = useSettingsStore.getState()
    expect(state.sidebarTab).toBe('changes')
    expect(state.mobileInspectorOpen).toBe(true)
    expect(state.mobileSidebarOpen).toBe(false)
    expect(spy).toHaveBeenCalledWith(expect.objectContaining({ type: 'alaric-open-context-tab' }))
    spy.mockRestore()
  })
})
