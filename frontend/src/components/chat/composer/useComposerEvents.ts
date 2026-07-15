import { useEffect, type RefObject } from 'react'
import { useChatStore } from '../../../store/chatStore'
import { useSessionStore } from '../../../store/sessionStore'
import { abortCurrentStream } from '../../../services/streamRegistry'
import { api } from '../../../services/api'

interface ComposerEventsOptions {
  textareaRef: RefObject<HTMLTextAreaElement | null>
  onSend: () => void
  onAbort: () => void
}

export function useComposerEvents({ textareaRef, onSend, onAbort }: ComposerEventsOptions) {
  useEffect(() => {
    textareaRef.current?.focus()
    const sendHandler = () => onSend()
    const focusHandler = () => textareaRef.current?.focus()
    const abortHandler = () => onAbort()
    const newSessionHandler = () => {
      const chat = useChatStore.getState()
      if (chat.running) {
        abortCurrentStream()
        if (chat.curReq) {
          api.post('/abort', { request_id: chat.curReq }).catch(() => {})
        }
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
    document.addEventListener('alaric-abort-task', abortHandler)
    document.addEventListener('alaric-new-session', newSessionHandler)
    return () => {
      document.removeEventListener('alaric-send-message', sendHandler)
      document.removeEventListener('alaric-focus-input', focusHandler)
      document.removeEventListener('alaric-abort-task', abortHandler)
      document.removeEventListener('alaric-new-session', newSessionHandler)
    }
  }, [onAbort, onSend, textareaRef])
}
