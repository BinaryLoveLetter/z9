import { describe, expect, it } from 'vitest'
import { t } from '../../i18n'
import { changeDetailsToggleLabel } from './ChangesTab'

describe('ChangesTab helpers', () => {
  it('uses compact labels for collapsed and expanded change details', () => {
    expect(changeDetailsToggleLabel(false, 9, t)).toBe(t('changes.showDetails', { count: 9 }))
    expect(changeDetailsToggleLabel(true, 9, t)).toBe(t('changes.hideDetails'))
  })
})
