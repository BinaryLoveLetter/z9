import { describe, expect, it } from 'vitest'
import { t } from '../../i18n'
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

  it('keeps weekly check preset tied to checklist, policy, and no auto-cleaning', () => {
    const weekly = automationPresets[0]
    const prompt = t(weekly.promptKey)
    expect(prompt).toContain('docs/PERSONAL_WEEKLY_CHECKLIST.md')
    expect(prompt).toContain('docs/PERSONAL_MAINTENANCE_POLICY.md')
    expect(prompt).toContain('不自动清理')
    expect(prompt).toContain('真实 API key')
  })
})
