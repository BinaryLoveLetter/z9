import { lazy, memo, type ReactNode, Suspense, useCallback, useEffect, useMemo, useState } from 'react'
import { useSettingsStore } from '../../store/settingsStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { useWorkspaceSave } from '../../hooks/useWorkspaceSave'
import { Code2, Terminal as TerminalIcon, Activity, GitBranch, Bug, FolderOpen, MoreHorizontal, Target, FileText, Brain, Plug, BookOpen, DollarSign, Key, Shield, Clock, Scissors, ClipboardList, Wrench, Search } from 'lucide-react'
import type { MonacoEditorProps } from '../editor/MonacoEditor'
import TabBar from '../editor/TabBar'
import { useTranslation } from '../../i18n'
import { formatShortcut, useShortcutConfig } from '../../utils/shortcuts'
import WorkflowSummary from './WorkflowSummary'

const CONTENT_TABS = ['workspace','changes','goal','snapshot','review','diagnostics','commands','events','agents','memory','extensions','mcp','chronicle','cost','snippets','transcript','automation','vault','environment','status']
const MonacoEditor = lazy(() => import('../editor/MonacoEditor'))
const WorkspaceTab = lazy(() => import('../inspector/WorkspaceTab'))
const ChangesTab = lazy(() => import('../inspector/ChangesTab'))
const GoalTab = lazy(() => import('../inspector/GoalTab'))
const SnapshotTab = lazy(() => import('../inspector/SnapshotTab'))
const DigestTab = lazy(() => import('../inspector/DigestTab'))
const HealthTab = lazy(() => import('../inspector/HealthTab'))
const CommandsTab = lazy(() => import('../inspector/CommandsTab'))
const EventsTab = lazy(() => import('../inspector/EventsTab'))
const AgentsTab = lazy(() => import('../inspector/AgentsTab'))
const MemoryTab = lazy(() => import('../inspector/MemoryTab'))
const ExtensionManagerTab = lazy(() => import('../inspector/ExtensionManagerTab'))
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
  const [activeTab, setActiveTab] = useState('changes')
  const [moreOpen, setMoreOpen] = useState(false)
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
  const commandShortcut = useMemo(() => formatShortcut(shortcuts.commandCenter), [shortcuts.commandCenter])
  const terminalPrompt = useMemo(
    () => t('shortcuts.openTerminalPanel').replace('{shortcut}', terminalShortcut),
    [terminalShortcut, t],
  )
  const openCommandCenter = useCallback(() => {
    document.dispatchEvent(new CustomEvent('alaric-open-command-center'))
  }, [])
  const openContextTabById = useCallback((tab: string) => {
    if (tab !== 'editor' && tab !== 'terminal' && !CONTENT_TABS.includes(tab)) return
    setMoreOpen(false)
    setActiveTab(tab)
  }, [])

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
    if (!moreOpen) return
    const close = () => setMoreOpen(false)
    document.addEventListener('mousedown', close)
    return () => document.removeEventListener('mousedown', close)
  }, [moreOpen])

  useEffect(() => {
    const openEditor = () => setActiveTab('editor')
    document.addEventListener('alaric-open-editor', openEditor)
    return () => document.removeEventListener('alaric-open-editor', openEditor)
  }, [])

  useEffect(() => {
    const openContextTab = (event: Event) => {
      const tab = (event as CustomEvent<{ tab?: string }>).detail?.tab || ''
      if (!CONTENT_TABS.includes(tab)) return
      openContextTabById(tab)
    }
    document.addEventListener('alaric-open-context-tab', openContextTab)
    return () => document.removeEventListener('alaric-open-context-tab', openContextTab)
  }, [openContextTabById])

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
                className="ui-card-muted ui-focus-ring flex max-w-[220px] flex-col items-center gap-2 px-4 py-4 text-xs leading-relaxed transition-colors hover:bg-[var(--bg3)]"
                style={{ color: 'var(--text2)' }}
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
          <button type="button" onClick={toggleTerminal} className="ui-card-muted ui-focus-ring px-4 py-2 text-xs transition-colors hover:bg-[var(--bg3)]" style={{ color: 'var(--text2)' }}>
            {terminalPrompt}
          </button>
        </div>
      )
      case 'workspace': return <LazyTabFrame><WorkspaceTab /></LazyTabFrame>
      case 'changes': return <LazyTabFrame><ChangesTab /></LazyTabFrame>
      case 'goal': return <LazyTabFrame><GoalTab /></LazyTabFrame>
      case 'snapshot': return <LazyTabFrame><SnapshotTab /></LazyTabFrame>
      case 'review': return <LazyTabFrame><DigestTab /></LazyTabFrame>
      case 'diagnostics': return <LazyTabFrame><HealthTab /></LazyTabFrame>
      case 'commands': return <LazyTabFrame><CommandsTab /></LazyTabFrame>
      case 'events': return <LazyTabFrame><EventsTab /></LazyTabFrame>
      case 'agents': return <LazyTabFrame><AgentsTab /></LazyTabFrame>
      case 'memory': return <LazyTabFrame><MemoryTab /></LazyTabFrame>
      case 'extensions': return <LazyTabFrame><ExtensionManagerTab /></LazyTabFrame>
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

  const primaryTabs = useMemo(() => [
    { id: 'editor', icon: Code2, label: t('context.files') },
    { id: 'changes', icon: GitBranch, label: t('context.changes') },
    { id: 'diagnostics', icon: Bug, label: t('context.validate') },
    { id: 'snapshot', icon: FileText, label: t('inspector.snapshot') },
  ], [t])

  const secondaryTabs = useMemo(() => [
    {
      title: t('context.moreCurrent'),
      items: [
        { id: 'workspace', icon: FolderOpen, label: t('sidebar.fileBrowser') },
        { id: 'goal', icon: Target, label: t('inspector.goal') },
        { id: 'review', icon: FileText, label: t('inspector.review') },
        { id: 'events', icon: Activity, label: t('inspector.events') },
        { id: 'terminal', icon: TerminalIcon, label: t('context.terminal') },
        { id: 'transcript', icon: ClipboardList, label: t('sidebar.transcript') },
      ],
    },
    {
      title: t('context.moreCapabilities'),
      items: [
        { id: 'commands', icon: TerminalIcon, label: t('inspector.commands') },
        { id: 'agents', icon: Activity, label: t('inspector.agents') },
        { id: 'extensions', icon: Wrench, label: t('inspector.extensions') },
        { id: 'mcp', icon: Plug, label: t('inspector.mcp') },
        { id: 'snippets', icon: Scissors, label: t('inspector.snippets') },
      ],
    },
    {
      title: t('context.moreMaintenance'),
      items: [
        { id: 'memory', icon: Brain, label: t('inspector.memory') },
        { id: 'chronicle', icon: BookOpen, label: t('inspector.chronicle') },
        { id: 'cost', icon: DollarSign, label: t('inspector.cost') },
        { id: 'automation', icon: Clock, label: t('sidebar.automation') },
        { id: 'vault', icon: Key, label: t('sidebar.vault') },
        { id: 'environment', icon: Shield, label: t('sidebar.environment') },
        { id: 'status', icon: Activity, label: t('sidebar.status') },
      ],
    },
  ], [t])
  const secondaryTabItems = useMemo(() => secondaryTabs.flatMap((group) => group.items), [secondaryTabs])

  const moreActive = useMemo(() => secondaryTabItems.some((tab) => tab.id === activeTab), [activeTab, secondaryTabItems])
  const activeContextLabel = useMemo(
    () => rightContextActiveLabel(activeTab, primaryTabs, secondaryTabItems, t('context.editor')),
    [activeTab, primaryTabs, secondaryTabItems, t],
  )

  return (
    <aside
      className={`${isMobile ? `mobile-panel right ${mobileInspectorOpen ? 'open' : ''}` : 'w-[336px]'} shrink-0 border-l flex flex-col`}
      style={{
        background: 'var(--bg2)',
        borderColor: 'var(--border)',
        width: isMobile ? 'min(94vw, 380px)' : undefined,
        maxWidth: isMobile ? '94vw' : undefined,
      }}
    >
      <div className="flex min-h-9 items-center justify-between border-b shrink-0 px-1.5" style={{ borderColor: 'var(--border)' }}>
        <div className="flex min-w-0 items-center overflow-x-auto" role="tablist" aria-label={t('context.moreCurrent')}>
          {primaryTabs.map(({ id, icon: Icon, label }) => (
            <button key={id} type="button" role="tab" aria-selected={activeTab === id} onClick={() => openContextTabById(id)}
              className="ui-focus-ring flex min-h-8 shrink-0 items-center gap-1 rounded-t-md border-b-2 px-2 py-1.5 text-xs whitespace-nowrap transition-colors hover:bg-[var(--bg3)]"
              style={{ color: activeTab === id ? 'var(--accent)' : 'var(--text2)', borderBottomColor: activeTab === id ? 'var(--accent)' : 'transparent' }}>
              <Icon size={12} />{label}
            </button>
          ))}
        </div>
        <div className="min-w-0 flex-1" />
        <div className="relative shrink-0">
          <button
            type="button"
            onMouseDown={(event) => event.stopPropagation()}
            onClick={() => setMoreOpen((value) => !value)}
            aria-expanded={moreOpen}
            aria-haspopup="menu"
            className="ui-focus-ring flex h-8 items-center gap-1 rounded-md px-2 text-xs transition-colors hover:bg-[var(--bg3)]"
            style={{ color: moreActive ? 'var(--accent)' : 'var(--text2)' }}
            title={`${t('context.more')} · ${activeContextLabel}`}
          >
            <MoreHorizontal size={13} />
            <span className="hidden sm:inline">{t('context.more')}</span>
          </button>
          {moreOpen && (
            <div
              role="menu"
              className="absolute right-0 top-full z-50 mt-1 grid w-48 grid-cols-1 rounded-lg border p-1 shadow-lg"
              style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}
              onMouseDown={(event) => event.stopPropagation()}
            >
              {secondaryTabs.map((group) => (
                <div key={group.title} className="py-0.5">
                  <div className="px-2 pb-1 pt-1.5 text-[10px] font-medium uppercase tracking-wide" style={{ color: 'var(--text2)' }}>
                    {group.title}
                  </div>
                  {group.items.map(({ id, icon: Icon, label }) => (
                    <button
                      key={id}
                      type="button"
                      role="menuitem"
                      onClick={() => openContextTabById(id)}
                      className="ui-focus-ring flex min-h-8 w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-xs transition-colors hover:bg-[var(--bg3)]"
                      style={{ color: activeTab === id ? 'var(--accent)' : 'var(--text)' }}
                    >
                      <Icon size={12} />
                      <span className="truncate">{label}</span>
                    </button>
                  ))}
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
      <WorkflowSummary activeTab={activeTab} onOpenTab={openContextTabById} />
      <RightContextQuickRail
        activeTab={activeTab}
        commandShortcut={commandShortcut}
        terminalShortcut={terminalShortcut}
        onOpenCommandCenter={openCommandCenter}
        onOpenTab={openContextTabById}
        onToggleTerminal={toggleTerminal}
        t={t}
      />
      <div className="flex-1 overflow-y-auto flex flex-col min-h-0">{renderContent(activeTab)}</div>
    </aside>
  )
}

export function rightContextActiveLabel(
  activeTab: string,
  primaryTabs: Array<{ id: string; label: string }>,
  secondaryTabs: Array<{ id: string; label: string }>,
  editorFallback: string,
) {
  return primaryTabs.find((tab) => tab.id === activeTab)?.label ||
    secondaryTabs.find((tab) => tab.id === activeTab)?.label ||
    editorFallback
}

export type RightContextQuickActionId = 'command' | 'terminal' | 'changes' | 'diagnostics'

export function rightContextQuickActionActive(actionId: RightContextQuickActionId, activeTab: string) {
  return (actionId === 'changes' || actionId === 'diagnostics') && activeTab === actionId
}

export function rightContextQuickActionTitle(label: string, shortcut = '') {
  return shortcut ? `${label} · ${shortcut}` : label
}

const RightContextQuickRail = memo(function RightContextQuickRail({
  activeTab,
  commandShortcut,
  terminalShortcut,
  onOpenCommandCenter,
  onOpenTab,
  onToggleTerminal,
  t,
}: {
  activeTab: string
  commandShortcut: string
  terminalShortcut: string
  onOpenCommandCenter: () => void
  onOpenTab: (tab: string) => void
  onToggleTerminal: () => void
  t: ReturnType<typeof useTranslation>['t']
}) {
  const actions = useMemo(() => [
    {
      id: 'command' as const,
      icon: Search,
      label: t('context.commands'),
      detail: commandShortcut,
      onClick: onOpenCommandCenter,
    },
    {
      id: 'terminal' as const,
      icon: TerminalIcon,
      label: t('context.terminal'),
      detail: terminalShortcut,
      onClick: onToggleTerminal,
    },
    {
      id: 'changes' as const,
      icon: GitBranch,
      label: t('context.changes'),
      detail: t('cmd.kind.panel'),
      onClick: () => onOpenTab('changes'),
    },
    {
      id: 'diagnostics' as const,
      icon: Bug,
      label: t('context.validate'),
      detail: t('cmd.kind.panel'),
      onClick: () => onOpenTab('diagnostics'),
    },
  ], [commandShortcut, onOpenCommandCenter, onOpenTab, onToggleTerminal, t, terminalShortcut])

  return (
    <div className="grid grid-cols-4 gap-1.5 border-b px-2 py-1.5" style={{ borderColor: 'var(--border)', background: 'var(--bg2)' }} aria-label={t('context.quickActions')}>
      {actions.map(({ id, icon: Icon, label, detail, onClick }) => {
        const active = rightContextQuickActionActive(id, activeTab)
        const title = rightContextQuickActionTitle(label, detail)
        return (
          <button
            key={id}
            type="button"
            onClick={onClick}
            title={title}
            aria-label={title}
            className="ui-focus-ring flex min-h-10 min-w-0 flex-col items-center justify-center gap-0.5 rounded-md border px-1.5 py-1 text-center transition-[background-color,border-color,color,transform] hover:bg-[var(--bg3)] active:scale-[0.98]"
            style={{
              background: active ? 'var(--bg3)' : 'var(--bg)',
              borderColor: active ? 'var(--accent)' : 'var(--border)',
              color: active ? 'var(--accent)' : 'var(--text)',
            }}
          >
            <span className="flex min-w-0 items-center gap-1">
              <Icon size={12} className="shrink-0" />
              <span className="truncate text-[11px] font-medium">{label}</span>
            </span>
            <span className="max-w-full truncate font-mono text-[10px]" style={{ color: active ? 'var(--accent)' : 'var(--text2)' }}>
              {detail}
            </span>
          </button>
        )
      })}
    </div>
  )
})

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
