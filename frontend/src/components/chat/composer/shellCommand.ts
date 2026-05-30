import { api } from '../../../services/api'
import { t } from '../../../i18n'
import type { ChatMessage } from '../../../store/chatStore'

interface ShellCommandOptions {
  setInput: (text: string) => void
  setRunning: (running: boolean) => void
  addMessage: (message: ChatMessage) => void
}

export async function runShellCommandMessage(text: string, { setInput, setRunning, addMessage }: ShellCommandOptions): Promise<boolean> {
  if (!text.startsWith('!')) return false

  const cmd = text.slice(1).trim()
  if (!cmd) return true

  setInput('')
  setRunning(true)
  addMessage({ id: '', role: 'user', content: text })

  try {
    const result = await api.post<{ output?: string; error?: string }>('/status', { action: 'shell', command: cmd })
    addMessage({
      id: '',
      role: 'tool_result',
      content: result.output || result.error || '(no output)',
      toolName: 'shell',
      isError: !!result.error,
    })
  } catch (err) {
    addMessage({ id: '', role: 'error', content: t('composer.shellExecFailed', { error: String(err) }), isError: true })
  }

  setRunning(false)
  return true
}
