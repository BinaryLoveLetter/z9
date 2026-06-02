import { useEffect, useRef, useState } from 'react'
import CssWorker from 'monaco-editor/esm/vs/language/css/css.worker?worker'
import EditorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker'
import HtmlWorker from 'monaco-editor/esm/vs/language/html/html.worker?worker'
import JsonWorker from 'monaco-editor/esm/vs/language/json/json.worker?worker'
import TsWorker from 'monaco-editor/esm/vs/language/typescript/ts.worker?worker'

declare global {
  interface Window {
    monaco?: typeof import('monaco-editor')
    monacoReady?: Promise<void>
    resolveMonaco?: () => void
  }
}

// Language detection from file extension
export function detectLang(filename: string): string {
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

// Load Monaco from the bundled dependency with timeout.
export function loadMonacoWithTimeout(ms = 10000): Promise<void> {
  const timeout = new Promise<void>((_, reject) => setTimeout(() => reject(new Error('Monaco load timeout')), ms))
  return Promise.race([loadMonaco(), timeout])
}

function loadMonaco(): Promise<void> {
  if (window.monaco) return Promise.resolve()
  if (window.monacoReady) return window.monacoReady

  const global = globalThis as typeof globalThis & {
    MonacoEnvironment?: { getWorker: (_: string, label: string) => Worker }
  }
  global.MonacoEnvironment = {
    getWorker: (_: string, label: string) => {
      if (label === 'json') return new JsonWorker()
      if (label === 'css' || label === 'scss' || label === 'less') return new CssWorker()
      if (label === 'html' || label === 'handlebars' || label === 'razor') return new HtmlWorker()
      if (label === 'typescript' || label === 'javascript') return new TsWorker()
      return new EditorWorker()
    },
  }

  window.monacoReady = import('monaco-editor').then((monaco) => {
    window.monaco = monaco
    window.resolveMonaco?.()
  })
  return window.monacoReady
}

export interface UseMonacoOptions {
  value: string
  language?: string
  filename?: string
  readOnly?: boolean
  onSend?: () => void
  onSave?: () => void
  diagnostics?: Array<{ line: number; column: number; message: string; severity: 'error' | 'warning' | 'info' }>
  onChange?: (value: string) => void
  lightweight?: boolean
}

export function useMonaco(opts: UseMonacoOptions) {
  const { value, filename, language, readOnly, onSend, onSave, onChange, diagnostics, lightweight } = opts
  const containerRef = useRef<HTMLDivElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const editorRef = useRef<import('monaco-editor').editor.IStandaloneCodeEditor | null>(null)
  const [loading, setLoading] = useState(!lightweight)
  const [loadFailed, setLoadFailed] = useState(false)

  const lang = filename ? detectLang(filename) : language || 'plaintext'
  const initialValueRef = useRef(value)
  const initialLangRef = useRef(lang)
  const initialReadOnlyRef = useRef(readOnly || false)
  const onChangeRef = useRef(onChange)
  const onSendRef = useRef(onSend)
  const onSaveRef = useRef(onSave)

  useEffect(() => { onChangeRef.current = onChange }, [onChange])
  useEffect(() => { onSendRef.current = onSend }, [onSend])
  useEffect(() => { onSaveRef.current = onSave }, [onSave])
  useEffect(() => {
    if (!editorRef.current) initialValueRef.current = value
  }, [value])

  // Create/destroy editor
  useEffect(() => {
    if (lightweight) {
      return
    }
    loadMonacoWithTimeout(8000).then(() => {
      if (!containerRef.current || !window.monaco) return
      const monaco = window.monaco
      const editor = monaco.editor.create(containerRef.current, {
        value: initialValueRef.current,
        language: initialLangRef.current,
        theme: document.documentElement.className === 'dark' ? 'vs-dark' : 'vs',
        fontSize: 13,
        fontFamily: "var(--font-mono), Consolas, 'Courier New', monospace",
        minimap: { enabled: false },
        lineNumbers: 'on',
        scrollBeyondLastLine: false,
        automaticLayout: true,
        wordWrap: 'on',
        readOnly: initialReadOnlyRef.current,
        tabSize: 2,
        renderLineHighlight: 'none',
        overviewRulerBorder: false,
        hideCursorInOverviewRuler: true,
        scrollbar: { vertical: 'auto', horizontal: 'auto' },
      })
      editor.onDidChangeModelContent(() => { onChangeRef.current?.(editor.getValue()) })
      editor.addAction({ id: 'alaric-send', label: 'Send', keybindings: [monaco.KeyMod.CtrlCmd | monaco.KeyCode.Enter], run: () => onSendRef.current?.() })
      editor.addAction({ id: 'alaric-save', label: 'Save', keybindings: [monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyS], run: () => onSaveRef.current?.() })
      editorRef.current = editor
      setLoading(false)
    }).catch(() => { setLoading(false); setLoadFailed(true) })

    return () => { editorRef.current?.dispose(); editorRef.current = null }
  }, [lightweight])

  // LSP diagnostic markers
  useEffect(() => {
    if (!editorRef.current || !window.monaco || !diagnostics) return
    const monaco = window.monaco
    const model = editorRef.current.getModel()
    if (!model) return
    const markers = diagnostics.map((d) => ({
      severity: d.severity === 'error' ? monaco.MarkerSeverity.Error : d.severity === 'warning' ? monaco.MarkerSeverity.Warning : monaco.MarkerSeverity.Info,
      message: d.message,
      startLineNumber: Math.max(1, d.line),
      startColumn: Math.max(1, d.column),
      endLineNumber: Math.max(1, d.line),
      endColumn: 999,
    }))
    monaco.editor.setModelMarkers(model, 'lsp', markers)
  }, [diagnostics])

  // Sync value externally
  useEffect(() => {
    if (editorRef.current) {
      const currentVal = editorRef.current.getValue()
      if (currentVal !== value) editorRef.current.setValue(value)
    }
  }, [value])

  // Sync language
  useEffect(() => {
    if (editorRef.current && lang) {
      const model = editorRef.current.getModel()
      if (model) window.monaco?.editor.setModelLanguage(model, lang)
    }
  }, [lang])

  // Sync read-only state
  useEffect(() => {
    editorRef.current?.updateOptions({ readOnly: readOnly || false })
  }, [readOnly])

  // Sync theme
  useEffect(() => {
    const observer = new MutationObserver(() => {
      window.monaco?.editor.setTheme(document.documentElement.className === 'dark' ? 'vs-dark' : 'vs')
    })
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
    return () => observer.disconnect()
  }, [])

  // Sync fallback textarea
  useEffect(() => {
    if (loadFailed && textareaRef.current && textareaRef.current.value !== value) {
      textareaRef.current.value = value
    }
  }, [value, loadFailed])

  return { containerRef, textareaRef, loading, loadFailed, lang }
}
