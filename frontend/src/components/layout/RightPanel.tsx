import { useWorkspaceStore } from '../../store/workspaceStore'
import { api } from '../../services/api'
import { useWorkspaceSave } from '../../hooks/useWorkspaceSave'
import TabBar from '../editor/TabBar'
import type { MonacoEditorProps } from '../editor/MonacoEditor'
import { lazy, memo, Suspense, useCallback } from 'react'
import { useTranslation } from '../../i18n'

const MonacoEditor = lazy(() => import('../editor/MonacoEditor'))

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
          <LazyEditorFrame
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

const LazyEditorFrame = memo(function LazyEditorFrame(props: MonacoEditorProps) {
  return (
    <Suspense fallback={<EditorLoadingFallback height={props.height} value={props.value} />}>
      <MonacoEditor {...props} />
    </Suspense>
  )
})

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
