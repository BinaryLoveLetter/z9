import { describe, expect, it } from 'vitest'
import { appendContextSnippet, contextQuickInsertItems } from './contextInsertModel'

describe('contextQuickInsertItems', () => {
  it('keeps the personal context shortcuts small and explicit', () => {
    expect(contextQuickInsertItems.map((item) => item.kind)).toEqual([
      'progress',
      'rules',
      'plan',
      'validation',
    ])
  })
})

describe('appendContextSnippet', () => {
  it('uses the snippet as input when the composer is empty', () => {
    expect(appendContextSnippet('', '请查看 DEV_PROGRESS.md。')).toBe('请查看 DEV_PROGRESS.md。')
  })

  it('appends a snippet after the existing prompt', () => {
    expect(appendContextSnippet('继续推进  \n', '请说明下一步作用。')).toBe('继续推进\n\n请说明下一步作用。')
  })

  it('ignores blank snippets', () => {
    expect(appendContextSnippet('继续推进', '   ')).toBe('继续推进')
  })
})
