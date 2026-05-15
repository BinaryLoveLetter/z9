import { useState, useEffect } from 'react'
import { Search, Sun, Moon, Settings, Menu, PanelRight, Maximize2, Minimize2 } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import { useChatStore } from '../../store/chatStore'
import { t } from '../../i18n'
import SettingsPanel from '../settings/SettingsPanel'

export default function Header() {
  const theme = useSettingsStore((s) => s.theme)
  const zenMode = useSettingsStore((s) => s.zenMode)
  const toggleTheme = useSettingsStore((s) => s.toggleTheme)
  const toggleZenMode = useSettingsStore((s) => s.toggleZenMode)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const setMobileSidebarOpen = useSettingsStore((s) => s.setMobileSidebarOpen)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const [settingsOpen, setSettingsOpen] = useState(false)

  useEffect(() => {
    const handler = () => setSettingsOpen(true)
    document.addEventListener('alaric-open-settings', handler)
    return () => document.removeEventListener('alaric-open-settings', handler)
  }, [])

  return (
    <header className="h-11 flex items-center justify-between px-3 border-b shrink-0"
      style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <div className="flex items-center gap-3">
        {isMobile && (
          <button
            onClick={() => setMobileSidebarOpen(true)}
            className="p-1 rounded transition-colors"
            style={{ color: 'var(--text2)' }}
            title={t('sidebar.sessions')}
          >
            <Menu size={18} />
          </button>
        )}
        {/* Logo */}
        <svg width="22" height="22" viewBox="0 0 64 64" fill="none" className="shrink-0">
          <path d="M32 3 L33.5 11 L41.5 12 L33.5 13 L32 21 L30.5 13 L22.5 12 L30.5 11 Z" fill="#a371f7" opacity="0.9"/>
          <line x1="14" y1="57" x2="29" y2="20" stroke="#58a6ff" strokeWidth="5" strokeLinecap="round"/>
          <line x1="50" y1="57" x2="35" y2="20" stroke="#58a6ff" strokeWidth="5" strokeLinecap="round"/>
          <line x1="22" y1="42" x2="36" y2="42" stroke="#58a6ff" strokeWidth="4" strokeLinecap="round"/>
          <polyline points="36,42 42,45 36,48" stroke="#58a6ff" strokeWidth="3.5" strokeLinecap="round" strokeLinejoin="round"/>
        </svg>
        <span className="text-sm font-bold tracking-wide" style={{ color: 'var(--accent)' }}>
          Alaric
        </span>
        {!isMobile && (
          <button
            className="flex items-center gap-1.5 px-2 py-1 rounded text-xs transition-colors"
            style={{ background: 'var(--bg3)', color: 'var(--text2)' }}
            onClick={() => document.dispatchEvent(new CustomEvent('alaric-open-command-center'))}
          >
            <Search size={12} />
            <span>Ctrl+K</span>
          </button>
        )}
      </div>
      <div className="flex items-center gap-2">
        <StatusDot />
        {!isMobile && (
          <span className="text-xs px-2 py-0.5 rounded-full" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
            deepseek-v4-pro
          </span>
        )}
        {isMobile && (
          <button
            onClick={() => setMobileInspectorOpen(true)}
            className="p-1 rounded transition-colors"
            style={{ color: 'var(--text2)' }}
            title="检查器"
          >
            <PanelRight size={18} />
          </button>
        )}
        <button
          onClick={() => setSettingsOpen(true)}
          className="p-1 rounded transition-colors hover:opacity-80"
          style={{ color: 'var(--text2)' }}
          title="设置"
        >
          <Settings size={14} />
        </button>
        <button onClick={toggleZenMode} className="p-1 rounded transition-colors hover:opacity-80"
          style={{ color: zenMode ? 'var(--accent)' : 'var(--text2)' }} title={zenMode ? '退出 Zen 模式 (Ctrl+Z)' : 'Zen 模式 (Ctrl+Z)'}>
          {zenMode ? <Minimize2 size={14} /> : <Maximize2 size={14} />}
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
  const running = useChatStore((s) => s.running)
  return (
    <span
      className="w-2 h-2 rounded-full transition-colors"
      style={{ background: running ? 'var(--accent)' : 'var(--green)' }}
      title={running ? '运行中' : '空闲'}
    />
  )
}
