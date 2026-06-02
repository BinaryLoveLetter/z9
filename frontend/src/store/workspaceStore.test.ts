import { describe, it, expect, beforeEach } from 'vitest'
import { useWorkspaceStore } from './workspaceStore'

beforeEach(() => {
  useWorkspaceStore.setState({
    tree: [],
    selectedFile: null,
    fileContent: null,
    openTabs: {},
    activeTab: null,
    diagnostics: [],
  })
})

describe('workspaceStore tree', () => {
  it('setTree updates tree', () => {
    const tree = [{ name: 'src', path: 'src', isDir: true }]
    useWorkspaceStore.getState().setTree(tree)
    expect(useWorkspaceStore.getState().tree).toEqual(tree)
  })

  it('selectFile updates selectedFile and fileContent', () => {
    useWorkspaceStore.getState().selectFile('src/main.go', 'package main')
    expect(useWorkspaceStore.getState().selectedFile).toBe('src/main.go')
    expect(useWorkspaceStore.getState().fileContent).toBe('package main')
  })
})

describe('workspaceStore tabs', () => {
  it('openTab creates tab and sets active', () => {
    useWorkspaceStore.getState().openTab('main.go', 'content', 'go')
    const tabs = useWorkspaceStore.getState().openTabs
    expect(tabs['main.go']).toBeTruthy()
    expect(tabs['main.go'].content).toBe('content')
    expect(tabs['main.go'].lang).toBe('go')
    expect(tabs['main.go'].saved).toBe(true)
    expect(useWorkspaceStore.getState().activeTab).toBe('main.go')
  })

  it('openTab preserves hash', () => {
    useWorkspaceStore.getState().openTab('main.go', 'content', 'go', 'abc123')
    expect(useWorkspaceStore.getState().openTabs['main.go'].hash).toBe('abc123')
  })

  it('openTab preserves workspace file metadata', () => {
    useWorkspaceStore.getState().openTab('large.txt', 'preview', 'plaintext', 'abc123', {
      size: 200000,
      lineCount: 5000,
      truncated: true,
      canEdit: false,
      editBlockedReason: 'too large',
    })
    expect(useWorkspaceStore.getState().openTabs['large.txt'].metadata).toEqual({
      size: 200000,
      lineCount: 5000,
      truncated: true,
      canEdit: false,
      editBlockedReason: 'too large',
    })
  })

  it('closeTab removes tab', () => {
    useWorkspaceStore.getState().openTab('a.go', 'a', 'go')
    useWorkspaceStore.getState().openTab('b.go', 'b', 'go')
    useWorkspaceStore.getState().closeTab('a.go')
    expect(useWorkspaceStore.getState().openTabs['a.go']).toBeUndefined()
    expect(useWorkspaceStore.getState().openTabs['b.go']).toBeTruthy()
  })

  it('closeTab active tab switches to next', () => {
    useWorkspaceStore.getState().openTab('a.go', 'a', 'go')
    useWorkspaceStore.getState().openTab('b.go', 'b', 'go')
    useWorkspaceStore.getState().closeTab('b.go')
    expect(useWorkspaceStore.getState().activeTab).toBe('a.go')
  })

  it('closeTab last tab sets activeTab to null', () => {
    useWorkspaceStore.getState().openTab('a.go', 'a', 'go')
    useWorkspaceStore.getState().closeTab('a.go')
    expect(useWorkspaceStore.getState().activeTab).toBeNull()
  })

  it('activateTab changes active tab', () => {
    useWorkspaceStore.getState().openTab('a.go', 'a', 'go')
    useWorkspaceStore.getState().openTab('b.go', 'b', 'go')
    useWorkspaceStore.getState().activateTab('a.go')
    expect(useWorkspaceStore.getState().activeTab).toBe('a.go')
  })

  it('updateTabContent updates content and marks unsaved', () => {
    useWorkspaceStore.getState().openTab('a.go', 'old', 'go')
    useWorkspaceStore.getState().updateTabContent('a.go', 'new')
    const tab = useWorkspaceStore.getState().openTabs['a.go']
    expect(tab.content).toBe('new')
    expect(tab.saved).toBe(false)
  })

  it('updateTabContent does nothing for non-existent tab', () => {
    useWorkspaceStore.getState().updateTabContent('missing', 'new')
    expect(useWorkspaceStore.getState().openTabs['missing']).toBeUndefined()
  })

  it('markTabSaved sets saved to true', () => {
    useWorkspaceStore.getState().openTab('a.go', 'content', 'go')
    useWorkspaceStore.getState().updateTabContent('a.go', 'modified')
    expect(useWorkspaceStore.getState().openTabs['a.go'].saved).toBe(false)
    useWorkspaceStore.getState().markTabSaved('a.go')
    expect(useWorkspaceStore.getState().openTabs['a.go'].saved).toBe(true)
  })

  it('markTabSaved does nothing for non-existent tab', () => {
    useWorkspaceStore.getState().markTabSaved('missing')
    // no error
  })
})

describe('workspaceStore diagnostics', () => {
  it('setDiagnostics updates diagnostics', () => {
    const diags = [
      { line: 10, column: 5, message: 'undefined var', severity: 'error' as const },
      { line: 20, column: 1, message: 'unused import', severity: 'warning' as const },
    ]
    useWorkspaceStore.getState().setDiagnostics(diags)
    expect(useWorkspaceStore.getState().diagnostics).toHaveLength(2)
    expect(useWorkspaceStore.getState().diagnostics[0].severity).toBe('error')
  })

  it('setDiagnostics with empty clears', () => {
    useWorkspaceStore.getState().setDiagnostics([{ line: 1, column: 1, message: 'err', severity: 'error' }])
    useWorkspaceStore.getState().setDiagnostics([])
    expect(useWorkspaceStore.getState().diagnostics).toHaveLength(0)
  })
})
