import { useWorkspaceStore } from '../../store/workspaceStore'
import { api } from '../../services/api'
import { useWorkspaceSave } from '../../hooks/useWorkspaceSave'
import TabBar from '../editor/TabBar'
import MonacoEditor from '../editor/MonacoEditor'
import { useCallback } from 'react'
import { useTranslation } from '../../i18n'

export default function RightPanel() {
  const { t } = useTranslation()
  const { openTabs, activeTab, diagnostics, updateTabContent, setDiagnostics } = useWorkspaceStore()
  const doSend = () => document.dispatchEvent(new CustomEvent('alaric-send-message'))
  const hasOpenTabs = Object.keys(openTabs).length > 0
  const refreshDiagnostics = useCallback(async () => {
    const data = await api.get<{ diagnostics?: Array<{ line: number; column: number; message: string; severity: string }> }>('/status')
    if (data.diagnostics) {
      setDiagnostics(data.diagnostics.map((d) => ({
        line: d.line, column: d.column, message: d.message,
        severity: (d.severity === 'error' ? 'error' : d.severity === 'warning' ? 'warning' : 'info') as 'error' | 'warning' | 'info',
      })))
    }
  }, [setDiagnostics])
  const saveFile = useWorkspaceSave(refreshDiagnostics)

  const activeContent = activeTab && openTabs[activeTab] ? openTabs[activeTab].content : ''
  const activeMetadata = activeTab && openTabs[activeTab] ? openTabs[activeTab].metadata : undefined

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
            metadata={activeMetadata}
          />
        </div>
      ) : (
        <div className="flex-1 flex items-center justify-center text-xs" style={{ color: 'var(--text2)' }}>
          <div className="text-center">
            <div className="text-3xl mb-2 opacity-30">📂</div>
            <p>{t('workspace.selectFilePrompt')}</p>
            <p className="opacity-50 mt-1">{t('workspace.askAiCreateFile')}</p>
          </div>
        </div>
      )}
    </aside>
  )
}
