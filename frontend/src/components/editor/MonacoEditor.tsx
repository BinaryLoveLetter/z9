import { useEffect, useRef, useState } from 'react'

declare global {
  interface Window {
    monaco?: typeof import('monaco-editor')
    monacoReady?: Promise<void>
    resolveMonaco?: () => void
    require?: {
      config: (cfg: { paths: Record<string, string> }) => void
      // eslint-disable-next-line @typescript-eslint/no-explicit-any
      (deps: string[], callback: (...args: any[]) => void): void
    }
  }
}

function loadMonacoWithTimeout(ms = 10000): Promise<void> {
  const timeout = new Promise<void>((_, reject) => setTimeout(() => reject(new Error('Monaco load timeout')), ms))
  return Promise.race([loadMonaco(), timeout])
}

function loadMonaco(): Promise<void> {
  if (window.monaco) return Promise.resolve()
  if (window.monacoReady) return window.monacoReady

  window.monacoReady = new Promise<void>((resolve) => {
    window.resolveMonaco = resolve
    if (window.monaco) { resolve(); return }
  })

  const script = document.createElement('script')
  script.src = 'https://cdn.jsdelivr.net/npm/monaco-editor@0.52.2/min/vs/loader.js'
  script.onload = () => {
    const req = window.require
    if (req?.config) {
      req.config({
        paths: { vs: 'https://cdn.jsdelivr.net/npm/monaco-editor@0.52.2/min/vs' },
      })
      req(['vs/editor/editor.main'], () => {
        window.resolveMonaco?.()
      })
    } else {
      setTimeout(() => { window.resolveMonaco?.() }, 200)
    }
  }
  document.head.appendChild(script)
  return window.monacoReady
}

// Language detection from file extension
function detectLang(filename: string): string {
  const ext = filename.split('.').pop()?.toLowerCase()
  const map: Record<string, string> = {
    go: 'go', ts: 'typescript', tsx: 'typescript', js: 'javascript', jsx: 'javascript',
    py: 'python', rs: 'rust', java: 'java', c: 'c', cpp: 'cpp', h: 'c', hpp: 'cpp',
    css: 'css', html: 'html', json: 'json', xml: 'xml', yaml: 'yaml', yml: 'yaml',
    md: 'markdown', sql: 'sql', sh: 'shell', bash: 'shell', proto: 'protobuf',
    toml: 'ini', cfg: 'ini', ini: 'ini', txt: 'plaintext',
  }
  return map[ext || ''] || 'plaintext'
}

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

export default function MonacoEditor({ value, onChange, language, filename, readOnly, height = '200px', onSend, onSave, diagnostics }: MonacoEditorProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const editorRef = useRef<import('monaco-editor').editor.IStandaloneCodeEditor | null>(null)
  const [loading, setLoading] = useState(true)
  const [loadFailed, setLoadFailed] = useState(false)

  const lang = filename ? detectLang(filename) : language || 'plaintext'

  useEffect(() => {
    loadMonacoWithTimeout(8000).then(() => {
      if (!containerRef.current || !window.monaco) return

      const monaco = window.monaco
      const editor = monaco.editor.create(containerRef.current, {
        value,
        language: lang,
        theme: document.documentElement.className === 'dark' ? 'vs-dark' : 'vs',
        fontSize: 13,
        fontFamily: "var(--font-mono), Consolas, 'Courier New', monospace",
        minimap: { enabled: false },
        lineNumbers: 'on',
        scrollBeyondLastLine: false,
        automaticLayout: true,
        wordWrap: 'on',
        readOnly: readOnly || false,
        tabSize: 2,
        renderLineHighlight: 'none',
        overviewRulerBorder: false,
        hideCursorInOverviewRuler: true,
        scrollbar: { vertical: 'auto', horizontal: 'auto' },
      })

      editor.onDidChangeModelContent(() => {
        onChange?.(editor.getValue())
      })

      // Ctrl+Enter to send
      if (onSend) {
        editor.addAction({
          id: 'alaric-send',
          label: 'Send to Alaric',
          keybindings: [monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter],
          run: () => onSend(),
        })
      }
      // Ctrl+S to save
      if (onSave) {
        editor.addAction({
          id: 'alaric-save',
          label: 'Save File',
          keybindings: [monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyS],
          run: () => onSave(),
        })
      }

      editorRef.current = editor
      setLoading(false)
    }).catch(() => {
      setLoading(false)
      setLoadFailed(true)
    })

    return () => {
      editorRef.current?.dispose()
      editorRef.current = null
    }
  }, []) // Mount once

  // Set LSP diagnostic markers
  useEffect(() => {
    if (!editorRef.current || !window.monaco) return
    const monaco = window.monaco
    const model = editorRef.current.getModel()
    if (!model || !diagnostics) return

    const markers: import('monaco-editor').editor.IMarkerData[] = diagnostics.map((d) => ({
      severity: d.severity === 'error' ? monaco.MarkerSeverity.Error
        : d.severity === 'warning' ? monaco.MarkerSeverity.Warning
        : monaco.MarkerSeverity.Info,
      message: d.message,
      startLineNumber: Math.max(1, d.line),
      startColumn: Math.max(1, d.column),
      endLineNumber: Math.max(1, d.line),
      endColumn: 999,
    }))

    monaco.editor.setModelMarkers(model, 'lsp', markers)
  }, [diagnostics])

  // Update content when value changes externally
  useEffect(() => {
    if (editorRef.current) {
      const currentVal = editorRef.current.getValue()
      if (currentVal !== value) {
        editorRef.current.setValue(value)
      }
    }
  }, [value])

  // Update language
  useEffect(() => {
    if (editorRef.current && lang) {
      const model = editorRef.current.getModel()
      if (model) {
        window.monaco?.editor.setModelLanguage(model, lang)
      }
    }
  }, [lang])

  // Sync theme
  useEffect(() => {
    const observer = new MutationObserver(() => {
      const theme = document.documentElement.className === 'dark' ? 'vs-dark' : 'vs'
      window.monaco?.editor.setTheme(theme)
    })
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
    return () => observer.disconnect()
  }, [])

  // Sync fallback textarea value with external changes
  useEffect(() => {
    if (loadFailed && textareaRef.current && textareaRef.current.value !== value) {
      textareaRef.current.value = value
    }
  }, [value, loadFailed])

  return (
    <div className="relative" style={{ height }}>
      {loading && (
        <div className="absolute inset-0 flex items-center justify-center rounded" style={{ background: 'var(--bg2)', color: 'var(--text2)', fontSize: '13px' }}>
          Loading editor...
        </div>
      )}
      {loadFailed ? (
        <textarea
          ref={textareaRef}
          defaultValue={value}
          onChange={(e) => onChange?.(e.target.value)}
          readOnly={readOnly}
          className="w-full h-full resize-none p-3 text-xs font-mono outline-none rounded"
          style={{
            background: 'var(--bg)',
            color: 'var(--text)',
            border: '1px solid var(--border)',
            borderRadius: 'var(--radius)',
            fontFamily: 'var(--font-mono), Consolas, Courier New, monospace',
            lineHeight: 1.6,
            tabSize: 2,
          }}
          spellCheck={false}
        />
      ) : (
        <div ref={containerRef} style={{ height: '100%', borderRadius: 'var(--radius)', overflow: 'hidden' }} />
      )}
    </div>
  )
}

export { detectLang, loadMonaco }
