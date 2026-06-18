import { ImagePlus, Send, Square, X } from 'lucide-react'
import { memo } from 'react'
import type { RefObject } from 'react'
import type { ChatImageAttachment } from '../../../store/chatStore'
import { useTranslation } from '../../../i18n'
import { formatShortcut, useShortcutConfig } from '../../../utils/shortcuts'

interface ComposerInputBarProps {
  textareaRef: RefObject<HTMLTextAreaElement | null>
  value: string
  disabled: boolean
  attachments: ChatImageAttachment[]
  hasOpenTabs: boolean
  messageCount: number
  onChange: (e: React.ChangeEvent<HTMLTextAreaElement>) => void
  onKeyDown: (e: React.KeyboardEvent) => void
  onAttachClick: () => void
  onRemoveAttachment: (id: string) => void
  onAbort: () => void
  onSend: () => void
}

function ComposerInputBar({
  textareaRef,
  value,
  disabled,
  attachments,
  hasOpenTabs,
  messageCount,
  onChange,
  onKeyDown,
  onAttachClick,
  onRemoveAttachment,
  onAbort,
  onSend,
}: ComposerInputBarProps) {
  const { t } = useTranslation()
  const shortcuts = useShortcutConfig()
  const canSend = value.trim() || attachments.length > 0 || hasOpenTabs
  const emptyComposer = messageCount === 0 && !hasOpenTabs
  const placeholder = disabled
    ? t('chat.processing')
    : hasOpenTabs
      ? t('chat.placeholder.editing').replace('{shortcut}', formatShortcut(shortcuts.sendMessage))
      : messageCount > 0
        ? t('chat.placeholder.continue')
        : t('chat.placeholder')

  return (
    <div
      className={`${emptyComposer ? 'mx-auto mb-4 p-3.5' : 'm-2 p-2.5'} rounded-xl transition-[background-color,border-color,box-shadow] focus-within:border-[var(--accent)]`}
      style={{
        width: emptyComposer ? 'min(calc(100% - 32px), 760px)' : undefined,
        background: emptyComposer ? 'color-mix(in srgb, var(--bg2) 78%, var(--bg) 22%)' : 'var(--bg3)',
        border: '1px solid var(--border)',
        boxShadow: emptyComposer ? 'var(--shadow-md)' : undefined,
      }}
    >
      <AttachmentPreview attachments={attachments} onRemoveAttachment={onRemoveAttachment} />
      <div className="flex items-end gap-2">
        <textarea
          ref={textareaRef}
          value={value}
          onChange={onChange}
          onKeyDown={onKeyDown}
          placeholder={placeholder}
          disabled={disabled}
          rows={emptyComposer ? 3 : hasOpenTabs ? 2 : 3}
          className="flex-1 resize-none border-none bg-transparent text-sm leading-relaxed outline-none"
          style={{ color: 'var(--text)' }}
        />
        <div className="flex items-center gap-1">
          {!disabled && (
            <button onClick={onAttachClick} className="ui-icon-button ui-focus-ring"
              title={t('chat.addImage')}
              style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
              <ImagePlus size={14} />
            </button>
          )}
          {disabled ? (
            <button onClick={onAbort} className="ui-icon-button ui-focus-ring"
              style={{ background: 'var(--red)', color: '#fff' }}>
              <Square size={14} fill="#fff" />
            </button>
          ) : (
            <button onClick={onSend} className="ui-icon-button ui-focus-ring"
              style={{ background: canSend ? 'var(--accent)' : 'var(--bg3)', color: canSend ? '#fff' : 'var(--text2)' }}>
              <Send size={14} />
            </button>
          )}
        </div>
      </div>
    </div>
  )
}

export default memo(ComposerInputBar)

const AttachmentPreview = memo(function AttachmentPreview({
  attachments,
  onRemoveAttachment,
}: {
  attachments: ChatImageAttachment[]
  onRemoveAttachment: (id: string) => void
}) {
  const { t } = useTranslation()
  if (attachments.length === 0) return null

  return (
    <div className="flex flex-wrap gap-2 mb-2">
      {attachments.map((item, idx) => (
        <div key={item.id || `${item.url}-${idx}`} className="relative">
          <img
            src={item.url}
            alt={item.name || `attachment-${idx + 1}`}
            className="h-16 w-16 object-cover rounded border"
            style={{ borderColor: 'var(--border)', background: 'var(--bg)' }}
          />
          <button
            type="button"
            onClick={() => item.id && onRemoveAttachment(item.id)}
            title={t('chat.removeImage')}
            className="absolute -right-1 -top-1 rounded-full p-0.5"
            style={{ background: 'var(--bg)', color: 'var(--text)' }}
          >
            <X size={11} />
          </button>
        </div>
      ))}
    </div>
  )
})
