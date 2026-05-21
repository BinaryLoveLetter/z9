import { useChatStore } from '../../../store/chatStore'
import { useSettingsStore } from '../../../store/settingsStore'

export function runFrontendCommand(name: string): void {
  switch (name) {
    case 'copy': {
      const msgs = useChatStore.getState().messages
      const last = [...msgs].reverse().find((m) => m.role === 'assistant' && m.content)
      if (last) {
        navigator.clipboard.writeText(last.content).then(() => {
          document.dispatchEvent(new CustomEvent('alaric-toast', { detail: '已复制最后一条 AI 回复' }))
        }).catch(() => {})
      }
      break
    }
    case 'export': {
      const msgs = useChatStore.getState().messages
      const md = msgs.map((m) => {
        const role = m.role === 'user' ? 'You' : m.role === 'assistant' ? 'Alaric' : m.role === 'tool' ? `Tool ${m.toolName || 'tool'}` : m.role
        return `### ${role}\n${m.content}\n`
      }).join('\n')
      const blob = new Blob([`# Alaric 对话记录\n\n${md}`], { type: 'text/markdown' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `alaric-export-${new Date().toISOString().slice(0, 10)}.md`
      a.click()
      URL.revokeObjectURL(url)
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: '对话已导出为 Markdown 文件' }))
      break
    }
    case 'zen':
      useSettingsStore.getState().toggleZenMode()
      break
  }
}
