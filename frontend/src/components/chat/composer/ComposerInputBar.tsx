import { ImagePlus, Send, Square, X } from 'lucide-react'
import { memo } from 'react'
import type { RefObject } from 'react'
import type { ChatImageAttachment } from '../../../store/chatStore'
import { useSettingsStore } from '../../../store/settingsStore'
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
  const workMode = useSettingsStore((s) => s.workMode)
  const canSend = Boolean(value.trim() || attachments.length > 0 || hasOpenTabs)
  const emptyComposer = messageCount === 0 && !hasOpenTabs
  const statusText = disabled
    ? t('composer.status.processing')
    : attachments.length > 0
      ? t('composer.status.attachments', { count: attachments.length })
      : hasOpenTabs
        ? t('composer.status.context')
        : value.trim()
          ? t('composer.status.ready')
          : t('composer.status.empty')
  const placeholder = disabled
    ? t('chat.processing')
    : hasOpenTabs
      ? t('chat.placeholder.editing').replace('{shortcut}', formatShortcut(shortcuts.sendMessage))
      : messageCount > 0
        ? t('chat.placeholder.continue')
        : t(workMode === 'daily' ? 'chat.placeholder.daily' : 'chat.placeholder')

  return (
    <div
      className={`composer-input-surface ${emptyComposer ? 'composer-input-surface-empty' : ''}`}
    >
      <AttachmentPreview attachments={attachments} onRemoveAttachment={onRemoveAttachment} />
      <div className="flex items-end gap-2.5">
        <textarea
          ref={textareaRef}
          value={value}
          onChange={onChange}
          onKeyDown={onKeyDown}
          placeholder={placeholder}
          disabled={disabled}
          rows={emptyComposer ? 2 : hasOpenTabs ? 2 : 3}
          className="min-h-[3.5rem] flex-1 resize-none border-none bg-transparent text-sm leading-6 outline-none placeholder:text-[var(--text2)] placeholder:opacity-60 sm:min-h-[4.25rem] sm:text-[15px]"
          style={{ color: 'var(--text)' }}
        />
        <div className="flex items-center gap-1 pb-0.5">
          {!disabled && (
            <button type="button" onClick={onAttachClick} aria-label={t('chat.addImage')} className="ui-icon-button ui-focus-ring"
              title={t('chat.addImage')}
              style={{ background: 'transparent', color: 'var(--text2)' }}>
              <ImagePlus size={14} />
            </button>
          )}
          {disabled ? (
            <button type="button" onClick={onAbort} aria-label={t('events.timeline.abort')} className="ui-icon-button ui-focus-ring"
              title={t('events.timeline.abort')}
              style={{ background: 'var(--red)', color: '#fff' }}>
              <Square size={14} fill="#fff" />
            </button>
          ) : (
            <button type="button" onClick={onSend} disabled={!canSend} aria-label={t('chat.send')} className="ui-icon-button ui-focus-ring"
              title={canSend ? t('chat.send') : t('composer.status.empty')}
              style={{ background: canSend ? 'var(--accent)' : 'transparent', color: canSend ? '#fff' : 'var(--text2)' }}>
              <Send size={14} />
            </button>
          )}
        </div>
      </div>
      <div className="mt-2 flex min-h-4 items-center justify-between gap-2 text-[10px] leading-none" style={{ color: 'var(--text2)' }}>
        <span className="truncate">{statusText}</span>
        <span className="shrink-0 opacity-70">{formatShortcut(shortcuts.sendMessage)}</span>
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
            aria-label={t('chat.removeImage')}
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
