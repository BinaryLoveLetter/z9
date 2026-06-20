import { Copy, CornerDownLeft, RefreshCw, BookmarkPlus } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { readJSONArray, writeJSON } from '../../utils/storage'
import { useTranslation } from '../../i18n'
import { memo, useCallback, useMemo } from 'react'

interface Props { x: number; y: number; role: string; content: string; onClose: () => void }

function MessageContextMenu({ x, y, role, content, onClose }: Props) {
  const { t } = useTranslation()
  const contextMenuEnabled = useSettingsStore((s) => s.contextMenuEnabled)

  const copyText = useCallback(() => {
    navigator.clipboard.writeText(content)
    document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('message.copied') }))
  }, [content, t])

  const quoteReply = useCallback(() => {
    useChatStore.getState().setInput(content.split('\n').map((l: string) => '> ' + l).join('\n') + '\n\n')
  }, [content])

  const resend = useCallback(() => {
    useChatStore.getState().setInput(content)
    document.dispatchEvent(new CustomEvent('alaric-send-message'))
  }, [content])

  const saveSnippet = useCallback(() => {
    const snippets = readJSONArray<Record<string, unknown>>('alaric-snippets')
    snippets.unshift({ id: 'snip-' + Date.now(), title: content.slice(0, 40), code: content, language: 'text', tags: [], createdAt: Date.now() })
    writeJSON('alaric-snippets', snippets.slice(0, 100))
    document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('message.saved') }))
  }, [content, t])

  const actions = useMemo(() => [
    { icon: Copy, label: t('message.copy'), action: copyText },
    { icon: CornerDownLeft, label: t('message.quoteReply'), action: quoteReply },
    ...(role === 'user' ? [{ icon: RefreshCw, label: t('message.resend'), action: resend }] : []),
    { icon: BookmarkPlus, label: t('message.saveSnippet'), action: saveSnippet },
  ], [copyText, quoteReply, resend, role, saveSnippet, t])

  if (!contextMenuEnabled) return null

  return (
    <div role="menu" className="fixed z-[160] rounded-lg overflow-hidden shadow-2xl border py-1"
      style={{ left: Math.min(x, window.innerWidth - 170), top: Math.min(y, window.innerHeight - 160), background: 'var(--bg2)', borderColor: 'var(--border)', minWidth: 150 }}
      onClick={onClose}>
      {actions.map((a) => (
        <button key={a.label} type="button" role="menuitem" onClick={(event) => {
          event.stopPropagation()
          a.action()
          onClose()
        }}
          className="w-full flex items-center gap-2 px-3 py-1.5 text-xs text-left hover:bg-[var(--bg3)] hover:opacity-80"
          style={{ color: 'var(--text2)' }}>
          <a.icon size={12} />{a.label}
        </button>
      ))}
    </div>
  )
}

export default memo(MessageContextMenu)
