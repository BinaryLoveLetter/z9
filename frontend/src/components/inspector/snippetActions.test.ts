import { beforeEach, describe, expect, it } from 'vitest'
import { appendSnippetToInput, insertSnippetIntoComposer } from './snippetActions'
import { useChatStore } from '../../store/chatStore'

if (typeof globalThis.document === 'undefined') {
  (globalThis as Record<string, unknown>).document = { dispatchEvent: () => true }
}

beforeEach(() => {
  useChatStore.setState({ input: '' })
})

describe('appendSnippetToInput', () => {
  it('uses snippet as input when current input is empty', () => {
    expect(appendSnippetToInput('', '常用 prompt')).toBe('常用 prompt')
  })

  it('appends snippet after current input', () => {
    expect(appendSnippetToInput('继续推进\n', '请先看进度')).toBe('继续推进\n\n请先看进度')
  })

  it('ignores blank snippets', () => {
    expect(appendSnippetToInput('继续推进', '  ')).toBe('继续推进')
  })
})

describe('insertSnippetIntoComposer', () => {
  it('updates chat input without sending', () => {
    useChatStore.getState().setInput('当前任务')
    insertSnippetIntoComposer('补充上下文')
    expect(useChatStore.getState().input).toBe('当前任务\n\n补充上下文')
  })
})
