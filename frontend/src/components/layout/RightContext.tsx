import { lazy, memo, type ReactNode, Suspense, useCallback, useEffect, useMemo, useState } from 'react'
import { useSettingsStore } from '../../store/settingsStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { useWorkspaceSave } from '../../hooks/useWorkspaceSave'
import { Code2, Terminal as TerminalIcon, Activity, GitBranch, Bug, Bot, FolderOpen } from 'lucide-react'
import type { MonacoEditorProps } from '../editor/MonacoEditor'
import TabBar from '../editor/TabBar'
import { useTranslation } from '../../i18n'
import { formatShortcut, useShortcutConfig } from '../../utils/shortcuts'

const CONTENT_TABS = ['workspace','changes','goal','review','diagnostics','commands','events','agents','memory','mcp','chronicle','cost','snippets','transcript','automation','vault','environment','status']
const MonacoEditor = lazy(() => import('../editor/MonacoEditor'))
const WorkspaceTab = lazy(() => import('../inspector/WorkspaceTab'))
const ChangesTab = lazy(() => import('../inspector/ChangesTab'))
const GoalTab = lazy(() => import('../inspector/GoalTab'))
const DigestTab = lazy(() => import('../inspector/DigestTab'))
const HealthTab = lazy(() => import('../inspector/HealthTab'))
const CommandsTab = lazy(() => import('../inspector/CommandsTab'))
const EventsTab = lazy(() => import('../inspector/EventsTab'))
const AgentsTab = lazy(() => import('../inspector/AgentsTab'))
const MemoryTab = lazy(() => import('../inspector/MemoryTab'))
const MCPTab = lazy(() => import('../inspector/MCPTab'))
const ChronicleTab = lazy(() => import('../inspector/ChronicleTab'))
const CostTab = lazy(() => import('../inspector/CostTab'))
const SnippetsTab = lazy(() => import('../inspector/SnippetsTab'))
const RuntimeTab = lazy(() => import('../inspector/RuntimeTab'))
const TranscriptTab = lazy(() => import('../inspector/TranscriptTab'))
const AutomationTab = lazy(() => import('../inspector/AutomationTab'))
const VaultTab = lazy(() => import('../inspector/VaultTab'))
const EnvironmentTab = lazy(() => import('../inspector/EnvironmentTab'))

