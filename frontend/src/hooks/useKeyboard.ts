import { useEffect } from 'react'
import { useSettingsStore } from '../store/settingsStore'
import { useChatStore } from '../store/chatStore'
import { t } from '../i18n'
import { getShortcutConfig, shortcutFromKeyboardEvent } from '../utils/shortcuts'

export function useKeyboardShortcuts() {
  useEffect(() => {
    function handler(e: KeyboardEvent) {
      const tag = (document.activeElement?.tagName || '').toLowerCase()
      const shortcut = shortcutFromKeyboardEvent(e)
      const shortcuts = getShortcutConfig()

      if (shortcut === shortcuts.commandCenter) {
        e.preventDefault()
        document.dispatchEvent(new CustomEvent('alaric-open-command-center'))
        return
      }

      if (shortcut === shortcuts.newSession) {
        e.preventDefault()
        document.dispatchEvent(new CustomEvent('alaric-new-session'))
        return
      }

      if (shortcut === shortcuts.toggleTerminal) {
        e.preventDefault()
        useSettingsStore.getState().toggleTerminal()
        return
      }

      if (shortcut === shortcuts.toggleInspector) {
        e.preventDefault()
        useSettingsStore.getState().toggleInspector()
        return
      }

      if (shortcut === shortcuts.openSettings) {
        e.preventDefault()
        document.dispatchEvent(new CustomEvent('alaric-open-settings'))
        return
      }

      if (shortcut === shortcuts.toggleZen) {
        e.preventDefault()
        useSettingsStore.getState().toggleZenMode()
        return
      }

      if (shortcut === shortcuts.sendMessage) {
        // Skip if in modals or non-chat inputs (settings, command center, etc.)
        const parent = document.activeElement?.closest('.settings-panel, .modal-overlay')
        if ((tag === 'input' || tag === 'textarea') && parent) return
        e.preventDefault()
        document.dispatchEvent(new CustomEvent('alaric-send-message'))
        return
      }

      if (shortcut === shortcuts.copyLastAssistant) {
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
