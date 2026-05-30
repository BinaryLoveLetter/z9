import { Copy, CornerDownLeft, RefreshCw, BookmarkPlus } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { readJSONArray, writeJSON } from '../../utils/storage'
import { useTranslation } from '../../i18n'

interface Props { x: number; y: number; role: string; content: string; onClose: () => void }

export default function MessageContextMenu({ x, y, role, content, onClose }: Props) {
  const { t } = useTranslation()
  const contextMenuEnabled = useSettingsStore((s) => s.contextMenuEnabled)

  if (!contextMenuEnabled) return null

  const actions = [
    { icon: Copy, label: t('message.copy'), action: () => {
      navigator.clipboard.writeText(content)
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('message.copied') }))
    }},
    { icon: CornerDownLeft, label: t('message.quoteReply'), action: () => {
      useChatStore.getState().setInput(content.split('\n').map((l: string) => '> ' + l).join('\n') + '\n\n')
    }},
    ...(role === 'user' ? [{ icon: RefreshCw, label: t('message.resend'), action: () => {
      useChatStore.getState().setInput(content)
      document.dispatchEvent(new CustomEvent('alaric-send-message'))
    }}] : []),
    { icon: BookmarkPlus, label: t('message.saveSnippet'), action: () => {
      const snippets = readJSONArray<Record<string, unknown>>('alaric-snippets')
      snippets.unshift({ id: 'snip-' + Date.now(), title: content.slice(0, 40), code: content, language: 'text', tags: [], createdAt: Date.now() })
      writeJSON('alaric-snippets', snippets.slice(0, 100))
      document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('message.saved') }))
    }},
  ]

  return (
    <div className="fixed z-[160] rounded-lg overflow-hidden shadow-2xl border py-1"
      style={{ left: Math.min(x, window.innerWidth - 170), top: Math.min(y, window.innerHeight - 160), background: 'var(--bg2)', borderColor: 'var(--border)', minWidth: 150 }}
      onClick={onClose}>
      {actions.map((a, i) => (
        <button key={i} onClick={() => { a.action(); onClose() }}
          className="w-full flex items-center gap-2 px-3 py-1.5 text-xs text-left hover:opacity-80"
          style={{ color: 'var(--text2)' }}
          onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--bg3)')}
          onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}>
          <a.icon size={12} />{a.label}
        </button>
      ))}
    </div>
  )
}
