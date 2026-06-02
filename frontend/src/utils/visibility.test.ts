import { describe, expect, it, vi } from 'vitest'
import { onPageVisible, shouldRunForegroundRefresh } from './visibility'

describe('visibility helpers', () => {
  it('runs foreground refresh when document is visible or unavailable', () => {
    expect(shouldRunForegroundRefresh(undefined)).toBe(true)
    expect(shouldRunForegroundRefresh({ visibilityState: 'visible' } as Document)).toBe(true)
  })

  it('skips foreground refresh when document is hidden', () => {
    expect(shouldRunForegroundRefresh({ visibilityState: 'hidden' } as Document)).toBe(false)
  })

  it('fires callback only when visibility returns to foreground', () => {
    let handler: (() => void) | undefined
    const callback = vi.fn()
    const doc = {
      visibilityState: 'hidden',
      addEventListener: (_event: string, next: () => void) => { handler = next },
      removeEventListener: vi.fn(),
    }
    const cleanup = onPageVisible(callback, doc as unknown as Document)
    handler?.()
    expect(callback).not.toHaveBeenCalled()
    doc.visibilityState = 'visible'
    handler?.()
    expect(callback).toHaveBeenCalledTimes(1)
    cleanup()
    expect(doc.removeEventListener).toHaveBeenCalled()
  })
})
