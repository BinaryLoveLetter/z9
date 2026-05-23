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
import TaskFlowTab from '../inspector/TaskFlowTab'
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
import MonacoEditor from '../editor/MonacoEditor'
import TabBar from '../editor/TabBar'

export default function RightContext() {
  const [activeTab, setActiveTab] = useState('editor')
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
  const { openTabs, activeTab: wsActiveTab, diagnostics, updateTabContent } = useWorkspaceStore()
  const toggleTerminal = useSettingsStore((s) => s.toggleTerminal)
  const hasOpenTabs = Object.keys(openTabs).length > 0

  // When left tree clicks a feature, open it here
  useEffect(() => {
    const contentTabs = ['taskflow','workspace','changes','goal','review','diagnostics','commands','events','agents','memory','mcp','chronicle','cost','snippets','transcript','automation','vault','environment','status']
    if (!contentTabs.includes(sidebarTab)) return
    const timer = setTimeout(() => setActiveTab(sidebarTab), 0)
    return () => clearTimeout(timer)
  }, [sidebarTab])

  const doSend = () => document.dispatchEvent(new CustomEvent('alaric-send-message'))
  const saveFile = useCallback(async () => {
    const state = useWorkspaceStore.getState()
    if (!state.activeTab || !state.openTabs[state.activeTab]) return
    try {
      const tab = state.openTabs[state.activeTab]
      const resp = await api.post<{ ok?: boolean; hash?: string }>('/workspace/save', { path: state.activeTab, content: tab.content, base_hash: tab.hash || '' })
      if (resp.hash) {
        useWorkspaceStore.setState((s) => {
          const t = s.openTabs[state.activeTab!]
          if (t) return { openTabs: { ...s.openTabs, [state.activeTab!]: { ...t, hash: resp.hash } } }
          return {}
        })
      }
      state.markTabSaved(state.activeTab)
    } catch { /* ignore */ }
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
      case 'taskflow': return <TaskFlowTab />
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
      default: return <div className="p-4 text-xs" style={{ color: 'var(--text2)' }}>选择功能</div>
    }
  }

  const tabs = [
    { id: 'editor', icon: Code2, label: '编辑器' },
    { id: 'terminal', icon: TerminalIcon, label: '终端' },
  ]
  const contentTabs = ['taskflow','workspace','changes','goal','review','diagnostics','commands','events','agents','memory','mcp','chronicle','cost','snippets','transcript','automation','vault','environment','status']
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
