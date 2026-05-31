import { useChatStore } from '../../store/chatStore'

export function appendSnippetToInput(currentInput: string, snippet: string): string {
  const nextSnippet = snippet.trim()
  if (!nextSnippet) return currentInput
  const current = currentInput.trimEnd()
  return current ? `${current}\n\n${nextSnippet}` : nextSnippet
}

export function insertSnippetIntoComposer(snippet: string) {
  const { input, setInput } = useChatStore.getState()
  setInput(appendSnippetToInput(input, snippet))
  document.dispatchEvent(new CustomEvent('alaric-focus-input'))
}
