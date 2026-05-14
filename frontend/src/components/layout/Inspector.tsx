import { useState } from 'react'
import { ChevronRight, ChevronLeft, Activity, FolderGit2, GitBranch, Target, ClipboardCheck, Bug, Terminal, Zap, Bot } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import RuntimeTab from '../inspector/RuntimeTab'
import WorkspaceTab from '../inspector/WorkspaceTab'
import ChangesTab from '../inspector/ChangesTab'

type InspectorTab = 'runtime' | 'workspace' | 'changes' | 'goal' | 'review' | 'diagnostics' | 'commands' | 'events' | 'agents'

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
        {activeTab === 'goal' && <PlaceholderTab text="Goal 进度" />}
        {activeTab === 'review' && <PlaceholderTab text="复盘记录" />}
        {activeTab === 'diagnostics' && <PlaceholderTab text="诊断信息" />}
        {activeTab === 'commands' && <PlaceholderTab text="命令列表" />}
        {activeTab === 'events' && <PlaceholderTab text="事件时间线" />}
        {activeTab === 'agents' && <PlaceholderTab text="Agent 线程" />}
      </div>
    </aside>
  )
}

function PlaceholderTab({ text }: { text: string }) {
  return (
    <div className="p-4 text-xs" style={{ color: 'var(--text2)' }}>
      {text} — 即将上线
    </div>
  )
}
