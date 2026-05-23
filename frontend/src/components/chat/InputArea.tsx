import { useRef } from 'react'
import { useChatStore, type ChatImageAttachment } from '../../store/chatStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import ContextHints from './ContextHints'
import AutocompleteDropdown from './composer/AutocompleteDropdown'
import ComposerInputBar from './composer/ComposerInputBar'
import { useComposerAutocomplete } from './composer/useComposerAutocomplete'
import { useComposerEvents } from './composer/useComposerEvents'
import { useComposerResources } from './composer/useComposerResources'
import { useComposerSubmit } from './composer/useComposerSubmit'

export default function InputArea() {
  const { input, setInput, running, messages, attachments, addAttachments, removeAttachment } = useChatStore()
  const { openTabs } = useWorkspaceStore()
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const hasOpenTabs = Object.keys(openTabs).length > 0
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

  useComposerEvents({ textareaRef, onSend: doSend })

  const handleAttachClick = () => fileInputRef.current?.click()

  const handleFiles = async (files: FileList | null) => {
    if (!files || files.length === 0) return
    const next: ChatImageAttachment[] = []
    for (const file of Array.from(files)) {
      if (!file.type.startsWith('image/')) {
        document.dispatchEvent(new CustomEvent('alaric-toast', { detail: `${file.name} 不是图片文件` }))
        continue
      }
      if (file.size > 4 * 1024 * 1024) {
        document.dispatchEvent(new CustomEvent('alaric-toast', { detail: `${file.name} 超过 4MB` }))
        continue
      }
      const url = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(String(reader.result || ''))
        reader.onerror = () => reject(reader.error || new Error('read image failed'))
        reader.readAsDataURL(file)
      }).catch((err) => {
        document.dispatchEvent(new CustomEvent('alaric-toast', { detail: `读取图片失败: ${err}` }))
        return ''
      })
      if (url) {
        next.push({ id: `${Date.now()}-${file.name}-${next.length}`, url, detail: 'auto', name: file.name })
      }
    }
    if (next.length > 0) addAttachments(next)
    if (fileInputRef.current) fileInputRef.current.value = ''
  }

  return (
    <div className="border-t shrink-0" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <input
        ref={fileInputRef}
        type="file"
        accept="image/*"
        multiple
        className="hidden"
        onChange={(e) => handleFiles(e.target.files)}
      />
      <ContextHints />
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
        messageCount={messages.length}
        onChange={handleInput}
        onKeyDown={handleKeyDown}
        onAttachClick={handleAttachClick}
        onRemoveAttachment={removeAttachment}
        onAbort={abort}
        onSend={doSend}
      />
    </div>
  )
}
