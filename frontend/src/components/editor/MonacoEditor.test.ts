import { describe, expect, it } from 'vitest'
import { shouldUseLightweightEditor } from './MonacoEditor'

describe('shouldUseLightweightEditor', () => {
  it('keeps normal editable files in Monaco', () => {
    expect(shouldUseLightweightEditor({ size: 1024, canEdit: true })).toBe(false)
  })

  it('uses lightweight mode for blocked previews', () => {
    expect(shouldUseLightweightEditor({ canEdit: false, editBlockedReason: 'too large' })).toBe(true)
  })

  it('uses lightweight mode for truncated or redacted files', () => {
    expect(shouldUseLightweightEditor({ truncated: true, canEdit: false })).toBe(true)
    expect(shouldUseLightweightEditor({ redacted: true, canEdit: false })).toBe(true)
  })

  it('uses lightweight mode for large editable files', () => {
    expect(shouldUseLightweightEditor({ size: 121 * 1024, canEdit: true })).toBe(true)
  })
})
