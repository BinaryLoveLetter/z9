import { useCallback } from 'react'
import { useChatStore } from '../../../store/chatStore'
import { api } from '../../../services/api'
import { runComposerRequest } from './requestRunner'
import { abortCurrentStream } from '../../../services/streamRegistry'
import { runShellCommandMessage } from './shellCommand'
import { createStreamEventHandler } from './streamEvents'
import { t } from '../../../i18n'

export function useComposerSubmit() {
  const input = useChatStore((s) => s.input)
  const running = useChatStore((s) => s.running)
  const attachments = useChatStore((s) => s.attachments)
  const setInput = useChatStore((s) => s.setInput)
  const setRunning = useChatStore((s) => s.setRunning)
  const addMessage = useChatStore((s) => s.addMessage)
  const setCurReq = useChatStore((s) => s.setCurReq)
  const setStreaming = useChatStore((s) => s.setStreaming)
  const setTurnCount = useChatStore((s) => s.setTurnCount)
  const clearAttachments = useChatStore((s) => s.clearAttachments)

  const doSend = useCallback(async () => {
    const text = input.trim()
    if ((!text && attachments.length === 0) || running) return

    if (attachments.length === 0 && await runShellCommandMessage(text, { setInput, setRunning, addMessage })) return

    setInput('')
    useChatStore.getState().pushHistory(text)
    document.dispatchEvent(new CustomEvent('alaric-focus-input'))
    setRunning(true)
    setStreaming(true)
    addMessage({ id: '', role: 'user', content: text, images: attachments })
    document.dispatchEvent(new CustomEvent('alaric-toast-undo', { detail: text.slice(0, 50) }))
    addMessage({ id: '', role: 'assistant', content: '', isStreaming: true })

    try {
      const { handleEvent, finalizeOnClose } = createStreamEventHandler({ addMessage, setStreaming, setRunning, setCurReq, setTurnCount })
      await runComposerRequest({
        message: text,
        images: attachments,
        onEvent: handleEvent,
        onDone: finalizeOnClose,
        onRequestStart: setCurReq,
      })
      clearAttachments()
    } catch (err) {
      const msgs = useChatStore.getState().messages
      const last = msgs[msgs.length - 1]
      if (last?.isStreaming && last?.role === 'assistant') {
        useChatStore.setState({ messages: msgs.slice(0, -1) })
      }
      addMessage({ id: '', role: 'error', content: t('composer.requestFailed', { error: String(err) }), isError: true })
      setRunning(false)
      setStreaming(false)
      setCurReq(null)
    }
  }, [input, running, attachments, addMessage, setInput, setRunning, setStreaming, setCurReq, setTurnCount, clearAttachments])

  const abort = useCallback(async () => {
    const { curReq } = useChatStore.getState()
    abortCurrentStream()
    if (curReq) {
      await api.post('/abort', { request_id: curReq }).catch(() => {})
    }
    setRunning(false)
    setStreaming(false)
    setCurReq(null)
  }, [setRunning, setStreaming, setCurReq])

  return { doSend, abort }
}
