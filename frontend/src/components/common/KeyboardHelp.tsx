import { useState, useEffect } from 'react'
import { X } from 'lucide-react'
import { useTranslation, type TranslationKey } from '../../i18n'

const shortcuts = [
  { keys: 'Ctrl + K', descKey: 'help.cmdPalette' },
  { keys: 'Ctrl + N', descKey: 'help.newSession' },
  { keys: 'Ctrl + I', descKey: 'help.toggleInspector' },
  { keys: 'Ctrl + J', descKey: 'help.toggleTerminal' },
  { keys: 'Ctrl + Enter', descKey: 'help.send' },
  { keys: 'Shift + Enter', descKey: 'help.newline' },
  { keys: '?', descKey: 'help.showHelp' },
  { keys: 'Escape', descKey: 'help.close' },
] satisfies Array<{ keys: string; descKey: TranslationKey }>

export default function KeyboardHelp() {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === '?' && !e.ctrlKey && !e.metaKey && document.activeElement?.tagName !== 'INPUT' && document.activeElement?.tagName !== 'TEXTAREA') {
        setOpen((v) => !v)
      }
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  }, [])

  if (!open) return null

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center modal-overlay" style={{ background: 'rgba(0,0,0,0.5)' }} onClick={() => setOpen(false)}>
      <div className="w-[420px] rounded-xl overflow-hidden shadow-2xl" style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }} onClick={(e) => e.stopPropagation()}>
        <div className="flex items-center justify-between px-4 py-3 border-b" style={{ borderColor: 'var(--border)' }}>
          <span className="text-sm font-medium" style={{ color: 'var(--text)' }}>{t('help.title')}</span>
          <button onClick={() => setOpen(false)} style={{ color: 'var(--text2)' }}><X size={16} /></button>
        </div>
        <div className="p-4 space-y-2">
          {shortcuts.map(({ keys, descKey }) => (
            <div key={keys} className="flex items-center justify-between text-sm">
              <span style={{ color: 'var(--text2)' }}>{t(descKey)}</span>
              <kbd className="px-2 py-0.5 rounded text-xs" style={{ background: 'var(--bg3)', color: 'var(--accent)', fontFamily: 'var(--font-mono)' }}>
                {keys}
              </kbd>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
