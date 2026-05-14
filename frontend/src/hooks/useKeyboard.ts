import { useEffect } from 'react'
import { useSettingsStore } from '../store/settingsStore'
import { useChatStore } from '../store/chatStore'

export function useKeyboardShortcuts() {
  useEffect(() => {
    function handler(e: KeyboardEvent) {
      const tag = (document.activeElement?.tagName || '').toLowerCase()
      const isInput = tag === 'input' || tag === 'textarea' || tag === 'select'

      // Escape: close all popups/panels (works anywhere)
      if (e.key === 'Escape') {
        document.dispatchEvent(new CustomEvent('alaric-close-all'))
        return
      }

      // Question mark: help (only when not in input)
      if (e.key === '?' && !e.ctrlKey && !e.metaKey && !isInput) {
        document.dispatchEvent(new CustomEvent('alaric-toggle-help'))
        return
      }

      // ctrl/cmd shortcuts
      const mod = e.ctrlKey || e.metaKey

      if (mod && e.key === 'k') {
        e.preventDefault()
        document.dispatchEvent(new CustomEvent('alaric-open-command-center'))
        return
      }

      if (mod && e.key === 'n') {
        e.preventDefault()
        document.dispatchEvent(new CustomEvent('alaric-new-session'))
        return
      }

      if (mod && e.key === 'j') {
        e.preventDefault()
        useSettingsStore.getState().toggleTerminal()
        return
      }

      if (mod && e.key === 'i') {
        e.preventDefault()
        useSettingsStore.getState().toggleInspector()
        return
      }

      if (mod && e.key === 'Enter' && isInput) {
        e.preventDefault()
        document.dispatchEvent(new CustomEvent('alaric-send-message'))
        return
      }

      // Ctrl+Shift+C: copy last assistant message
      if (mod && e.shiftKey && e.key === 'C') {
        e.preventDefault()
        const msgs = useChatStore.getState().messages
        for (let i = msgs.length - 1; i >= 0; i--) {
          if (msgs[i].role === 'assistant' && msgs[i].content) {
            navigator.clipboard.writeText(msgs[i].content).catch(() => {})
            document.dispatchEvent(new CustomEvent('alaric-toast', { detail: '已复制到剪贴板' }))
            return
          }
        }
      }
    }

    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  }, [])
}
