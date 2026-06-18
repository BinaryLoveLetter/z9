import { describe, expect, it } from 'vitest'
import { rightContextActiveLabel } from './RightContext'

describe('RightContext helpers', () => {
  it('uses primary tab labels for active primary tabs', () => {
    expect(rightContextActiveLabel(
      'changes',
      [{ id: 'changes', label: '变更' }],
      [{ id: 'events', label: '事件' }],
      '编辑器',
    )).toBe('变更')
  })

  it('uses secondary tab labels for More tabs', () => {
    expect(rightContextActiveLabel(
      'events',
      [{ id: 'changes', label: '变更' }],
      [{ id: 'events', label: '事件' }],
      '编辑器',
    )).toBe('事件')
  })

  it('falls back to editor label for unknown tabs', () => {
    expect(rightContextActiveLabel('editor', [], [], '编辑器')).toBe('编辑器')
  })
})
