import { useEffect } from 'react'
import { useSettingsStore } from '../store/settingsStore'
import { useChatStore } from '../store/chatStore'
import { t } from '../i18n'

export function useKeyboardShortcuts() {
  useEffect(() => {
    function handler(e: KeyboardEvent) {
      const tag = (document.activeElement?.tagName || '').toLowerCase()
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

      // Ctrl+, → settings. Ctrl+Z → zen mode
      if (mod && e.key === ',') { e.preventDefault(); document.dispatchEvent(new CustomEvent('alaric-open-settings')); return }
      if (mod && e.key === 'z' && !e.shiftKey) { e.preventDefault(); useSettingsStore.getState().toggleZenMode(); return }

      if (mod && e.key === 'Enter') {
        // Skip if in modals or non-chat inputs (settings, command center, etc.)
        const parent = document.activeElement?.closest('.settings-panel, .modal-overlay')
        if ((tag === 'input' || tag === 'textarea') && parent) return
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
            document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('common.copiedToClipboard') }))
            return
          }
        }
      }
    }

    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  }, [])
}
