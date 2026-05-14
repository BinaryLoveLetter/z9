import { useState } from 'react'
import { Search, Sun, Moon, Settings } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import SettingsPanel from '../settings/SettingsPanel'

export default function Header() {
  const theme = useSettingsStore((s) => s.theme)
  const toggleTheme = useSettingsStore((s) => s.toggleTheme)
  const [settingsOpen, setSettingsOpen] = useState(false)

  return (
    <header className="h-11 flex items-center justify-between px-3 border-b shrink-0"
      style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <div className="flex items-center gap-3">
        <span className="text-sm font-bold tracking-wide" style={{ color: 'var(--accent)' }}>
          Alaric
        </span>
        <button
          className="flex items-center gap-1.5 px-2 py-1 rounded text-xs transition-colors"
          style={{ background: 'var(--bg3)', color: 'var(--text2)' }}
          onClick={() => document.dispatchEvent(new CustomEvent('alaric-open-command-center'))}
        >
          <Search size={12} />
          <span>Ctrl+K</span>
        </button>
      </div>
      <div className="flex items-center gap-2">
        <StatusDot />
        <span className="text-xs px-2 py-0.5 rounded-full" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
          deepseek-v4-pro
        </span>
        <button
          onClick={() => setSettingsOpen(true)}
          className="p-1 rounded transition-colors hover:opacity-80"
          style={{ color: 'var(--text2)' }}
          title="设置"
        >
          <Settings size={14} />
        </button>
        <button
          onClick={toggleTheme}
          className="p-1 rounded transition-colors hover:opacity-80"
          style={{ color: 'var(--text2)' }}
          title="切换主题"
        >
          {theme === 'dark' ? <Sun size={14} /> : <Moon size={14} />}
        </button>
      </div>
      {settingsOpen && <SettingsPanel onClose={() => setSettingsOpen(false)} />}
    </header>
  )
}

function StatusDot() {
  return (
    <span
      className="w-2 h-2 rounded-full transition-colors"
      style={{ background: 'var(--green)' }}
      title="已连接"
    />
  )
}
