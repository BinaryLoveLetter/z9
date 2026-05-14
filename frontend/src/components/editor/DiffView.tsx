import { useEffect, useRef } from 'react'
import { X } from 'lucide-react'
import { loadMonaco } from './MonacoEditor'

interface DiffViewProps {
  original: string
  modified: string
  originalName?: string
  modifiedName?: string
  onClose: () => void
}

export default function DiffView({ original, modified, originalName = 'Original', modifiedName = 'Modified', onClose }: DiffViewProps) {
  const containerRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    loadMonaco().then(() => {
      if (!containerRef.current || !window.monaco) return

      const monaco = window.monaco
      const diffEditor = monaco.editor.createDiffEditor(containerRef.current, {
        theme: document.documentElement.className === 'dark' ? 'vs-dark' : 'vs',
        fontSize: 12,
        fontFamily: "var(--font-mono), Consolas, 'Courier New', monospace",
        minimap: { enabled: false },
        automaticLayout: true,
        readOnly: true,
        scrollBeyondLastLine: false,
        renderSideBySide: true,
      })

      diffEditor.setModel({
        original: monaco.editor.createModel(original, undefined, monaco.Uri.parse(`file:///${originalName}`)),
        modified: monaco.editor.createModel(modified, undefined, monaco.Uri.parse(`file:///${modifiedName}`)),
      })

      const handleEsc = (e: KeyboardEvent) => {
        if (e.key === 'Escape') {
          diffEditor.dispose()
          onClose()
        }
      }
      document.addEventListener('keydown', handleEsc)

      return () => {
        diffEditor.dispose()
        document.removeEventListener('keydown', handleEsc)
      }
    })
  }, [])

  return (
    <div className="fixed inset-0 z-50 flex flex-col" style={{ background: 'rgba(0,0,0,0.5)' }}>
      <div className="flex items-center justify-between px-4 py-2" style={{ background: 'var(--bg2)', borderBottom: '1px solid var(--border)' }}>
        <div className="flex items-center gap-3 text-sm">
          <span style={{ color: 'var(--red)' }}>- {originalName}</span>
          <span style={{ color: 'var(--green)' }}>+ {modifiedName}</span>
        </div>
        <button onClick={onClose} className="p-1 rounded transition-colors" style={{ color: 'var(--text2)' }}>
          <X size={18} />
        </button>
      </div>
      <div ref={containerRef} className="flex-1" />
    </div>
  )
}
