import { useState, useEffect, useCallback } from 'react'
import { AlertTriangle, Check, X } from 'lucide-react'
import { t } from '../../i18n'

export type DialogType = 'confirm' | 'prompt' | 'alert'

interface DialogOptions {
  title: string
  message: string
  type?: DialogType
  placeholder?: string
  defaultValue?: string
  confirmLabel?: string
  cancelLabel?: string
  thirdLabel?: string
  danger?: boolean
}

interface DialogState extends DialogOptions {
  id: number
  resolve: (value: string | boolean) => void
}

let dialogId = 0
let showDialogFn: ((opts: DialogOptions) => Promise<string | boolean>) | null = null

// Global function to show a dialog (replaces window.confirm / window.prompt)
export function showDialog(opts: DialogOptions): Promise<string | boolean> {
  return showDialogFn?.(opts) ?? Promise.resolve(false)
}

// Convenience wrappers
export function appConfirm(message: string, title = t('dialog.confirmTitle')): Promise<boolean> {
  return showDialog({ title, message, type: 'confirm' }) as Promise<boolean>
}

export function appPrompt(message: string, title = t('dialog.promptTitle'), defaultValue = ''): Promise<string> {
  return showDialog({ title, message, type: 'prompt', defaultValue }) as Promise<string>
}

export function appAlert(message: string, title = t('dialog.alertTitle')): Promise<boolean> {
  return showDialog({ title, message, type: 'alert' }) as Promise<boolean>
}

export default function AppDialogContainer() {
  const [dialogs, setDialogs] = useState<DialogState[]>([])

  const show = useCallback((opts: DialogOptions): Promise<string | boolean> => {
    return new Promise((resolve) => {
      const id = ++dialogId
      setDialogs((prev) => [...prev, { ...opts, id, resolve }])
    })
  }, [])

  useEffect(() => {
    showDialogFn = show
    return () => { showDialogFn = null }
  }, [show])

  const dismiss = (id: number, value: string | boolean) => {
    setDialogs((prev) => {
      const dialog = prev.find((d) => d.id === id)
      if (dialog) dialog.resolve(value)
      return prev.filter((d) => d.id !== id)
    })
  }

  if (dialogs.length === 0) return null

  return (
    <>
      {dialogs.map((d) => (
        <div key={d.id} className="fixed inset-0 z-[150] flex items-center justify-center"
          style={{ background: 'rgba(0,0,0,0.5)' }}
          onClick={() => d.type !== 'prompt' && !d.danger && dismiss(d.id, false)}>
          <div className="w-[400px] max-w-[90vw] rounded-xl overflow-hidden shadow-2xl"
            role="dialog"
            aria-modal="true"
            aria-labelledby={`dialog-title-${d.id}`}
            style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }}
            onClick={(e) => e.stopPropagation()}>
            {/* Header */}
            <div className="flex items-center gap-2 px-4 py-3 border-b" style={{ borderColor: 'var(--border)' }}>
              {d.danger && <AlertTriangle size={16} style={{ color: 'var(--red)' }} />}
              <span id={`dialog-title-${d.id}`} className="text-sm font-medium flex-1" style={{ color: 'var(--text)' }}>{d.title}</span>
              <button type="button" aria-label={d.cancelLabel || t('dialog.cancel')} onClick={() => dismiss(d.id, false)} className="p-0.5 rounded" style={{ color: 'var(--text2)' }}>
                <X size={14} />
              </button>
            </div>

            {/* Body */}
            <div className="px-4 py-3">
              <div className="text-sm whitespace-pre-wrap break-words max-h-[50vh] overflow-y-auto" style={{ color: 'var(--text2)' }}>{d.message}</div>
              {d.type === 'prompt' && (
                <input
                  autoFocus
                  defaultValue={d.defaultValue || ''}
                  placeholder={d.placeholder}
                  aria-label={d.placeholder || d.title}
                  className="w-full mt-3 px-3 py-1.5 rounded text-sm border-none outline-none"
                  style={{ background: 'var(--bg3)', color: 'var(--text)' }}
                  id={`dialog-input-${d.id}`}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      dismiss(d.id, (e.target as HTMLInputElement).value)
                    }
                  }}
                />
              )}
            </div>

            {/* Footer */}
            <div className="flex items-center justify-end gap-2 px-4 py-3 border-t" style={{ borderColor: 'var(--border)' }}>
              {d.type !== 'alert' && (
                <button
                  type="button"
                  onClick={() => dismiss(d.id, false)}
                  className="px-4 py-1.5 rounded text-xs transition-colors"
                  style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
                  {d.cancelLabel || t('dialog.cancel')}
                </button>
              )}
              {d.thirdLabel && (
                <button
                  type="button"
                  onClick={() => dismiss(d.id, 'third')}
                  className="px-4 py-1.5 rounded text-xs font-medium transition-colors"
                  style={{ background: 'var(--orange)', color: '#fff' }}>
                  {d.thirdLabel}
                </button>
              )}
              {d.type === 'prompt' ? (
                <button
                  type="button"
                  onClick={() => {
                    const input = document.getElementById(`dialog-input-${d.id}`) as HTMLInputElement
                    dismiss(d.id, input?.value || '')
                  }}
                  className="flex items-center gap-1 px-4 py-1.5 rounded text-xs font-medium transition-colors"
                  style={{ background: d.danger ? 'var(--red)' : 'var(--accent)', color: '#fff' }}>
                  <Check size={12} />
                  {d.confirmLabel || t('dialog.confirm')}
                </button>
              ) : (
                <button
                  type="button"
                  onClick={() => dismiss(d.id, true)}
                  className="flex items-center gap-1 px-4 py-1.5 rounded text-xs font-medium transition-colors"
                  style={{ background: d.danger ? 'var(--red)' : 'var(--accent)', color: '#fff' }}>
                  <Check size={12} />
                  {d.confirmLabel || t('dialog.confirm')}
                </button>
              )}
            </div>
          </div>
        </div>
      ))}
    </>
  )
}
