import { useEffect, type RefObject } from 'react'
import { useChatStore } from '../../../store/chatStore'
import { useSessionStore } from '../../../store/sessionStore'

interface ComposerEventsOptions {
  textareaRef: RefObject<HTMLTextAreaElement | null>
  onSend: () => void
}

export function useComposerEvents({ textareaRef, onSend }: ComposerEventsOptions) {
  useEffect(() => {
    textareaRef.current?.focus()
    const sendHandler = () => onSend()
    const focusHandler = () => textareaRef.current?.focus()
    const newSessionHandler = () => {
      const chat = useChatStore.getState()
      if (chat.running) {
        const ctrl = (window as unknown as Record<string, unknown>).__sseController as AbortController | undefined
        if (ctrl) ctrl.abort()
      }
      chat.clearMessages()
      chat.clearAttachments()
      chat.setRunning(false)
      chat.setStreaming(false)
      chat.setCurReq(null)
      useSessionStore.getState().setCurrentSession(null)
    }

    document.addEventListener('alaric-send-message', sendHandler)
    document.addEventListener('alaric-focus-input', focusHandler)
    document.addEventListener('alaric-new-session', newSessionHandler)
    return () => {
      document.removeEventListener('alaric-send-message', sendHandler)
      document.removeEventListener('alaric-focus-input', focusHandler)
      document.removeEventListener('alaric-new-session', newSessionHandler)
    }
  }, [onSend, textareaRef])
}
