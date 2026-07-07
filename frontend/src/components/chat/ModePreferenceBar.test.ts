import { describe, expect, it } from 'vitest'
import { t } from '../../i18n'
import { modePreferenceSummary } from './ModePreferenceBar'

describe('modePreferenceSummary', () => {
  it('labels daily mode with brief tool output', () => {
    const summary = modePreferenceSummary('daily', false, 'manual')

    expect(t(summary.workModeLabelKey)).toBe('日常')
    expect(t(summary.verboseLabelKey)).toBe('工具简洁')
    expect(t(summary.verboseTitleKey)).toContain('摘要')
    expect(t(summary.approvalLabelKey)).toBe('审批：手动')
    expect(summary.approvalTone).toBe('manual')
  })

  it('surfaces automatic approval as a distinct risk tone', () => {
    const summary = modePreferenceSummary('coding', true, 'auto')

    expect(t(summary.workModeLabelKey)).toBe('编码')
    expect(t(summary.verboseLabelKey)).toBe('工具详细')
    expect(t(summary.approvalLabelKey)).toBe('审批：自动')
    expect(summary.approvalTone).toBe('auto')
  })

  it('keeps review-only approval separate from manual and auto', () => {
    const summary = modePreferenceSummary('coding', true, 'review-only')

    expect(t(summary.approvalLabelKey)).toBe('审批：审查')
    expect(summary.approvalTone).toBe('review')
  })
})
