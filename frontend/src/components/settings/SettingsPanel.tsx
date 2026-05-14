import { useState } from 'react'
import { X, Key, Monitor, Zap, Save } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'

interface SettingsPanelProps {
  onClose: () => void
}

export default function SettingsPanel({ onClose }: SettingsPanelProps) {
  const theme = useSettingsStore((s) => s.theme)
  const toggleTheme = useSettingsStore((s) => s.toggleTheme)
  const [apiToken, setApiToken] = useState(localStorage.getItem('alaric_token') || '')
  const [saved, setSaved] = useState(false)

  const save = () => {
    if (apiToken) {
      localStorage.setItem('alaric_token', apiToken)
    } else {
      localStorage.removeItem('alaric_token')
    }
    setSaved(true)
    setTimeout(() => setSaved(false), 2000)
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center" style={{ background: 'rgba(0,0,0,0.5)' }} onClick={onClose}>
      <div className="w-[480px] max-h-[80vh] rounded-xl overflow-hidden shadow-2xl" style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }} onClick={(e) => e.stopPropagation()}>
        <div className="flex items-center justify-between px-4 py-3 border-b" style={{ borderColor: 'var(--border)' }}>
          <span className="text-sm font-medium" style={{ color: 'var(--text)' }}>设置</span>
          <button onClick={onClose} style={{ color: 'var(--text2)' }}><X size={16} /></button>
        </div>

        <div className="p-4 space-y-4 overflow-y-auto max-h-[60vh]">
          {/* Theme */}
          <section>
            <div className="flex items-center gap-2 mb-2 text-xs font-medium" style={{ color: 'var(--text)' }}>
              <Monitor size={14} />
              外观
            </div>
            <div className="flex items-center gap-2">
              <button
                onClick={() => theme !== 'dark' && toggleTheme()}
                className="flex-1 px-3 py-2 rounded text-xs transition-colors"
                style={{
                  background: theme === 'dark' ? 'var(--accent)' : 'var(--bg3)',
                  color: theme === 'dark' ? '#fff' : 'var(--text2)',
                }}
              >深色</button>
              <button
                onClick={() => theme !== 'light' && toggleTheme()}
                className="flex-1 px-3 py-2 rounded text-xs transition-colors"
                style={{
                  background: theme === 'light' ? 'var(--accent)' : 'var(--bg3)',
                  color: theme === 'light' ? '#fff' : 'var(--text2)',
                }}
              >浅色</button>
            </div>
          </section>

          {/* API Token */}
          <section>
            <div className="flex items-center gap-2 mb-2 text-xs font-medium" style={{ color: 'var(--text)' }}>
              <Key size={14} />
              API Token
            </div>
            <input
              type="password"
              value={apiToken}
              onChange={(e) => setApiToken(e.target.value)}
              placeholder="用于 Web 访问认证"
              className="w-full px-3 py-2 rounded text-xs border-none outline-none"
              style={{ background: 'var(--bg3)', color: 'var(--text)' }}
            />
            <div className="text-xs mt-1" style={{ color: 'var(--text2)' }}>
              设置后需在请求头携带 Authorization: Bearer 或 ?token=
            </div>
          </section>

          {/* Shortcuts */}
          <section>
            <div className="flex items-center gap-2 mb-2 text-xs font-medium" style={{ color: 'var(--text)' }}>
              <Zap size={14} />
              快捷键
            </div>
            <div className="space-y-1">
              {[
                ['Ctrl+K', '命令面板'],
                ['Ctrl+N', '新会话'],
                ['Ctrl+I', '切换检查器'],
                ['Ctrl+J', '切换终端'],
                ['Ctrl+Enter', '发送消息'],
                ['?', '键盘帮助'],
              ].map(([key, desc]) => (
                <div key={key} className="flex items-center justify-between text-xs">
                  <span style={{ color: 'var(--text2)' }}>{desc}</span>
                  <kbd className="px-2 py-0.5 rounded" style={{ background: 'var(--bg3)', color: 'var(--accent)', fontFamily: 'var(--font-mono)', fontSize: '11px' }}>{key}</kbd>
                </div>
              ))}
            </div>
          </section>
        </div>

        <div className="px-4 py-3 border-t flex items-center justify-between" style={{ borderColor: 'var(--border)' }}>
          <span className="text-xs" style={{ color: saved ? 'var(--green)' : 'transparent' }}>已保存</span>
          <button
            onClick={save}
            className="flex items-center gap-1.5 px-4 py-1.5 rounded text-xs font-medium transition-colors"
            style={{ background: 'var(--accent)', color: '#fff' }}
          >
            <Save size={12} />
            保存设置
          </button>
        </div>
      </div>
    </div>
  )
}
