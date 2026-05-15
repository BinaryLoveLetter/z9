import { useState, useEffect, useCallback } from 'react'
import { useSettingsStore } from '../../store/settingsStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { api } from '../../services/api'
import { Code2, Terminal as TerminalIcon, Activity } from 'lucide-react'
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
import MonacoEditor from '../editor/MonacoEditor'
import TabBar from '../editor/TabBar'

export default function RightContext() {
  const [activeTab, setActiveTab] = useState('editor')
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
  const { openTabs, activeTab: wsActiveTab, diagnostics, updateTabContent, markTabSaved, setDiagnostics } = useWorkspaceStore()
  const toggleTerminal = useSettingsStore((s) => s.toggleTerminal)
  const hasOpenTabs = Object.keys(openTabs).length > 0

  // When left tree clicks a feature, open it here
  useEffect(() => {
    const contentTabs = ['workspace','changes','goal','review','diagnostics','commands','events','agents','memory','mcp','chronicle','cost','snippets','transcript','status']
    if (contentTabs.includes(sidebarTab)) setActiveTab(sidebarTab)
  }, [sidebarTab])

  const doSend = () => document.dispatchEvent(new CustomEvent('alaric-send-message'))
  const saveFile = useCallback(async () => {
    const state = useWorkspaceStore.getState()
    if (!state.activeTab || !state.openTabs[state.activeTab]) return
    try {
      await api.post('/workspace/save', { path: state.activeTab, content: state.openTabs[state.activeTab].content })
      state.markTabSaved(state.activeTab)
    } catch {}
  }, [])

  const renderContent = (tab: string) => {
    switch (tab) {
      case 'editor': return (
        <div className="flex-1 flex flex-col min-h-0">
          <TabBar />
          {hasOpenTabs && wsActiveTab ? (
            <div className="flex-1"><MonacoEditor value={openTabs[wsActiveTab]?.content || ''} filename={wsActiveTab} height="100%" onChange={(c) => updateTabContent(wsActiveTab!, c)} onSend={doSend} onSave={saveFile} diagnostics={diagnostics} /></div>
          ) : (
            <div className="flex-1 flex items-center justify-center text-xs" style={{ color: 'var(--text2)' }}>在左侧「文件浏览」中打开文件</div>
          )}
        </div>
      )
      case 'terminal': return (
        <div className="flex-1 flex items-center justify-center">
          <button onClick={toggleTerminal} className="px-4 py-2 rounded text-xs" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>打开终端面板 (Ctrl+J)</button>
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
      case 'status': return <RuntimeTab />
      default: return <div className="p-4 text-xs" style={{ color: 'var(--text2)' }}>选择功能</div>
    }
  }

  const tabs = [
    { id: 'editor', icon: Code2, label: '编辑器' },
    { id: 'terminal', icon: TerminalIcon, label: '终端' },
  ]
  const contentTabs = ['workspace','changes','goal','review','diagnostics','commands','events','agents','memory','mcp','chronicle','cost','snippets','transcript','status']
  if (contentTabs.includes(activeTab) && !tabs.find(t => t.id === activeTab)) {
    tabs.push({ id: activeTab, icon: Activity, label: activeTab })
  }

  return (
    <aside className="w-[340px] shrink-0 border-l flex flex-col" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <div className="flex items-center border-b shrink-0 overflow-x-auto" style={{ borderColor: 'var(--border)' }}>
        {tabs.map(({ id, icon: Icon, label }) => (
          <button key={id} onClick={() => setActiveTab(id)}
            className="flex items-center gap-1 px-3 py-2 text-xs whitespace-nowrap transition-colors border-b-2 shrink-0"
            style={{ color: activeTab === id ? 'var(--accent)' : 'var(--text2)', borderBottomColor: activeTab === id ? 'var(--accent)' : 'transparent' }}>
            <Icon size={12} />{label}
          </button>
        ))}
      </div>
      <div className="flex-1 overflow-y-auto flex flex-col min-h-0">{renderContent(activeTab)}</div>
    </aside>
  )
}
