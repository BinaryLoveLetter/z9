import { useRef, useEffect, useState } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import ContextHints from './ContextHints'
import { getCustomCommands } from '../inspector/CommandsTab'
import AutocompleteDropdown from './composer/AutocompleteDropdown'
import { buildCustomCommands, builtinFrontendCommands, frontendOnlyCommands, getAutocompleteItems, getMatchingCommands, getMatchingFiles } from './composer/autocomplete'
import ComposerInputBar from './composer/ComposerInputBar'
import { runFrontendCommand } from './composer/frontendCommands'
import type { PendingAutocomplete, SlashCommand } from './composer/types'
import { useComposerEvents } from './composer/useComposerEvents'
import { useComposerResources } from './composer/useComposerResources'
import { useComposerSubmit } from './composer/useComposerSubmit'

export default function InputArea() {
  const { input, setInput, running, messages } = useChatStore()
  const { openTabs } = useWorkspaceStore()
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const hasOpenTabs = Object.keys(openTabs).length > 0

  // Autocomplete state (unified for / commands and @ files)
  const { slashCommands, fileList } = useComposerResources()
  const [acOpen, setAcOpen] = useState<'slash' | 'file' | null>(null)
  const [acIndex, setAcIndex] = useState(0)
  const [acQuery, setAcQuery] = useState('')
  const [pendingAutocomplete, setPendingAutocomplete] = useState<PendingAutocomplete | null>(null)

  const { doSend, abort } = useComposerSubmit()

  useComposerEvents({ textareaRef, onSend: doSend })

  const handleInput = (e: React.ChangeEvent<HTMLTextAreaElement>) => {
    const val = e.target.value
    setInput(val)

    const cursorPos = e.target.selectionStart || 0
    const textBeforeCursor = val.slice(0, cursorPos)

    // Detect / for commands
    const slashMatch = textBeforeCursor.match(/(?:^|\s)\/(\S*)$/)
    // Detect @ for file references
    const atMatch = textBeforeCursor.match(/(?:^|\s)@(\S*)$/)

    if (slashMatch && slashCommands.length > 0) {
      setAcQuery(slashMatch[1].toLowerCase())
      setAcIndex(0)
      setAcOpen('slash')
    } else if (atMatch && fileList.length > 0) {
      setAcQuery(atMatch[1].toLowerCase())
      setAcIndex(0)
      setAcOpen('file')
    } else {
      setAcOpen(null)
    }

    const el = e.target
    el.style.height = 'auto'
    el.style.height = Math.min(el.scrollHeight, 200) + 'px'
  }

  // Compute matching items — backend commands first, frontend-only appended
  const matchingFiles = getMatchingFiles(acOpen, fileList, acQuery)
  const customCommands: SlashCommand[] = buildCustomCommands(getCustomCommands())
  const allCommands = [...builtinFrontendCommands, ...customCommands, ...slashCommands]
  const matchingCommands = getMatchingCommands(acOpen, allCommands, acQuery)

  const insertAutocomplete = (text: string, trigger: string) => {
    // Frontend-only commands execute immediately (copy, export, zen)
    if (trigger === '/' && frontendOnlyCommands.includes(text)) {
      setAcOpen(null)
      runFrontendCommand(text)
      return
    }
    // Custom command: insert the prompt text instead of the command name
    if (trigger === '/') {
      const custom = getCustomCommands().find((c) => c.name === text)
      if (custom) {
        setAcOpen(null)
        setInput(custom.prompt)
        setTimeout(() => { textareaRef.current?.focus(); doSend() }, 50)
        return
      }
    }
    // Backend commands and file refs: insert as text, user sends normally
    const el = textareaRef.current
    if (!el) return
    const val = el.value
    const cursorPos = el.selectionStart || 0
    const textBefore = val.slice(0, cursorPos)
    const textAfter = val.slice(cursorPos)
    const regex = new RegExp(`\\${trigger}(\\S*)$`)
    const newBefore = textBefore.replace(regex, trigger + text + ' ')
    const newVal = newBefore + textAfter
    setInput(newVal)
    setAcOpen(null)
    setTimeout(() => {
      el.focus()
      const newPos = newBefore.length
      el.setSelectionRange(newPos, newPos)
    }, 0)
  }

  useEffect(() => {
    if (!pendingAutocomplete) return
    const timer = setTimeout(() => {
      insertAutocomplete(pendingAutocomplete.text, pendingAutocomplete.trigger)
      setPendingAutocomplete(null)
    }, 0)
    return () => clearTimeout(timer)
  }, [pendingAutocomplete]) // eslint-disable-line react-hooks/exhaustive-deps

  // --- handleKeyDown with unified autocomplete nav ---
  const acItems = getAutocompleteItems(acOpen, matchingFiles, matchingCommands)
  const handleKeyDown = (e: React.KeyboardEvent) => {
    // Autocomplete keyboard nav
    if (acOpen && acItems.length > 0) {
      if (e.key === 'ArrowDown') { e.preventDefault(); setAcIndex((i) => Math.min(i + 1, acItems.length - 1)); return }
      if (e.key === 'ArrowUp') { e.preventDefault(); setAcIndex((i) => Math.max(i - 1, 0)); return }
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault()
        const item = acItems[acIndex]
        const text = 'name' in item ? (item as SlashCommand).name : (item as typeof fileList[0]).path
        insertAutocomplete(text, acOpen === 'file' ? '@' : '/')
        return
      }
      if (e.key === 'Escape') { e.preventDefault(); setAcOpen(null); return }
      if (e.key === 'Tab') {
        e.preventDefault()
        const item = acItems[acIndex]
        const text = 'name' in item ? (item as SlashCommand).name : (item as typeof fileList[0]).path
        insertAutocomplete(text, acOpen === 'file' ? '@' : '/')
        return
      }
    }

    if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); doSend() }
  }

  // Monaco editor content for active tab

  return (
    <div className="border-t shrink-0" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      <ContextHints />
      {/* Unified autocomplete dropdown */}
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
