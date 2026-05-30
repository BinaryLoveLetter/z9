import { useState } from 'react'
import { ChevronRight, ChevronLeft, Activity, FolderGit2, GitBranch, Target, ClipboardCheck, Bug, Terminal, Zap, Bot, Brain, BookOpen, Plug, DollarSign, Code2, GitFork, Play } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import { useTranslation } from '../../i18n'
import RuntimeTab from '../inspector/RuntimeTab'
import WorkspaceTab from '../inspector/WorkspaceTab'
import ChangesTab from '../inspector/ChangesTab'
import GitTab from '../inspector/GitTab'
import GoalTab from '../inspector/GoalTab'
import EventsTab from '../inspector/EventsTab'
import AgentsTab from '../inspector/AgentsTab'
import MemoryTab from '../inspector/MemoryTab'
import MCPTab from '../inspector/MCPTab'
import ChronicleTab from '../inspector/ChronicleTab'
import HealthTab from '../inspector/HealthTab'
import DigestTab from '../inspector/DigestTab'
import CommandsTab from '../inspector/CommandsTab'
import CostTab from '../inspector/CostTab'
import SnippetsTab from '../inspector/SnippetsTab'
import PRAutomationTab from '../inspector/PRAutomationTab'
import ParallelTaskPanel from '../agent/ParallelTaskPanel'

type InspectorTab = 'runtime' | 'workspace' | 'changes' | 'git' | 'goal' | 'review' | 'diagnostics' | 'commands' | 'events' | 'agents' | 'memory' | 'mcp' | 'chronicle' | 'cost' | 'snippets' | 'prAutomation' | 'parallel'

export default function Inspector() {
  const { t } = useTranslation()
  const [activeTab, setActiveTab] = useState<InspectorTab>('runtime')
  const inspectorCollapsed = useSettingsStore((s) => s.inspectorCollapsed)
  const toggleInspector = useSettingsStore((s) => s.toggleInspector)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const mobileInspectorOpen = useSettingsStore((s) => s.mobileInspectorOpen)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  // Feature gates
  const settings = useSettingsStore((s) => s)

  const allTabs: { id: InspectorTab; icon: typeof Activity; label: string; gate?: boolean }[] = [
    { id: 'runtime', icon: Activity, label: t('inspector.runtime', '运行') },
    { id: 'workspace', icon: FolderGit2, label: t('inspector.workspace', '工作区') },
    { id: 'changes', icon: GitBranch, label: t('inspector.changes', '变更') },
    { id: 'git', icon: GitFork, label: t('git.title', 'Git') },
    { id: 'goal', icon: Target, label: 'Goal' },
    { id: 'review', icon: ClipboardCheck, label: t('inspector.review', '复盘'), gate: settings.digestEnabled },
    { id: 'diagnostics', icon: Bug, label: t('inspector.diagnostics', '诊断'), gate: settings.healthReportEnabled },
    { id: 'commands', icon: Terminal, label: t('inspector.commands', '命令') },
    { id: 'events', icon: Zap, label: t('inspector.events', '事件') },
    { id: 'agents', icon: Bot, label: t('inspector.agents', 'Agent') },
    { id: 'memory', icon: Brain, label: t('inspector.memory', '记忆') },
    { id: 'mcp', icon: Plug, label: t('inspector.mcp', 'MCP'), gate: settings.mcpEnabled },
    { id: 'chronicle', icon: BookOpen, label: t('inspector.chronicle', '故事线'), gate: settings.storylineEnabled },
    { id: 'cost', icon: DollarSign, label: t('inspector.cost', '成本') },
    { id: 'snippets', icon: Code2, label: t('inspector.snippets', '片段') },
    { id: 'prAutomation', icon: Bot, label: t('prAutomation.title', 'PR 自动化') },
    { id: 'parallel', icon: Play, label: t('parallel.title', '并行任务') },
  ]
  const tabs = allTabs.filter((t) => t.gate !== false)

  if (isMobile && !mobileInspectorOpen) return null

  const collapsed = inspectorCollapsed && !isMobile

  return (
    <aside
      className={`${isMobile ? `mobile-panel right ${mobileInspectorOpen ? 'open' : ''}` : ''} border-l flex flex-col shrink-0 overflow-hidden transition-all duration-200`}
      style={{
        background: 'var(--bg2)',
        borderColor: 'var(--border)',
        width: isMobile ? '300px' : collapsed ? '42px' : '340px',
        maxWidth: isMobile ? '300px' : collapsed ? '42px' : '100%',
      }}>
      {collapsed ? (
        <div className="flex flex-col items-center pt-2 flex-1">
          <button onClick={toggleInspector} className="p-1 rounded transition-colors"
            style={{ color: 'var(--text2)' }}>
            <ChevronLeft size={16} />
          </button>
        </div>
      ) : (
        <>
          <div className="flex items-center border-b overflow-x-auto shrink-0"
            style={{ borderColor: 'var(--border)' }}>
            {tabs.map(({ id, icon: Icon, label }) => (
              <button
                key={id}
                onClick={() => setActiveTab(id)}
                className="flex items-center gap-1 px-2.5 py-2 text-xs whitespace-nowrap transition-colors border-b-2 shrink-0"
                style={{
                  color: activeTab === id ? 'var(--accent)' : 'var(--text2)',
                  borderBottomColor: activeTab === id ? 'var(--accent)' : 'transparent',
                }}
              >
                <Icon size={12} />
                {label}
              </button>
            ))}
            <button onClick={() => isMobile ? setMobileInspectorOpen(false) : toggleInspector()} className="ml-auto px-2 py-2 shrink-0"
              style={{ color: 'var(--text2)' }}>
              <ChevronRight size={14} />
            </button>
          </div>
          <div className="flex-1 overflow-y-auto">
            {activeTab === 'runtime' && <RuntimeTab />}
            {activeTab === 'workspace' && <WorkspaceTab />}
            {activeTab === 'changes' && <ChangesTab />}
            {activeTab === 'git' && <GitTab />}
            {activeTab === 'goal' && <GoalTab />}
            {activeTab === 'review' && <DigestTab />}
            {activeTab === 'diagnostics' && <HealthTab />}
            {activeTab === 'commands' && <CommandsTab />}
            {activeTab === 'events' && <EventsTab />}
            {activeTab === 'agents' && <AgentsTab />}
            {activeTab === 'memory' && <MemoryTab />}
            {activeTab === 'mcp' && <MCPTab />}
            {activeTab === 'chronicle' && <ChronicleTab />}
            {activeTab === 'cost' && <CostTab />}
            {activeTab === 'snippets' && <SnippetsTab />}
            {activeTab === 'prAutomation' && <PRAutomationTab />}
            {activeTab === 'parallel' && <ParallelTaskPanel />}
          </div>
        </>
      )}
    </aside>
  )
}
