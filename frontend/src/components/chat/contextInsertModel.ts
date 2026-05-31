import type { TranslationKey } from '../../i18n'

export type ContextQuickInsertKind = 'progress' | 'rules' | 'plan' | 'validation'

export interface ContextQuickInsertItem {
  kind: ContextQuickInsertKind
  labelKey: TranslationKey
  promptKey: TranslationKey
}

export const contextQuickInsertItems: ContextQuickInsertItem[] = [
  { kind: 'progress', labelKey: 'contextInsert.progress', promptKey: 'contextInsert.prompt.progress' },
  { kind: 'rules', labelKey: 'contextInsert.rules', promptKey: 'contextInsert.prompt.rules' },
  { kind: 'plan', labelKey: 'contextInsert.plan', promptKey: 'contextInsert.prompt.plan' },
  { kind: 'validation', labelKey: 'contextInsert.validation', promptKey: 'contextInsert.prompt.validation' },
]

export function appendContextSnippet(currentInput: string, snippet: string): string {
  const nextSnippet = snippet.trim()
  if (!nextSnippet) return currentInput
  const current = currentInput.trimEnd()
  return current ? `${current}\n\n${nextSnippet}` : nextSnippet
}
