// DiffView — Monaco side-by-side diff editor
// Toggle: settingsStore.diffEditorEnabled

import { useEffect, useRef } from 'react'

declare global { interface Window { monaco?: typeof import('monaco-editor') } }

interface DiffViewProps {
  original: string
  modified: string
  originalName?: string
  modifiedName?: string
  height?: string
}

export default function DiffView({ original, modified, originalName = '原始', modifiedName = '修改后', height = '300px' }: DiffViewProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const editorRef = useRef<import('monaco-editor').editor.IStandaloneDiffEditor | null>(null)

  useEffect(() => {
    if (!containerRef.current || !window.monaco) return
    const monaco = window.monaco

    const origModel = monaco.editor.createModel(original, undefined)
    const modModel = monaco.editor.createModel(modified, undefined)

    const diffEditor = monaco.editor.createDiffEditor(containerRef.current, {
      theme: document.documentElement.className === 'dark' ? 'vs-dark' : 'vs',
      fontSize: 12,
      fontFamily: "var(--font-mono), Consolas, 'Courier New', monospace",
      minimap: { enabled: false },
      scrollBeyondLastLine: false,
      automaticLayout: true,
      readOnly: true,
      renderSideBySide: true,
      originalEditable: false,
    })

    diffEditor.setModel({ original: origModel, modified: modModel })
    editorRef.current = diffEditor

    return () => { diffEditor.dispose(); origModel.dispose(); modModel.dispose() }
  }, [original, modified])

  return <div ref={containerRef} style={{ height, borderRadius: 'var(--radius)', overflow: 'hidden', border: '1px solid var(--border)' }} />
}
