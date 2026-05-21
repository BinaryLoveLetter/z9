import { useRef } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import ContextHints from './ContextHints'
import AutocompleteDropdown from './composer/AutocompleteDropdown'
import ComposerInputBar from './composer/ComposerInputBar'
import { useComposerAutocomplete } from './composer/useComposerAutocomplete'
import { useComposerEvents } from './composer/useComposerEvents'
import { useComposerResources } from './composer/useComposerResources'
import { useComposerSubmit } from './composer/useComposerSubmit'

export default function InputArea() {
  const { input, setInput, running, messages } = useChatStore()
  const { openTabs } = useWorkspaceStore()
  const textareaRef = useRef<HTMLTextAreaElement>(null)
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

  return (
    <div className="border-t shrink-0" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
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
        hasOpenTabs={hasOpenTabs}
        messageCount={messages.length}
        onChange={handleInput}
        onKeyDown={handleKeyDown}
        onAbort={abort}
        onSend={doSend}
      />
    </div>
  )
}
