import { useState, useEffect, useCallback } from 'react'
import { Plug, CheckCircle, XCircle, Wrench, Plus, RefreshCw, Link } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation } from '../../i18n'
import { appPrompt } from '../common/AppDialog'
import Skeleton from '../common/Skeleton'

interface MCPServerInfo {
  name: string
  transport: string
  status: string
  tool_count: number
  resource_count: number
  error?: string
  tools?: string[]
}

interface MCPStatus {
  configured: number
  connected: number
  tool_count: number
  servers: MCPServerInfo[]
}

export default function MCPTab() {
  const { t } = useTranslation()
  const [status, setStatus] = useState<MCPStatus | null>(null)
  const [loading, setLoading] = useState(false)
  const [expanded, setExpanded] = useState<Set<string>>(new Set())

  const load = useCallback(() => {
    setLoading(true)
    api.get<{ mcp?: MCPStatus }>('/status').then((data) => {
      if (data.mcp) setStatus(data.mcp)
    }).catch((err) => { console.warn('[MCPTab] 加载 MCP 状态失败', err) }).finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    const timer = setTimeout(load, 0)
    return () => clearTimeout(timer)
  }, [load])

  const toggle = (name: string) => {
    setExpanded((prev) => {
      const next = new Set(prev)
      if (next.has(name)) next.delete(name); else next.add(name)
      return next
    })
  }

  const addServer = async () => {
    const name = await appPrompt(t('mcp.namePrompt'), t('mcp.add'))
    if (!name) return
    const url = await appPrompt('MCP Server URL (HTTP) or leave empty for stdio', 'URL (optional)')
    const command = !url ? await appPrompt('Command to start MCP server (e.g. npx -y @anthropic/mcp-filesystem)', 'Command') : ''
    if (!url && !command) return
    try {
      await api.post('/mcp/add', { name, url: url || undefined, command: command || undefined })
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: `Added MCP server: ${name}` }))
      load()
    } catch (err) {
      console.warn('[MCPTab] 添加 MCP 服务器失败', err)
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: 'Failed to add MCP server' }))
    }
  }

  const removeServer = async (name: string) => {
    try {
      await api.post('/mcp/remove', { name })
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: `Removed MCP server: ${name}` }))
      load()
    } catch (err) {
      console.warn('[MCPTab] 删除 MCP 服务器失败', err)
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: 'Failed to remove MCP server' }))
    }
  }

  const toggleServer = async (name: string, enabled: boolean) => {
    try {
      await api.post('/mcp/toggle', { name, enabled })
      load()
    } catch (err) {
      console.warn('[MCPTab] 切换 MCP 服务器状态失败', err)
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: 'Failed to toggle MCP server' }))
    }
  }

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="flex items-center justify-between px-2 pt-2 pb-1">
        <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
          <Plug size={13} style={{ color: 'var(--accent)' }} />
          {t('mcp.title')}
        </div>
        <button type="button" aria-label={t('mcp.refresh')} onClick={load} className="p-0.5 rounded transition-colors" style={{ color: 'var(--text2)' }} title={t('mcp.refresh')}>
          <RefreshCw size={12} />
        </button>
      </div>

      {/* Summary bar */}
      {status && (
        <div className="flex items-center gap-2 px-2 pb-2 text-xs" style={{ color: 'var(--text2)' }}>
          <span style={{ color: 'var(--green)' }}>
            <CheckCircle size={10} className="inline mr-0.5" />
            {status.connected}
          </span>
          <span>/</span>
          <span>{status.configured} {t('mcp.configured')}</span>
          <span className="ml-auto">{status.tool_count} {t('mcp.toolsAvailable')}</span>
        </div>
      )}

      {/* Server list */}
      <div className="flex-1 overflow-y-auto px-2 pb-2">
        {loading && <Skeleton lines={2} />}
        {!loading && (!status || status.servers.length === 0) && (
          <div className="text-xs text-center py-6" style={{ color: 'var(--text2)' }}>
            <Plug size={24} className="mx-auto mb-2 opacity-30" />
            <p>{t('mcp.empty')}</p>
            <p className="opacity-50 mt-1">{t('mcp.emptyHint')}</p>
          </div>
        )}

        {status?.servers.map((srv) => {
          const isConnected = srv.status === 'connected'
          const isExpanded = expanded.has(srv.name)
          return (
            <div key={srv.name} className="rounded-lg mb-1.5 overflow-hidden"
              style={{ background: 'var(--bg3)' }}>
              <button type="button" aria-expanded={isExpanded} onClick={() => toggle(srv.name)} className="w-full flex items-center gap-2 px-2.5 py-2 text-left text-xs transition-colors hover:opacity-90">
                {/* Status icon */}
                {isConnected
                  ? <CheckCircle size={12} style={{ color: 'var(--green)' }} />
                  : <XCircle size={12} style={{ color: 'var(--red)' }} />
                }
                {/* Name */}
                <span className="font-medium flex-1 truncate" style={{ color: 'var(--text)' }}>
                  {srv.name}
                </span>
                {/* Transport badge */}
                <span className="text-xs px-1.5 py-0.5 rounded shrink-0"
                  style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: '10px' }}>
                  {srv.transport || 'stdio'}
                </span>
                {/* Tool count */}
                <span className="shrink-0" style={{ color: 'var(--text2)' }}>
                  <Wrench size={10} className="inline mr-0.5" />
                  {srv.tool_count}
                </span>
              </button>

              {/* Expanded details */}
              {isExpanded && (
                <div className="px-2.5 pb-2 text-xs"
                  style={{ borderTop: '1px solid var(--border)', color: 'var(--text2)' }}>
                  {srv.error && (
                    <div className="mt-1.5 px-2 py-1 rounded text-xs"
                      style={{ background: 'rgba(248,81,73,0.08)', color: 'var(--red)' }}>
                      {srv.error}
                    </div>
                  )}
                  {srv.tools && srv.tools.length > 0 && (
                    <div className="mt-1.5">
                      <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>{t('mcp.availableTools')}</div>
                      <div className="flex flex-wrap gap-1">
                        {srv.tools.map((t) => (
                          <span key={t} className="text-xs px-1.5 py-0.5 rounded"
                            style={{ background: 'var(--bg)', color: 'var(--accent)', fontSize: '10px' }}>
                            {t}
                          </span>
                        ))}
                      </div>
                    </div>
                  )}
                  {srv.resource_count > 0 && (
                    <div className="mt-1.5 flex items-center gap-1">
                      <Link size={10} />
                      <span>{srv.resource_count} {t('mcp.resources')}</span>
                    </div>
                  )}
                  <div className="mt-2 flex items-center gap-2">
                    <button
                      type="button"
                      aria-label={isConnected ? t('mcp.disable') : t('mcp.enable')}
                      aria-pressed={isConnected}
                      onClick={(e) => { e.stopPropagation(); toggleServer(srv.name, !isConnected) }}
                      className="px-2 py-1 rounded text-xs transition-colors hover:opacity-80"
                      style={{ background: 'var(--bg)', color: isConnected ? 'var(--orange)' : 'var(--green)' }}
                    >
                      {isConnected ? t('mcp.disable') : t('mcp.enable')}
                    </button>
                    <button
                      type="button"
                      aria-label={t('mcp.remove')}
                      onClick={async (e) => { e.stopPropagation(); await removeServer(srv.name) }}
                      className="px-2 py-1 rounded text-xs transition-colors hover:opacity-80"
                      style={{ background: 'var(--bg)', color: 'var(--red)' }}
                    >
                      {t('mcp.remove')}
                    </button>
                  </div>
                </div>
              )}
            </div>
          )
        })}

        {/* Add button */}
        <button type="button" onClick={addServer}
          className="w-full flex items-center justify-center gap-1 py-2 rounded-lg text-xs border-dashed transition-colors hover:opacity-80"
          style={{ color: 'var(--text2)', border: '1px dashed var(--border)' }}>
          <Plus size={12} />
          {t('mcp.add')}
        </button>
      </div>
    </div>
  )
}
