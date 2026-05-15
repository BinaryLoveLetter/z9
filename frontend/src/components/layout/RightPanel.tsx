import { useWorkspaceStore } from '../../store/workspaceStore'
import { useChatStore } from '../../store/chatStore'
import { api } from '../../services/api'
import TabBar from '../editor/TabBar'
import MonacoEditor from '../editor/MonacoEditor'
import { X } from 'lucide-react'
import { useCallback } from 'react'
import { useSettingsStore } from '../../store/settingsStore'

export default function RightPanel() {
  const { openTabs, activeTab, diagnostics, updateTabContent, markTabSaved, setDiagnostics } = useWorkspaceStore()
  const doSend = () => document.dispatchEvent(new CustomEvent('alaric-send-message'))
  const hasOpenTabs = Object.keys(openTabs).length > 0
  const inspectorCollapsed = useSettingsStore((s) => s.inspectorCollapsed)
  const toggleInspector = useSettingsStore((s) => s.toggleInspector)

  const saveFile = useCallback(async () => {
    const state = useWorkspaceStore.getState()
    if (!state.activeTab || !state.openTabs[state.activeTab]) return
    try {
      await api.post('/workspace/save', { path: state.activeTab, content: state.openTabs[state.activeTab].content })
      state.markTabSaved(state.activeTab)
      api.get<{ diagnostics?: Array<{ line: number; column: number; message: string; severity: string }> }>('/status')
        .then((data) => {
          if (data.diagnostics) {
            setDiagnostics(data.diagnostics.map((d) => ({
              line: d.line, column: d.column, message: d.message,
              severity: (d.severity === 'error' ? 'error' : d.severity === 'warning' ? 'warning' : 'info') as 'error' | 'warning' | 'info',
            })))
          }
        }).catch(() => {})
    } catch { /* ignore */ }
  }, [setDiagnostics])

  const activeContent = activeTab && openTabs[activeTab] ? openTabs[activeTab].content : ''

  return (
    <aside className="w-[340px] shrink-0 border-l flex flex-col max-lg:w-[280px]"
      style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <TabBar />
      {hasOpenTabs && activeTab ? (
        <div className="flex-1 flex flex-col min-h-0">
          <MonacoEditor
            value={activeContent}
            filename={activeTab}
            height="100%"
            onChange={(content) => updateTabContent(activeTab!, content)}
            onSend={doSend}
            onSave={saveFile}
            diagnostics={diagnostics}
          />
        </div>
      ) : (
        <div className="flex-1 flex items-center justify-center text-xs" style={{ color: 'var(--text2)' }}>
          <div className="text-center">
            <div className="text-3xl mb-2 opacity-30">📂</div>
            <p>在左侧工作区选择文件</p>
            <p className="opacity-50 mt-1">或让 AI 创建新文件</p>
          </div>
        </div>
      )}
    </aside>
  )
}
