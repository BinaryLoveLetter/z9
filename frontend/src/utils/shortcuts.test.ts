import { describe, it, expect } from 'vitest'
import {
  shortcutFromKeyboardEvent,
  isValidShortcut,
  formatShortcut,
  getShortcutConflicts,
  normalizeKey,
  defaultShortcutConfig,
} from './shortcuts'

// normalizeKey is not exported, so test through shortcutFromKeyboardEvent
describe('shortcutFromKeyboardEvent', () => {
  it('returns Ctrl+K for ctrl+k', () => {
    const result = shortcutFromKeyboardEvent({ key: 'k', ctrlKey: true, metaKey: false, shiftKey: false, altKey: false })
    expect(result).toBe('Ctrl+K')
  })

  it('returns Ctrl+Shift+C for ctrl+shift+c', () => {
    const result = shortcutFromKeyboardEvent({ key: 'c', ctrlKey: true, metaKey: false, shiftKey: true, altKey: false })
    expect(result).toBe('Ctrl+Shift+C')
  })

  it('returns Escape for Escape key alone', () => {
    const result = shortcutFromKeyboardEvent({ key: 'Escape', ctrlKey: false, metaKey: false, shiftKey: false, altKey: false })
    expect(result).toBe('Escape')
  })

  it('returns empty string for modifier-only press', () => {
    const result = shortcutFromKeyboardEvent({ key: 'Control', ctrlKey: true, metaKey: false, shiftKey: false, altKey: false })
    expect(result).toBe('')
  })

  it('treats metaKey as Ctrl', () => {
    const result = shortcutFromKeyboardEvent({ key: 'k', ctrlKey: false, metaKey: true, shiftKey: false, altKey: false })
    expect(result).toBe('Ctrl+K')
  })

  it('handles Alt modifier', () => {
    const result = shortcutFromKeyboardEvent({ key: 'x', ctrlKey: false, metaKey: false, shiftKey: false, altKey: true })
    expect(result).toBe('Alt+X')
  })

  it('handles question mark without Shift prefix', () => {
    const result = shortcutFromKeyboardEvent({ key: '?', ctrlKey: false, metaKey: false, shiftKey: true, altKey: false })
    expect(result).toBe('?')
  })
})

describe('isValidShortcut', () => {
  it('accepts Ctrl+K', () => {
    expect(isValidShortcut('Ctrl+K')).toBe(true)
  })

  it('accepts Escape', () => {
    expect(isValidShortcut('Escape')).toBe(true)
  })

  it('accepts ?', () => {
    expect(isValidShortcut('?')).toBe(true)
  })

  it('rejects empty string', () => {
    expect(isValidShortcut('')).toBe(false)
  })

  it('rejects single letter without modifier', () => {
    expect(isValidShortcut('K')).toBe(false)
  })
})

describe('formatShortcut', () => {
  it('joins with default separator', () => {
    expect(formatShortcut('Ctrl+K')).toBe('Ctrl+K')
  })

  it('joins with custom separator', () => {
    expect(formatShortcut('Ctrl+K', ' ')).toBe('Ctrl K')
  })
})

describe('getShortcutConflicts', () => {
  it('returns empty map when no conflicts', () => {
    const conflicts = getShortcutConflicts(defaultShortcutConfig)
    expect(conflicts.size).toBe(0)
  })

  it('detects conflict when two actions share same binding', () => {
    const config = { ...defaultShortcutConfig, newSession: 'Ctrl+K' } // same as commandCenter
    const conflicts = getShortcutConflicts(config)
    expect(conflicts.has('Ctrl+K')).toBe(true)
    expect(conflicts.get('Ctrl+K')).toContain('commandCenter')
    expect(conflicts.get('Ctrl+K')).toContain('newSession')
  })
})
