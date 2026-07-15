import { useRef, useState, useCallback } from 'react'
import { useChatStore, type ChatImageAttachment } from '../../store/chatStore'
import { useTranslation } from '../../i18n'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { useSettingsStore } from '../../store/settingsStore'
import ContextHints from './ContextHints'
import ContextQuickInsert from './ContextQuickInsert'
import PermissionModeIndicator from './PermissionModeIndicator'
import TaskActionRail from './TaskActionRail'
import AutocompleteDropdown from './composer/AutocompleteDropdown'
import ComposerInputBar from './composer/ComposerInputBar'
import { useComposerAutocomplete } from './composer/useComposerAutocomplete'
import { useComposerEvents } from './composer/useComposerEvents'
import { useComposerResources } from './composer/useComposerResources'
import { useComposerSubmit } from './composer/useComposerSubmit'

export default function InputArea() {
  const { t } = useTranslation()
  const input = useChatStore((s) => s.input)
  const setInput = useChatStore((s) => s.setInput)
  const running = useChatStore((s) => s.running)
  const messageCount = useChatStore((s) => s.messages.length)
  const attachments = useChatStore((s) => s.attachments)
  const addAttachments = useChatStore((s) => s.addAttachments)
  const removeAttachment = useChatStore((s) => s.removeAttachment)
  const workMode = useSettingsStore((s) => s.workMode)
  const workspaceHasOpenTabs = useWorkspaceStore((s) => Object.keys(s.openTabs).length > 0)
  const hasOpenTabs = workMode === 'coding' && workspaceHasOpenTabs
  const showContextControls = messageCount > 0 || hasOpenTabs
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const { slashCommands, fileList } = useComposerResources()
  const { doSend, abort } = useComposerSubmit()
  const {
    acOpen,
    acIndex,
    acQuery,
    matchingFiles,
    matchingCommands,
    acItems,
    handleInput,
    handleKeyDown,
    setPendingAutocomplete,
  } = useComposerAutocomplete({
    textareaRef,
    fileList,
    slashCommands,
    setInput,
    onSend: doSend,
  })

  useComposerEvents({ textareaRef, onSend: doSend, onAbort: abort })
  const [dragging, setDragging] = useState(false)
  const dragCounter = useRef(0)

  const handleDragEnter = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    dragCounter.current += 1
    if (e.dataTransfer.types.includes('Files')) setDragging(true)
  }, [])

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    dragCounter.current -= 1
    if (dragCounter.current <= 0) { setDragging(false); dragCounter.current = 0 }
  }, [])

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
  }, [])

  const handleFiles = useCallback(async (files: FileList | null) => {
    if (!files || files.length === 0) return
    const next: ChatImageAttachment[] = []
    for (const file of Array.from(files)) {
      if (!file.type.startsWith('image/')) {
        document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('chat.notImageFile', { name: file.name }) }))
        continue
      }
      if (file.size > 4 * 1024 * 1024) {
        document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('chat.imageTooLarge', { name: file.name }) }))
        continue
      }
      const url = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(String(reader.result || ''))
        reader.onerror = () => reject(reader.error || new Error('read image failed'))
        reader.readAsDataURL(file)
      }).catch((err) => {
        document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('chat.imageReadFailed', { error: String(err) }) }))
        return ''
      })
      if (url) {
        next.push({ id: `${Date.now()}-${file.name}-${next.length}`, url, detail: 'auto', name: file.name })
      }
    }
    if (next.length > 0) addAttachments(next)
    if (fileInputRef.current) fileInputRef.current.value = ''
  }, [addAttachments, t])

  const handleDrop = useCallback(async (e: React.DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    setDragging(false)
    dragCounter.current = 0
    const files = e.dataTransfer.files
    if (!files || files.length === 0) return
    const imageFiles = Array.from(files).filter((f) => f.type.startsWith('image/'))
    const textFiles = Array.from(files).filter((f) => !f.type.startsWith('image/') && f.size < 500 * 1024)
    if (imageFiles.length > 0) {
      const dt = new DataTransfer()
      imageFiles.forEach((f) => dt.items.add(f))
      handleFiles(dt.files)
    }
    for (const file of textFiles) {
      try {
        const text = await file.text()
        const snippet = text.length > 2000 ? text.slice(0, 2000) + '\n...(truncated)' : text
        const current = useChatStore.getState().input
        setInput(current ? `${current}\n\n--- ${file.name} ---\n${snippet}` : `--- ${file.name} ---\n${snippet}`)
        document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('chat.fileAdded', { name: file.name }) }))
      } catch (err) {
        console.warn('[InputArea] 文件读取失败', err)
        document.dispatchEvent(new CustomEvent('alaric-toast', { detail: t('chat.fileReadFailed', { name: file.name }) }))
      }
    }
  }, [handleFiles, setInput, t])

  const handleAttachClick = () => fileInputRef.current?.click()

  return (
    <div
      className="chat-composer-dock shrink-0 relative"
      onDragEnter={handleDragEnter}
      onDragLeave={handleDragLeave}
      onDragOver={handleDragOver}
      onDrop={handleDrop}
    >
      {dragging && (
        <div className="absolute inset-0 z-10 flex items-center justify-center rounded" style={{ background: 'var(--accent)', opacity: 0.1, border: '2px dashed var(--accent)', pointerEvents: 'none' }}>
          <span className="text-sm font-medium" style={{ color: 'var(--accent)' }}>{t('chat.dropFilesHere')}</span>
        </div>
      )}
      <input
        ref={fileInputRef}
        type="file"
        accept="image/*"
        multiple
        className="hidden"
        onChange={(e) => handleFiles(e.target.files)}
      />
      <div className="chat-composer-inner">
        {showContextControls && workMode === 'coding' && (
          <div className="chat-composer-assists">
            {messageCount > 0 && <TaskActionRail />}
            <ContextHints />
            <ContextQuickInsert />
            <PermissionModeIndicator />
          </div>
        )}
        {acOpen && acItems.length > 0 && (
          <AutocompleteDropdown
            mode={acOpen}
            index={acIndex}
            query={acQuery}
            files={matchingFiles}
            commands={matchingCommands}
            onSelect={setPendingAutocomplete}
          />
        )}
        <ComposerInputBar
          textareaRef={textareaRef}
          value={input}
          disabled={running}
          attachments={attachments}
          hasOpenTabs={hasOpenTabs}
          messageCount={messageCount}
          onChange={handleInput}
          onKeyDown={handleKeyDown}
          onAttachClick={handleAttachClick}
          onRemoveAttachment={removeAttachment}
          onAbort={abort}
          onSend={doSend}
        />
      </div>
    </div>
  )
}
