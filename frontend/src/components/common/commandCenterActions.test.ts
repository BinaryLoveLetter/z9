import { beforeEach, describe, expect, it } from 'vitest'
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
})
