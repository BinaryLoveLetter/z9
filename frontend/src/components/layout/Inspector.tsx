import { lazy, type ReactNode, Suspense, useState } from 'react'
import { ChevronRight, ChevronLeft, Activity, FolderGit2, GitBranch, Target, ClipboardCheck, Bug, Terminal, Zap, Bot, Brain, BookOpen, Plug, DollarSign, Code2, GitFork, Play, Wrench, FileText } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import { useTranslation } from '../../i18n'

type InspectorTab = 'runtime' | 'workspace' | 'changes' | 'git' | 'goal' | 'snapshot' | 'review' | 'diagnostics' | 'commands' | 'events' | 'agents' | 'memory' | 'extensions' | 'mcp' | 'chronicle' | 'cost' | 'snippets' | 'prAutomation' | 'parallel'

const RuntimeTab = lazy(() => import('../inspector/RuntimeTab'))
const WorkspaceTab = lazy(() => import('../inspector/WorkspaceTab'))
const ChangesTab = lazy(() => import('../inspector/ChangesTab'))
const GitTab = lazy(() => import('../inspector/GitTab'))
const GoalTab = lazy(() => import('../inspector/GoalTab'))
const SnapshotTab = lazy(() => import('../inspector/SnapshotTab'))
const EventsTab = lazy(() => import('../inspector/EventsTab'))
const AgentsTab = lazy(() => import('../inspector/AgentsTab'))
const MemoryTab = lazy(() => import('../inspector/MemoryTab'))
const ExtensionManagerTab = lazy(() => import('../inspector/ExtensionManagerTab'))
const MCPTab = lazy(() => import('../inspector/MCPTab'))
const ChronicleTab = lazy(() => import('../inspector/ChronicleTab'))
const HealthTab = lazy(() => import('../inspector/HealthTab'))
const DigestTab = lazy(() => import('../inspector/DigestTab'))
const CommandsTab = lazy(() => import('../inspector/CommandsTab'))
const CostTab = lazy(() => import('../inspector/CostTab'))
const SnippetsTab = lazy(() => import('../inspector/SnippetsTab'))
const PRAutomationTab = lazy(() => import('../inspector/PRAutomationTab'))
const ParallelTaskPanel = lazy(() => import('../agent/ParallelTaskPanel'))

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
    { id: 'snapshot', icon: FileText, label: t('inspector.snapshot', '快照') },
    { id: 'review', icon: ClipboardCheck, label: t('inspector.review', '复盘'), gate: settings.digestEnabled },
    { id: 'diagnostics', icon: Bug, label: t('inspector.diagnostics', '诊断'), gate: settings.healthReportEnabled },
    { id: 'commands', icon: Terminal, label: t('inspector.commands', '命令') },
    { id: 'events', icon: Zap, label: t('inspector.events', '事件') },
    { id: 'agents', icon: Bot, label: t('inspector.agents', 'Agent') },
    { id: 'memory', icon: Brain, label: t('inspector.memory', '记忆') },
    { id: 'extensions', icon: Wrench, label: t('inspector.extensions', '扩展') },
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
      role="complementary"
      aria-label={t('header.inspector')}
      style={{
        background: 'var(--bg2)',
        borderColor: 'var(--border)',
        width: isMobile ? '300px' : collapsed ? '42px' : '340px',
        maxWidth: isMobile ? '300px' : collapsed ? '42px' : '100%',
      }}>
      {collapsed ? (
        <div className="flex flex-col items-center pt-2 flex-1">
          <button type="button" aria-label={t('help.toggleInspector')} title={t('help.toggleInspector')} onClick={toggleInspector} className="p-1 rounded transition-colors"
            style={{ color: 'var(--text2)' }}>
            <ChevronLeft size={16} />
          </button>
        </div>
      ) : (
        <>
          <div className="flex items-center border-b overflow-x-auto shrink-0"
            role="tablist"
            aria-label={t('header.inspector')}
            style={{ borderColor: 'var(--border)' }}>
            {tabs.map(({ id, icon: Icon, label }) => (
              <button
                type="button"
                role="tab"
                aria-selected={activeTab === id}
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
            <button type="button" aria-label={t('help.toggleInspector')} title={t('help.toggleInspector')} onClick={() => isMobile ? setMobileInspectorOpen(false) : toggleInspector()} className="ml-auto px-2 py-2 shrink-0"
              style={{ color: 'var(--text2)' }}>
              <ChevronRight size={14} />
            </button>
          </div>
          <div className="flex-1 overflow-y-auto">
            {activeTab === 'runtime' && <LazyInspectorTab><RuntimeTab /></LazyInspectorTab>}
            {activeTab === 'workspace' && <LazyInspectorTab><WorkspaceTab /></LazyInspectorTab>}
            {activeTab === 'changes' && <LazyInspectorTab><ChangesTab /></LazyInspectorTab>}
            {activeTab === 'git' && <LazyInspectorTab><GitTab /></LazyInspectorTab>}
            {activeTab === 'goal' && <LazyInspectorTab><GoalTab /></LazyInspectorTab>}
            {activeTab === 'snapshot' && <LazyInspectorTab><SnapshotTab /></LazyInspectorTab>}
            {activeTab === 'review' && <LazyInspectorTab><DigestTab /></LazyInspectorTab>}
            {activeTab === 'diagnostics' && <LazyInspectorTab><HealthTab /></LazyInspectorTab>}
            {activeTab === 'commands' && <LazyInspectorTab><CommandsTab /></LazyInspectorTab>}
            {activeTab === 'events' && <LazyInspectorTab><EventsTab /></LazyInspectorTab>}
            {activeTab === 'agents' && <LazyInspectorTab><AgentsTab /></LazyInspectorTab>}
            {activeTab === 'memory' && <LazyInspectorTab><MemoryTab /></LazyInspectorTab>}
            {activeTab === 'extensions' && <LazyInspectorTab><ExtensionManagerTab /></LazyInspectorTab>}
            {activeTab === 'mcp' && <LazyInspectorTab><MCPTab /></LazyInspectorTab>}
            {activeTab === 'chronicle' && <LazyInspectorTab><ChronicleTab /></LazyInspectorTab>}
            {activeTab === 'cost' && <LazyInspectorTab><CostTab /></LazyInspectorTab>}
            {activeTab === 'snippets' && <LazyInspectorTab><SnippetsTab /></LazyInspectorTab>}
            {activeTab === 'prAutomation' && <LazyInspectorTab><PRAutomationTab /></LazyInspectorTab>}
            {activeTab === 'parallel' && <LazyInspectorTab><ParallelTaskPanel /></LazyInspectorTab>}
          </div>
        </>
      )}
    </aside>
  )
}

function LazyInspectorTab({ children }: { children: ReactNode }) {
  return (
    <Suspense fallback={<InspectorTabLoading />}>
      {children}
    </Suspense>
  )
}

function InspectorTabLoading() {
  return (
    <div className="p-3 space-y-2">
      <div className="h-3 w-24 rounded" style={{ background: 'var(--bg3)' }} />
      <div className="h-16 rounded" style={{ background: 'var(--bg)' }} />
      <div className="h-10 rounded" style={{ background: 'var(--bg)' }} />
    </div>
  )
}
