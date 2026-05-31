import { describe, expect, it } from 'vitest'
import { automationPresets } from './AutomationTab'

describe('automationPresets', () => {
  it('keeps personal weekly check as the first preset', () => {
    expect(automationPresets[0]).toMatchObject({
      nameKey: 'automation.preset.weeklyCheck.name',
      cron: '0 9 * * 1',
      promptKey: 'automation.preset.weeklyCheck.prompt',
    })
  })

  it('keeps presets backed by translation keys', () => {
    for (const preset of automationPresets) {
      expect(preset.nameKey).toMatch(/^automation\.preset\..+\.name$/)
      expect(preset.promptKey).toMatch(/^automation\.preset\..+\.prompt$/)
    }
  })
})
