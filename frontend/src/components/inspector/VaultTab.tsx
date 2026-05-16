import { useState, useEffect } from 'react'
import { Key, Shield } from 'lucide-react'
import { api } from '../../services/api'

interface VaultEntry {
  provider: string
  env_var_name: string
  status: string
  source: string
}

export default function VaultTab() {
  const [entries, setEntries] = useState<VaultEntry[]>([])
  const [health, setHealth] = useState({ total: 0, loaded: 0, missing: 0 })

  useEffect(() => {
    api.get<{ entries?: VaultEntry[] }>('/vault/entries').then((d) => {
      if (d.entries) setEntries(d.entries)
    }).catch(() => {})
    api.get<{ total: number; loaded: number; missing: number }>('/vault/health').then(setHealth).catch(() => {})
  }, [])

  const isLoaded = (status: string) => status === 'loaded' || status === 'resolved'

  return (
    <div className="p-2">
      <div className="text-xs font-medium mb-2" style={{ color: 'var(--text)' }}>
        <Key size={12} className="inline mr-1" />凭证管理
      </div>
      <div className="flex gap-2 mb-2 text-xs" style={{ color: 'var(--text2)' }}>
        <span className="px-1.5 py-0.5 rounded" style={{ background: 'var(--bg3)' }}>总计 {health.total}</span>
        <span className="px-1.5 py-0.5 rounded" style={{ background: 'var(--bg3)', color: 'var(--green)' }}>已加载 {health.loaded}</span>
        {health.missing > 0 && <span className="px-1.5 py-0.5 rounded" style={{ background: 'var(--bg3)', color: 'var(--red)' }}>缺失 {health.missing}</span>}
      </div>
      {entries.length === 0 && <div className="text-xs" style={{ color: 'var(--text2)' }}>暂无凭证</div>}
      {entries.map((e, i) => (
        <div key={i} className="flex items-center gap-2 py-1.5 px-2 rounded mb-0.5" style={{ background: 'var(--bg3)' }}>
          <Shield size={12} style={{ color: isLoaded(e.status) ? 'var(--green)' : 'var(--red)' }} />
          <div className="flex-1 min-w-0">
            <div className="text-xs" style={{ color: 'var(--text)' }}>{e.provider}</div>
            <div className="text-xs" style={{ color: 'var(--text2)' }}>{e.env_var_name}: {e.status} ({e.source})</div>
          </div>
        </div>
      ))}
    </div>
  )
}
