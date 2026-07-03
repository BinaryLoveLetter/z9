import { describe, expect, it } from 'vitest'
import { rightContextActiveLabel, rightContextQuickActionActive, rightContextQuickActionTitle } from './RightContext'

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

  it('supports snapshot as a secondary context tab', () => {
    expect(rightContextActiveLabel(
      'snapshot',
      [{ id: 'changes', label: '变更' }],
      [{ id: 'snapshot', label: '快照' }],
      '编辑器',
    )).toBe('快照')
  })

  it('supports snapshot as a primary context tab', () => {
    expect(rightContextActiveLabel(
      'snapshot',
      [{ id: 'snapshot', label: '快照' }],
      [],
      '编辑器',
    )).toBe('快照')
  })

  it('falls back to editor label for unknown tabs', () => {
    expect(rightContextActiveLabel('editor', [], [], '编辑器')).toBe('编辑器')
  })

  it('marks panel-backed quick actions active only when their panel is selected', () => {
    expect(rightContextQuickActionActive('changes', 'changes')).toBe(true)
    expect(rightContextQuickActionActive('diagnostics', 'diagnostics')).toBe(true)
    expect(rightContextQuickActionActive('changes', 'diagnostics')).toBe(false)
    expect(rightContextQuickActionActive('command', 'changes')).toBe(false)
    expect(rightContextQuickActionActive('terminal', 'terminal')).toBe(false)
  })

  it('keeps quick action titles compact while showing shortcuts', () => {
    expect(rightContextQuickActionTitle('命令', 'Ctrl+K')).toBe('命令 · Ctrl+K')
    expect(rightContextQuickActionTitle('变更')).toBe('变更')
  })
})
