import { useState, useEffect, useCallback } from 'react'

interface ToastItem {
  id: number
  message: string
  type: 'info' | 'success' | 'error'
}

let toastId = 0

export function showToast(message: string, type: 'info' | 'success' | 'error' = 'info') {
  document.dispatchEvent(new CustomEvent('alaric-toast', { detail: JSON.stringify({ message, type }) }))
}

export default function ToastContainer() {
  const [toasts, setToasts] = useState<ToastItem[]>([])

  const addToast = useCallback((message: string, type: 'info' | 'success' | 'error') => {
    const id = ++toastId
    setToasts((prev) => [...prev.slice(-4), { id, message, type }])
    setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id))
    }, 3000)
  }, [])

  useEffect(() => {
    const handler = (e: Event) => {
      try {
        const { message, type } = JSON.parse((e as CustomEvent).detail)
        addToast(message, type)
      } catch {
        addToast((e as CustomEvent).detail || '', 'info')
      }
    }
    document.addEventListener('alaric-toast', handler)
    return () => document.removeEventListener('alaric-toast', handler)
  }, [addToast])

  if (toasts.length === 0) return null

  const colors = {
    info: { bg: 'var(--accent)', text: '#fff' },
    success: { bg: 'var(--green)', text: '#fff' },
    error: { bg: 'var(--red)', text: '#fff' },
  }

  return (
    <div className="fixed top-12 right-4 z-[100] flex flex-col gap-2 pointer-events-none">
      {toasts.map((t) => (
        <div
          key={t.id}
          className="px-3 py-2 rounded-lg text-xs font-medium shadow-lg animate-fade-in pointer-events-auto"
          style={{ background: colors[t.type].bg, color: colors[t.type].text }}
        >
          {t.message}
        </div>
      ))}
    </div>
  )
}