function RightContext() {
  const { t } = useTranslation()
  const shortcuts = useShortcutConfig()
  const [activeTab, setActiveTab] = useState('editor')
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
  const setSidebarTab = useSettingsStore((s) => s.setSidebarTab)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const mobileInspectorOpen = useSettingsStore((s) => s.mobileInspectorOpen)
  const openTabs = useWorkspaceStore((s) => s.openTabs)
  const wsActiveTab = useWorkspaceStore((s) => s.activeTab)
  const diagnostics = useWorkspaceStore((s) => s.diagnostics)
  const updateTabContent = useWorkspaceStore((s) => s.updateTabContent)
  const toggleTerminal = useSettingsStore((s) => s.toggleTerminal)
  const hasOpenTabs = useMemo(() => Object.keys(openTabs).length > 0, [openTabs])
  const activeWorkspaceTab = useMemo(() => wsActiveTab ? openTabs[wsActiveTab] : undefined, [openTabs, wsActiveTab])
  const terminalShortcut = useMemo(() => formatShortcut(shortcuts.toggleTerminal), [shortcuts.toggleTerminal])
  const terminalPrompt = useMemo(
    () => t('shortcuts.openTerminalPanel').replace('{shortcut}', terminalShortcut),
    [terminalShortcut, t],
  )

  useEffect(() => {
    void import('../inspector/WorkspaceTab')
      .then((module) => module.preloadWorkspaceTree())
      .catch(() => {})
    const preloadEventsTab = () => {
      void import('../inspector/EventsTab')
    }
    if ('requestIdleCallback' in window) {
      const idleId = window.requestIdleCallback(preloadEventsTab, { timeout: 1200 })
      return () => window.cancelIdleCallback(idleId)
    }
    const timer = globalThis.setTimeout(preloadEventsTab, 250)
    return () => globalThis.clearTimeout(timer)
  }, [])

  useEffect(() => {
    if (!CONTENT_TABS.includes(sidebarTab)) return
    const timer = setTimeout(() => setActiveTab(sidebarTab), 0)
    return () => clearTimeout(timer)
  }, [sidebarTab])

  useEffect(() => {
    const openEditor = () => setActiveTab('editor')
    document.addEventListener('alaric-open-editor', openEditor)
    return () => document.removeEventListener('alaric-open-editor', openEditor)
  }, [])

  const doSend = useCallback(() => document.dispatchEvent(new CustomEvent('alaric-send-message')), [])
  const saveFile = useWorkspaceSave()
  const handleEditorChange = useCallback((content: string) => {
    if (wsActiveTab) updateTabContent(wsActiveTab, content)
  }, [updateTabContent, wsActiveTab])

  const renderContent = useCallback((tab: string) => {
    switch (tab) {
      case 'editor': return (
        <div className="flex-1 flex flex-col min-h-0">
          <TabBar />
          {hasOpenTabs && wsActiveTab ? (
            <LazyEditorFrame value={activeWorkspaceTab?.content || ''} filename={wsActiveTab} height="100%" onChange={handleEditorChange} onSend={doSend} onSave={saveFile} diagnostics={diagnostics} metadata={activeWorkspaceTab?.metadata} />
          ) : (
            <div className="flex-1 flex items-center justify-center px-6 text-center">
              <button
                type="button"
                onClick={() => setSidebarTab('workspace')}
                className="flex max-w-[220px] flex-col items-center gap-2 rounded-lg border px-4 py-4 text-xs transition-colors hover:bg-[var(--bg3)]"
                style={{ color: 'var(--text2)', borderColor: 'var(--border)' }}
              >
                <FolderOpen size={18} style={{ color: 'var(--accent)' }} />
                <span>{t('context.openFilePrompt')}</span>
              </button>
            </div>
          )}
        </div>
      )
      case 'terminal': return (
        <div className="flex-1 flex items-center justify-center">
          <button onClick={toggleTerminal} className="px-4 py-2 rounded text-xs" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
            {terminalPrompt}
          </button>
        </div>
      )
      case 'workspace': return <LazyTabFrame><WorkspaceTab /></LazyTabFrame>
      case 'changes': return <LazyTabFrame><ChangesTab /></LazyTabFrame>
      case 'goal': return <LazyTabFrame><GoalTab /></LazyTabFrame>
      case 'review': return <LazyTabFrame><DigestTab /></LazyTabFrame>
      case 'diagnostics': return <LazyTabFrame><HealthTab /></LazyTabFrame>
      case 'commands': return <LazyTabFrame><CommandsTab /></LazyTabFrame>
      case 'events': return <LazyTabFrame><EventsTab /></LazyTabFrame>
      case 'agents': return <LazyTabFrame><AgentsTab /></LazyTabFrame>
      case 'memory': return <LazyTabFrame><MemoryTab /></LazyTabFrame>
      case 'mcp': return <LazyTabFrame><MCPTab /></LazyTabFrame>
      case 'chronicle': return <LazyTabFrame><ChronicleTab /></LazyTabFrame>
      case 'cost': return <LazyTabFrame><CostTab /></LazyTabFrame>
      case 'snippets': return <LazyTabFrame><SnippetsTab /></LazyTabFrame>
      case 'transcript': return <LazyTabFrame><TranscriptTab /></LazyTabFrame>
      case 'automation': return <LazyTabFrame><AutomationTab /></LazyTabFrame>
      case 'vault': return <LazyTabFrame><VaultTab /></LazyTabFrame>
      case 'environment': return <LazyTabFrame><EnvironmentTab /></LazyTabFrame>
      case 'status': return <LazyTabFrame><RuntimeTab /></LazyTabFrame>
      default: return <div className="p-4 text-xs" style={{ color: 'var(--text2)' }}>{t('context.selectFeature')}</div>
    }
  }, [activeWorkspaceTab, diagnostics, doSend, handleEditorChange, hasOpenTabs, saveFile, setSidebarTab, terminalPrompt, t, toggleTerminal, wsActiveTab])

  const tabs = useMemo(() => {
    const visibleTabs = [
      { id: 'agents', icon: Bot, label: t('context.activity') },
      { id: 'editor', icon: Code2, label: t('context.files') },
      { id: 'terminal', icon: TerminalIcon, label: t('context.commands') },
      { id: 'changes', icon: GitBranch, label: t('context.changes') },
      { id: 'diagnostics', icon: Bug, label: t('context.validate') },
    ]
    if (CONTENT_TABS.includes(activeTab) && !visibleTabs.find((tab) => tab.id === activeTab)) {
      visibleTabs.push({ id: activeTab, icon: Activity, label: activeTab })
    }
    return visibleTabs
  }, [activeTab, t])

  return (
    <aside
      className={`${isMobile ? `mobile-panel right ${mobileInspectorOpen ? 'open' : ''}` : 'w-[288px]'} shrink-0 border-l flex flex-col`}
      style={{
        background: 'var(--bg2)',
        borderColor: 'var(--border)',
        width: isMobile ? '340px' : undefined,
        maxWidth: isMobile ? '88vw' : undefined,
      }}
    >
      <div className="flex items-center border-b shrink-0 overflow-x-auto" style={{ borderColor: 'var(--border)' }}>
        {tabs.map(({ id, icon: Icon, label }) => (
          <button key={id} onClick={() => setActiveTab(id)}
            className="flex items-center gap-1 px-2.5 py-1.5 text-xs whitespace-nowrap transition-colors border-b-2 shrink-0"
            style={{ color: activeTab === id ? 'var(--accent)' : 'var(--text2)', borderBottomColor: activeTab === id ? 'var(--accent)' : 'transparent' }}>
            <Icon size={12} />{label}
          </button>
        ))}
      </div>
      <div className="flex-1 overflow-y-auto flex flex-col min-h-0">{renderContent(activeTab)}</div>
    </aside>
  )
}

