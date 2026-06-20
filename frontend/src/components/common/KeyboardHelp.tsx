import { useState, useEffect } from 'react'
import { X } from 'lucide-react'
import { useTranslation } from '../../i18n'
import { fixedShortcuts, formatShortcut, shortcutActions, useShortcutConfig } from '../../utils/shortcuts'

export default function KeyboardHelp() {
  const { t } = useTranslation()
  const shortcuts = useShortcutConfig()
  const [open, setOpen] = useState(false)

  useEffect(() => {
    const toggleHandler = () => setOpen((v) => !v)
    const handler = (e: KeyboardEvent) => {
      if (e.key === '?' && !e.ctrlKey && !e.metaKey && document.activeElement?.tagName !== 'INPUT' && document.activeElement?.tagName !== 'TEXTAREA') {
        setOpen((v) => !v)
      }
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('alaric-toggle-help', toggleHandler)
    document.addEventListener('keydown', handler)
    return () => {
      document.removeEventListener('alaric-toggle-help', toggleHandler)
      document.removeEventListener('keydown', handler)
    }
  }, [])

  if (!open) return null

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center modal-overlay" style={{ background: 'rgba(0,0,0,0.5)' }} onClick={() => setOpen(false)}>
      <div className="w-[420px] rounded-xl overflow-hidden shadow-2xl" role="dialog" aria-modal="true" aria-labelledby="keyboard-help-title" style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }} onClick={(e) => e.stopPropagation()}>
        <div className="flex items-center justify-between px-4 py-3 border-b" style={{ borderColor: 'var(--border)' }}>
          <span id="keyboard-help-title" className="text-sm font-medium" style={{ color: 'var(--text)' }}>{t('help.title')}</span>
          <button type="button" aria-label={t('dialog.cancel')} title={t('dialog.cancel')} onClick={() => setOpen(false)} style={{ color: 'var(--text2)' }}><X size={16} /></button>
        </div>
        <div className="p-4 space-y-2">
          {shortcutActions.map(({ id, labelKey }) => (
            <div key={id} className="flex items-center justify-between text-sm">
              <span style={{ color: 'var(--text2)' }}>{t(labelKey)}</span>
              <kbd className="px-2 py-0.5 rounded text-xs" style={{ background: 'var(--bg3)', color: 'var(--accent)', fontFamily: 'var(--font-mono)' }}>
                {formatShortcut(shortcuts[id], ' + ')}
              </kbd>
            </div>
          ))}
          {fixedShortcuts.map(({ id, binding, labelKey }) => (
            <div key={id} className="flex items-center justify-between text-sm">
              <span style={{ color: 'var(--text2)' }}>{t(labelKey)}</span>
              <kbd className="px-2 py-0.5 rounded text-xs" style={{ background: 'var(--bg3)', color: 'var(--accent)', fontFamily: 'var(--font-mono)' }}>
                {formatShortcut(binding, ' + ')}
              </kbd>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
