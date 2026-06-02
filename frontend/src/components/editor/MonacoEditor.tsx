import { useMonaco, detectLang, loadMonacoWithTimeout as loadMonaco } from '../../hooks/useMonaco'

interface MonacoEditorProps {
  value: string
  onChange?: (value: string) => void
  language?: string
  filename?: string
  readOnly?: boolean
  height?: string
  onSend?: () => void
  onSave?: () => void
  diagnostics?: Array<{ line: number; column: number; message: string; severity: 'error' | 'warning' | 'info' }>
}

export default function MonacoEditor(props: MonacoEditorProps) {
  const { containerRef, textareaRef, loading, loadFailed } = useMonaco(props)
  const showFallbackTextarea = loadFailed || loading

  return (
    <div className="relative" style={{ height: props.height || '200px' }}>
      {loading && (
        <div className="absolute right-2 top-2 z-10 rounded px-2 py-1"
          style={{ background: 'var(--bg3)', color: 'var(--text2)', fontSize: '11px' }}>
          Loading editor
        </div>
      )}
      {showFallbackTextarea && (
        <textarea
          ref={textareaRef}
          defaultValue={props.value}
          onChange={(e) => props.onChange?.(e.target.value)}
          readOnly={props.readOnly}
          className="w-full h-full resize-none p-3 text-xs font-mono outline-none rounded"
          style={{
            background: 'var(--bg)', color: 'var(--text)',
            border: '1px solid var(--border)', borderRadius: 'var(--radius)',
            fontFamily: 'var(--font-mono), Consolas, Courier New, monospace',
            lineHeight: 1.6, tabSize: 2,
          }}
          spellCheck={false}
        />
      )}
      <div
        ref={containerRef}
        style={{
          height: '100%',
          borderRadius: 'var(--radius)',
          overflow: 'hidden',
          display: loadFailed || loading ? 'none' : 'block',
        }}
      />
    </div>
  )
}

export { detectLang, loadMonaco }
