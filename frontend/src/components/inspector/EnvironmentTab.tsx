import { useState, useEffect } from 'react'
import { Shield, Check } from 'lucide-react'
import { api } from '../../services/api'

interface EnvProfile {
  id: string
  name: string
  sandbox_level: string
  active: boolean
}

export default function EnvironmentTab() {
  const [profiles, setProfiles] = useState<EnvProfile[]>([])
  const [activeId, setActiveId] = useState('')
  const [loaded, setLoaded] = useState(false)

  useEffect(() => {
    const timer = setTimeout(() => {
      api.get<{ profiles?: EnvProfile[] }>('/environment/profiles').then((d) => {
        if (d.profiles) setProfiles(d.profiles)
      }).catch(() => {})
      // /environment/active returns {profile: {id, ...}, default: bool}
      api.get<{ profile?: { id: string } }>('/environment/active').then((d) => {
        if (d.profile?.id) setActiveId(d.profile.id)
      }).catch(() => {})
      setLoaded(true)
    }, 0)
    return () => clearTimeout(timer)
  }, [])

  const activate = async (id: string) => {
    try {
      await api.post('/environment/activate', { profile_id: id })
      setActiveId(id)
    } catch { /* */ }
  }

  return (
    <div className="p-2">
      <div className="text-xs font-medium mb-2" style={{ color: 'var(--text)' }}>
        <Shield size={12} className="inline mr-1" />环境配置
      </div>
      {loaded && profiles.length === 0 && <div className="text-xs" style={{ color: 'var(--text2)' }}>暂无环境配置</div>}
      {profiles.map((p) => (
        <div key={p.id} className="flex items-center gap-2 py-1.5 px-2 rounded mb-0.5" style={{ background: p.id === activeId ? 'var(--accent)' : 'var(--bg3)', color: p.id === activeId ? '#fff' : 'var(--text)' }}>
          <Shield size={12} />
          <div className="flex-1 min-w-0">
            <div className="text-xs">{p.name}</div>
            <div className="text-xs opacity-70">{p.sandbox_level}</div>
          </div>
          {p.id === activeId ? (
            <Check size={12} />
          ) : (
            <button onClick={() => activate(p.id)} className="text-xs px-2 py-0.5 rounded" style={{ background: 'var(--bg)', color: 'var(--accent)' }}>启用</button>
          )}
        </div>
      ))}
    </div>
  )
}
