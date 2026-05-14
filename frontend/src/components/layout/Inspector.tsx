import { useState } from 'react'
import { ChevronRight, ChevronLeft, Activity, FolderGit2, GitBranch, Target, ClipboardCheck, Bug, Terminal, Zap, Bot, Brain, BookOpen } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import RuntimeTab from '../inspector/RuntimeTab'
import WorkspaceTab from '../inspector/WorkspaceTab'
import ChangesTab from '../inspector/ChangesTab'
import GoalTab from '../inspector/GoalTab'
import EventsTab from '../inspector/EventsTab'
import AgentsTab from '../inspector/AgentsTab'
import MemoryTab from '../inspector/MemoryTab'
import ChronicleTab from '../inspector/ChronicleTab'

type InspectorTab = 'runtime' | 'workspace' | 'changes' | 'goal' | 'review' | 'diagnostics' | 'commands' | 'events' | 'agents' | 'memory' | 'chronicle'

const tabs: { id: InspectorTab; icon: typeof Activity; label: string }[] = [
  { id: 'runtime', icon: Activity, label: '运行' },
  { id: 'workspace', icon: FolderGit2, label: '工作区' },
  { id: 'changes', icon: GitBranch, label: '变更' },
  { id: 'goal', icon: Target, label: 'Goal' },
  { id: 'review', icon: ClipboardCheck, label: '复盘' },
  { id: 'diagnostics', icon: Bug, label: '诊断' },
  { id: 'commands', icon: Terminal, label: '命令' },
  { id: 'events', icon: Zap, label: '事件' },
  { id: 'agents', icon: Bot, label: 'Agent' },
  { id: 'memory', icon: Brain, label: '记忆' },
  { id: 'chronicle', icon: BookOpen, label: 'Chronicle' },
]

export default function Inspector() {
  const [activeTab, setActiveTab] = useState<InspectorTab>('runtime')
  const inspectorCollapsed = useSettingsStore((s) => s.inspectorCollapsed)
  const toggleInspector = useSettingsStore((s) => s.toggleInspector)

  if (inspectorCollapsed) {
    return (
      <aside className="w-[42px] shrink-0 border-l flex flex-col items-center pt-2"
        style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
        <button onClick={toggleInspector} className="p-1 rounded transition-colors"
          style={{ color: 'var(--text2)' }}>
          <ChevronLeft size={16} />
        </button>
      </aside>
    )
  }

  return (
    <aside className="w-[340px] shrink-0 border-l flex flex-col max-lg:w-[280px] max-md:hidden"
      style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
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
        <button onClick={toggleInspector} className="ml-auto px-2 py-2 shrink-0"
          style={{ color: 'var(--text2)' }}>
          <ChevronRight size={14} />
        </button>
      </div>
      <div className="flex-1 overflow-y-auto">
        {activeTab === 'runtime' && <RuntimeTab />}
        {activeTab === 'workspace' && <WorkspaceTab />}
        {activeTab === 'changes' && <ChangesTab />}
        {activeTab === 'goal' && <GoalTab />}
        {activeTab === 'review' && <div className="p-3 text-xs" style={{ color: 'var(--text2)' }}>复盘记录 — 执行后可回顾</div>}
        {activeTab === 'diagnostics' && <div className="p-3 text-xs" style={{ color: 'var(--text2)' }}>诊断信息 — 运行 go vet / lint 后显示</div>}
        {activeTab === 'commands' && <div className="p-3 text-xs" style={{ color: 'var(--text2)' }}>命令列表 — 使用 /help 查看</div>}
        {activeTab === 'events' && <EventsTab />}
        {activeTab === 'agents' && <AgentsTab />}
        {activeTab === 'memory' && <MemoryTab />}
        {activeTab === 'chronicle' && <ChronicleTab />}
      </div>
    </aside>
  )
}
