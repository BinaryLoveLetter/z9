import { useCallback, useEffect, useMemo, useState, type ChangeEvent, type KeyboardEvent, type RefObject } from 'react'
import { useChatStore } from '../../../store/chatStore'
import { getCustomCommands } from '../../../utils/customCommands'
import {
  buildCustomCommands,
  builtinFrontendCommands,
  frontendOnlyCommands,
  getAutocompleteItems,
  getMatchingCommands,
  getMatchingFiles,
} from './autocomplete'
import { runFrontendCommand } from './frontendCommands'
import type { AutocompleteMode, FileMention, PendingAutocomplete, SlashCommand } from './types'

interface UseComposerAutocompleteOptions {
  textareaRef: RefObject<HTMLTextAreaElement | null>
  fileList: FileMention[]
  slashCommands: SlashCommand[]
  setInput: (value: string) => void
  onSend: () => void
}

export function useComposerAutocomplete({
  textareaRef,
  fileList,
  slashCommands,
  setInput,
  onSend,
}: UseComposerAutocompleteOptions) {
  const [acOpen, setAcOpen] = useState<AutocompleteMode | null>(null)
  const [acIndex, setAcIndex] = useState(0)
  const [acQuery, setAcQuery] = useState('')
  const [pendingAutocomplete, setPendingAutocomplete] = useState<PendingAutocomplete | null>(null)

  const matchingFiles = useMemo(() => getMatchingFiles(acOpen, fileList, acQuery), [acOpen, fileList, acQuery])
  const matchingCommands = useMemo(() => {
    const customCommands = buildCustomCommands(getCustomCommands())
    const allCommands = [...builtinFrontendCommands, ...customCommands, ...slashCommands]
    return getMatchingCommands(acOpen, allCommands, acQuery)
  }, [acOpen, slashCommands, acQuery])
  const acItems = useMemo(
    () => getAutocompleteItems(acOpen, matchingFiles, matchingCommands),
    [acOpen, matchingFiles, matchingCommands],
  )

  const insertAutocomplete = useCallback((text: string, trigger: string) => {
    if (trigger === '/' && frontendOnlyCommands.includes(text)) {
      setAcOpen(null)
      runFrontendCommand(text)
      return
    }
    if (trigger === '/') {
      const custom = getCustomCommands().find((c) => c.name === text)
      if (custom) {
        setAcOpen(null)
        setInput(custom.prompt)
        setTimeout(() => {
          textareaRef.current?.focus()
          onSend()
        }, 50)
        return
      }
    }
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
  }, [onSend, setInput, textareaRef])

  useEffect(() => {
    if (!pendingAutocomplete) return
    const timer = setTimeout(() => {
      insertAutocomplete(pendingAutocomplete.text, pendingAutocomplete.trigger)
      setPendingAutocomplete(null)
    }, 0)
    return () => clearTimeout(timer)
  }, [insertAutocomplete, pendingAutocomplete])

  const handleInput = useCallback((e: ChangeEvent<HTMLTextAreaElement>) => {
    const val = e.target.value
    setInput(val)

    const cursorPos = e.target.selectionStart || 0
    const textBeforeCursor = val.slice(0, cursorPos)
    const slashMatch = textBeforeCursor.match(/(?:^|\s)\/(\S*)$/)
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
  }, [fileList.length, setInput, slashCommands.length])

  const handleKeyDown = useCallback((e: KeyboardEvent) => {
    if (acOpen && acItems.length > 0) {
      if (e.key === 'ArrowDown') { e.preventDefault(); setAcIndex((i) => Math.min(i + 1, acItems.length - 1)); return }
      if (e.key === 'ArrowUp') { e.preventDefault(); setAcIndex((i) => Math.max(i - 1, 0)); return }
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault()
        const item = acItems[acIndex]
        const text = 'name' in item ? (item as SlashCommand).name : (item as FileMention).path
        insertAutocomplete(text, acOpen === 'file' ? '@' : '/')
        return
      }
      if (e.key === 'Escape') { e.preventDefault(); setAcOpen(null); return }
      if (e.key === 'Tab') {
        e.preventDefault()
        const item = acItems[acIndex]
        const text = 'name' in item ? (item as SlashCommand).name : (item as FileMention).path
        insertAutocomplete(text, acOpen === 'file' ? '@' : '/')
        return
      }
    }

    // Input history: ↑/↓ when autocomplete is closed and input is empty or at cursor boundary
    const textarea = e.target as HTMLTextAreaElement
    if (e.key === 'ArrowUp' && !acOpen) {
      const atTop = textarea.selectionStart === 0 && textarea.selectionEnd === 0
      if (atTop || !textarea.value) {
        e.preventDefault()
        const prev = useChatStore.getState().historyUp()
        if (prev !== null) useChatStore.getState().setInput(prev)
        return
      }
    }
    if (e.key === 'ArrowDown' && !acOpen) {
      const atBottom = textarea.selectionStart === textarea.value.length
      if (atBottom || !textarea.value) {
        e.preventDefault()
        const next = useChatStore.getState().historyDown()
        if (next !== null) useChatStore.getState().setInput(next)
        return
      }
    }

    if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); onSend() }
  }, [acIndex, acItems, acOpen, insertAutocomplete, onSend])

  return {
    acOpen,
    acIndex,
    acQuery,
    matchingFiles,
    matchingCommands,
    acItems,
    handleInput,
    handleKeyDown,
    setPendingAutocomplete,
  }
}
