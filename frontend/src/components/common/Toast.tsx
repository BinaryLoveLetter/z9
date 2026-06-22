import { useState, useEffect, useCallback } from 'react'
import { parseJSON } from '../../utils/storage'
import { useChatStore } from '../../store/chatStore'
import { api } from '../../services/api'
import { abortCurrentStream } from '../../services/streamRegistry'
import { t } from '../../i18n'

interface ToastItem {
  id: number
  message: string
  type: 'info' | 'success' | 'error' | 'undo'
  onUndo?: () => void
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
      setToasts((prev) => prev.filter((item) => item.id !== id))
    }, 3000)
  }, [])

  useEffect(() => {
    const handler = (e: Event) => {
      const detail = (e as CustomEvent).detail
      const parsed = typeof detail === 'string'
        ? parseJSON<{ message?: string; type?: 'info' | 'success' | 'error' }>(detail, {})
        : {}
      if (parsed.message) addToast(parsed.message, parsed.type || 'info')
      else addToast(typeof detail === 'string' ? detail : '', 'info')
    }
    const undoHandler = (e: Event) => {
      const preview = (e as CustomEvent).detail || ''
      const id = ++toastId
      setToasts((prev) => [...prev.slice(-4), {
        id,
        message: t('toast.sent', { preview }),
        type: 'undo',
        onUndo: () => {
          const recalled = useChatStore.getState().recallLastUserMessage()
          if (recalled) {
            useChatStore.getState().setInput(recalled)
            useChatStore.getState().setRunning(false)
            useChatStore.getState().setStreaming(false)
            // 中止当前请求（SSE 流 + 后端任务）
            abortCurrentStream()
            const { curReq } = useChatStore.getState()
            if (curReq) {
              api.post('/abort', { request_id: curReq }).catch(() => {})
              useChatStore.getState().setCurReq(null)
            }
          }
          setToasts((prev) => prev.filter((item) => item.id !== id))
        },
      }])
      setTimeout(() => setToasts((prev) => prev.filter((item) => item.id !== id)), 5000)
    }
    document.addEventListener('alaric-toast', handler)
    document.addEventListener('alaric-toast-undo', undoHandler)
    return () => {
      document.removeEventListener('alaric-toast', handler)
      document.removeEventListener('alaric-toast-undo', undoHandler)
    }
  }, [addToast])

  if (toasts.length === 0) return null

  const colors = {
    info: { bg: 'var(--accent)', text: '#fff' },
    success: { bg: 'var(--green)', text: '#fff' },
    error: { bg: 'var(--red)', text: '#fff' },
    undo: { bg: 'var(--bg3)', text: 'var(--text)' },
  }

  return (
    <div className="fixed top-12 right-4 z-[100] flex flex-col gap-2 pointer-events-none">
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className="px-3 py-2 rounded-lg text-xs font-medium shadow-lg animate-fade-in pointer-events-auto flex items-center gap-2"
          style={{ background: colors[toast.type].bg, color: colors[toast.type].text }}
        >
          <span className="flex-1">{toast.message}</span>
          {toast.onUndo && (
            <button
              type="button"
              onClick={toast.onUndo}
              className="px-2 py-0.5 rounded text-xs font-bold shrink-0"
              style={{ background: 'var(--accent)', color: '#fff' }}
            >
              {t('toast.undo')}
            </button>
          )}
        </div>
      ))}
    </div>
  )
}