const LazyEditorFrame = memo(function LazyEditorFrame(props: MonacoEditorProps) {
  return (
    <div className="flex-1">
      <Suspense fallback={<EditorLoadingFallback height={props.height} value={props.value} />}>
        <MonacoEditor {...props} />
      </Suspense>
    </div>
  )
})

const LazyTabFrame = memo(function LazyTabFrame({ children }: { children: ReactNode }) {
  return (
    <Suspense fallback={<TabLoadingFallback />}>
      {children}
    </Suspense>
  )
})

function TabLoadingFallback() {
  return (
    <div className="p-3 space-y-2">
      <div className="h-3 w-24 rounded" style={{ background: 'var(--bg3)' }} />
      <div className="h-16 rounded" style={{ background: 'var(--bg)' }} />
      <div className="h-10 rounded" style={{ background: 'var(--bg)' }} />
    </div>
  )
}

function EditorLoadingFallback({ height, value }: { height?: string; value: string }) {
  return (
    <textarea
      readOnly
      className="w-full resize-none p-3 text-xs font-mono outline-none rounded"
      style={{
        height: height || '100%',
        background: 'var(--bg)',
        color: 'var(--text2)',
        border: '1px solid var(--border)',
        borderRadius: 'var(--radius)',
        fontFamily: 'var(--font-mono), Consolas, Courier New, monospace',
        lineHeight: 1.6,
      }}
      value={value}
    />
  )
}

export default memo(RightContext)
