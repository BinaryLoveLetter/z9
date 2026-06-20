import { useEffect, useRef, useState, useCallback } from 'react'
import type { Terminal as ITerminal } from '@xterm/xterm'
import { X, RefreshCw } from 'lucide-react'
import { useTranslation } from '../../i18n'
import { useSettingsStore } from '../../store/settingsStore'

export default function TerminalPanel() {
  const { t } = useTranslation()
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

    try {
      const ws = new WebSocket(wsUrl)
      wsRef.current = ws

      ws.onopen = () => {
        setConnected(true)
        term.writeln(`\x1b[32m${t('terminal.connected')}\x1b[0m`)
      }

      ws.onmessage = (event) => {
        if (typeof event.data === 'string') term.write(event.data)
        else if (event.data instanceof Blob) event.data.text().then((t: string) => term.write(t))
      }

      ws.onclose = () => {
        setConnected(false)
        term.writeln(`\r\n\x1b[31m${t('terminal.disconnectedAutoReconnect')}\x1b[0m`)
        // Auto-reconnect after 3s
        setTimeout(() => {
          if (termRef.current && containerRef.current) reconnectRef.current()
        }, 3000)
      }

      ws.onerror = () => {
        setConnected(false)
        term.writeln(`\r\n\x1b[31m${t('terminal.connectionErrorAutoReconnect')}\x1b[0m`)
        setTimeout(() => {
          if (termRef.current && containerRef.current) reconnectRef.current()
        }, 5000)
      }

      // Dispose old data listener before setting new one
      dataDisposerRef.current?.dispose()
      dataDisposerRef.current = term.onData((data: string) => {
        if (ws.readyState === WebSocket.OPEN) ws.send(data)
      })
    } catch (err) {
      console.warn('[TerminalPanel] WebSocket 连接失败', err)
      setConnected(false)
      term.writeln(`\x1b[31m${t('terminal.failedToConnect')}\x1b[0m`)
    }
  }, [t])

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
        containerRef.current.textContent = t('terminal.moduleLoadFailed')
      }
    })
  }, [terminalVisible, connect, t])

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
      role="region"
      aria-label={t('terminal.title')}
      style={{ height: '300px', background: '#0d1117', borderTop: '1px solid var(--border)' }}>
      <div className="flex items-center justify-between px-3 py-1.5 text-xs shrink-0"
        style={{ background: 'var(--bg2)', color: 'var(--text2)', borderBottom: '1px solid var(--border)' }}>
        <div className="flex items-center gap-2">
          <span
            className="w-1.5 h-1.5 rounded-full"
            role="status"
            aria-label={connected ? t('terminal.connected') : t('terminal.disconnected')}
            style={{ background: connected ? 'var(--green)' : 'var(--red)' }}
          />
          <span style={{ color: 'var(--text)' }}>{t('terminal.title')}</span>
          {!connected && (
            <button type="button" aria-label={t('terminal.reconnect')} onClick={connect} className="flex items-center gap-1 px-2 py-0.5 rounded text-xs transition-colors"
              style={{ background: 'var(--accent)', color: '#fff' }}>
              <RefreshCw size={10} />
              {t('terminal.reconnect')}
            </button>
          )}
        </div>
        <button type="button" aria-label={t('terminal.close')} title={t('terminal.close')} onClick={toggleTerminal} className="p-0.5 rounded transition-colors hover:opacity-80">
          <X size={14} />
        </button>
      </div>
      <div ref={containerRef} className="flex-1 overflow-hidden" />
    </div>
  )
}
