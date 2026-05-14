import { useEffect, useRef } from 'react'
import type { Terminal as ITerminal } from '@xterm/xterm'
import { X } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'

export default function TerminalPanel() {
  const containerRef = useRef<HTMLDivElement>(null)
  const termRef = useRef<ITerminal | null>(null)
  const wsRef = useRef<WebSocket | null>(null)
  const terminalVisible = useSettingsStore((s) => s.terminalVisible)
  const toggleTerminal = useSettingsStore((s) => s.toggleTerminal)

  useEffect(() => {
    if (!terminalVisible || !containerRef.current) return
    if (termRef.current) return

    // Lazy-load xterm.js at runtime (keeps main bundle small)
    import('@xterm/xterm').then(({ Terminal: TerminalClass }) => {
      if (!containerRef.current) return

      const term = new TerminalClass({
        theme: {
          background: '#0d1117',
          foreground: '#c9d1d9',
          cursor: '#58a6ff',
        },
        fontSize: 13,
        fontFamily: "Consolas, 'Courier New', monospace",
        cursorBlink: true,
        allowProposedApi: true,
      }) as ITerminal

      term.open(containerRef.current)
      term.writeln('\x1b[1;35mAlaric Terminal\x1b[0m')
      term.writeln('')

      // Connect WebSocket
      const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
      const wsUrl = `${protocol}//${location.host}/api/terminal`
      const token = localStorage.getItem('alaric_token') || ''

      try {
        const ws = new WebSocket(token ? `${wsUrl}?token=${encodeURIComponent(token)}` : wsUrl)
        wsRef.current = ws

        ws.onopen = () => term.writeln('\x1b[32mConnected\x1b[0m')

        ws.onmessage = (event) => {
          if (typeof event.data === 'string') term.write(event.data)
          else if (event.data instanceof Blob) event.data.text().then((t: string) => term.write(t))
        }

        ws.onclose = () => term.writeln('\r\n\x1b[31mDisconnected\x1b[0m')
        ws.onerror = () => term.writeln('\r\n\x1b[31mConnection error\x1b[0m')

        term.onData((data: string) => {
          if (ws.readyState === WebSocket.OPEN) ws.send(data)
        })
      } catch {
        term.writeln('\x1b[31mFailed to connect terminal\x1b[0m')
      }

      termRef.current = term
    })
  }, [terminalVisible])

  useEffect(() => () => {
    wsRef.current?.close()
    termRef.current?.dispose()
    termRef.current = null
  }, [])

  if (!terminalVisible) return null

  return (
    <div className="fixed bottom-0 left-0 right-0 z-40 flex flex-col"
      style={{ height: '300px', background: '#0d1117', borderTop: '1px solid var(--border)' }}>
      <div className="flex items-center justify-between px-3 py-1.5 text-xs shrink-0"
        style={{ background: 'var(--bg2)', color: 'var(--text2)', borderBottom: '1px solid var(--border)' }}>
        <span style={{ color: 'var(--text)' }}>Terminal</span>
        <button onClick={toggleTerminal} className="p-0.5 rounded transition-colors hover:opacity-80">
          <X size={14} />
        </button>
      </div>
      <div ref={containerRef} className="flex-1 overflow-hidden" />
    </div>
  )
}
