import { lazy, memo, Suspense, useCallback, useEffect, useMemo, useState } from 'react'
import { useSettingsStore } from '../../store/settingsStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { useWorkspaceSave } from '../../hooks/useWorkspaceSave'
import { Code2, Terminal as TerminalIcon, Activity, GitBranch, Bug, Bot } from 'lucide-react'
import WorkspaceTab from '../inspector/WorkspaceTab'
import ChangesTab from '../inspector/ChangesTab'
import GoalTab from '../inspector/GoalTab'
import DigestTab from '../inspector/DigestTab'
import HealthTab from '../inspector/HealthTab'
import CommandsTab from '../inspector/CommandsTab'
import EventsTab from '../inspector/EventsTab'
import AgentsTab from '../inspector/AgentsTab'
import MemoryTab from '../inspector/MemoryTab'
import MCPTab from '../inspector/MCPTab'
import ChronicleTab from '../inspector/ChronicleTab'
import CostTab from '../inspector/CostTab'
import SnippetsTab from '../inspector/SnippetsTab'
import RuntimeTab from '../inspector/RuntimeTab'
import TranscriptTab from '../inspector/TranscriptTab'
import AutomationTab from '../inspector/AutomationTab'
import VaultTab from '../inspector/VaultTab'
import EnvironmentTab from '../inspector/EnvironmentTab'
import type { MonacoEditorProps } from '../editor/MonacoEditor'
import TabBar from '../editor/TabBar'
import { useTranslation } from '../../i18n'
import { formatShortcut, useShortcutConfig } from '../../utils/shortcuts'

const CONTENT_TABS = ['workspace','changes','goal','review','diagnostics','commands','events','agents','memory','mcp','chronicle','cost','snippets','transcript','automation','vault','environment','status']
const MonacoEditor = lazy(() => import('../editor/MonacoEditor'))

function RightContext() {
  const { t } = useTranslation()
  const shortcuts = useShortcutConfig()
  const [activeTab, setActiveTab] = useState('editor')
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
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
            <div className="flex-1 flex items-center justify-center text-xs" style={{ color: 'var(--text2)' }}>{t('context.openFilePrompt')}</div>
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
      case 'workspace': return <WorkspaceTab />
      case 'changes': return <ChangesTab />
      case 'goal': return <GoalTab />
      case 'review': return <DigestTab />
      case 'diagnostics': return <HealthTab />
      case 'commands': return <CommandsTab />
      case 'events': return <EventsTab />
      case 'agents': return <AgentsTab />
      case 'memory': return <MemoryTab />
      case 'mcp': return <MCPTab />
      case 'chronicle': return <ChronicleTab />
      case 'cost': return <CostTab />
      case 'snippets': return <SnippetsTab />
      case 'transcript': return <TranscriptTab />
      case 'automation': return <AutomationTab />
      case 'vault': return <VaultTab />
      case 'environment': return <EnvironmentTab />
      case 'status': return <RuntimeTab />
      default: return <div className="p-4 text-xs" style={{ color: 'var(--text2)' }}>{t('context.selectFeature')}</div>
    }
  }, [activeWorkspaceTab, diagnostics, doSend, handleEditorChange, hasOpenTabs, saveFile, terminalPrompt, t, toggleTerminal, wsActiveTab])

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
    <aside className="w-[288px] shrink-0 border-l flex flex-col" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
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
      <Suspense fallback={<EditorLoadingFallback height={props.height} />}>
        <MonacoEditor {...props} />
      </Suspense>
    </div>
  )
})

function EditorLoadingFallback({ height }: { height?: string }) {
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
      value="Loading editor"
    />
  )
}

export default memo(RightContext)
