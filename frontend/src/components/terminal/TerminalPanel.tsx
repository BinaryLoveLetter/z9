import { useEffect, useRef, useState, useCallback } from 'react'
import type { Terminal as ITerminal } from '@xterm/xterm'
import { X, RefreshCw } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import { readAuthToken } from '../../utils/storage'

export default function TerminalPanel() {
  const containerRef = useRef<HTMLDivElement>(null)
  const termRef = useRef<ITerminal | null>(null)
  const wsRef = useRef<WebSocket | null>(null)
  const dataDisposerRef = useRef<{ dispose: () => void } | null>(null)
  const reconnectRef = useRef<() => void>(() => {})
  const [connected, setConnected] = useState(false)
  const terminalVisible = useSettingsStore((s) => s.terminalVisible)
  const toggleTerminal = useSettingsStore((s) => s.toggleTerminal)

  const connect = useCallback(() => {
    if (!containerRef.current || !termRef.current) return
    const term = termRef.current

    // Close existing WebSocket
    wsRef.current?.close()

    const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${location.host}/api/terminal`
    const token = readAuthToken()

    try {
      const ws = token ? new WebSocket(wsUrl, [`alaric-token.${encodeURIComponent(token)}`]) : new WebSocket(wsUrl)
      wsRef.current = ws

      ws.onopen = () => {
        setConnected(true)
        term.writeln('\x1b[32mConnected\x1b[0m')
      }

      ws.onmessage = (event) => {
        if (typeof event.data === 'string') term.write(event.data)
        else if (event.data instanceof Blob) event.data.text().then((t: string) => term.write(t))
      }

      ws.onclose = () => {
        setConnected(false)
        term.writeln('\r\n\x1b[31mDisconnected — 3s 后自动重连…\x1b[0m')
        // Auto-reconnect after 3s
        setTimeout(() => {
          if (termRef.current && containerRef.current) reconnectRef.current()
        }, 3000)
      }

      ws.onerror = () => {
        setConnected(false)
        term.writeln('\r\n\x1b[31mConnection error — 5s 后自动重连…\x1b[0m')
        setTimeout(() => {
          if (termRef.current && containerRef.current) reconnectRef.current()
        }, 5000)
      }

      // Dispose old data listener before setting new one
      dataDisposerRef.current?.dispose()
      dataDisposerRef.current = term.onData((data: string) => {
        if (ws.readyState === WebSocket.OPEN) ws.send(data)
      })
    } catch {
      setConnected(false)
      term.writeln('\x1b[31mFailed to connect terminal\x1b[0m')
    }
  }, [])

  useEffect(() => {
    reconnectRef.current = connect
  }, [connect])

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

      termRef.current = term
      connect()
    }).catch(() => {
      if (containerRef.current) {
        containerRef.current.innerHTML = '<div style="color:var(--red);padding:12px;font-size:13px">终端模块加载失败，请检查网络连接后刷新页面</div>'
      }
    })
  }, [terminalVisible, connect])

  // Cleanup on hide or unmount
  useEffect(() => {
    if (!terminalVisible) {
      dataDisposerRef.current?.dispose()
      wsRef.current?.close()
      termRef.current?.dispose()
      termRef.current = null
      const timer = setTimeout(() => setConnected(false), 0)
      return () => clearTimeout(timer)
    }
    return () => {
      dataDisposerRef.current?.dispose()
      wsRef.current?.close()
      termRef.current?.dispose()
      termRef.current = null
    }
  }, [terminalVisible])

  if (!terminalVisible) return null

  return (
    <div className="fixed bottom-0 left-0 right-0 z-40 flex flex-col animate-slide-up"
      style={{ height: '300px', background: '#0d1117', borderTop: '1px solid var(--border)' }}>
      <div className="flex items-center justify-between px-3 py-1.5 text-xs shrink-0"
        style={{ background: 'var(--bg2)', color: 'var(--text2)', borderBottom: '1px solid var(--border)' }}>
        <div className="flex items-center gap-2">
          <span className="w-1.5 h-1.5 rounded-full" style={{ background: connected ? 'var(--green)' : 'var(--red)' }} />
          <span style={{ color: 'var(--text)' }}>Terminal</span>
          {!connected && (
            <button onClick={connect} className="flex items-center gap-1 px-2 py-0.5 rounded text-xs transition-colors"
              style={{ background: 'var(--accent)', color: '#fff' }}>
              <RefreshCw size={10} />
              Reconnect
            </button>
          )}
        </div>
        <button onClick={toggleTerminal} className="p-0.5 rounded transition-colors hover:opacity-80">
          <X size={14} />
        </button>
      </div>
      <div ref={containerRef} className="flex-1 overflow-hidden" />
    </div>
  )
}
