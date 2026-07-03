import { describe, expect, it } from 'vitest'
import { t } from '../../i18n'
import { taskActionButtonTitle, taskRailStatusModel } from './TaskActionRail'

describe('TaskActionRail helpers', () => {
  it('uses running state as the highest priority status', () => {
    const status = taskRailStatusModel(true, 'failed', 'npm test', t)
    expect(status.label).toBe(t('task.statusRunning'))
    expect(status.detail).toBe(t('task.statusRunningDetail'))
  })

  it('surfaces the failed validation command when available', () => {
    const status = taskRailStatusModel(false, 'failed', 'npm test', t)
    expect(status.label).toBe(t('task.statusValidationFailed'))
    expect(status.detail).toBe('npm test')
  })

  it('uses local gate guidance when validation has not run', () => {
    const status = taskRailStatusModel(false, 'not_run', '', t)
    expect(status.label).toBe(t('task.statusValidationMissing'))
    expect(status.detail).toBe(t('task.statusValidationMissingDetail'))
  })

  it('adds the running reason to disabled action titles', () => {
    expect(taskActionButtonTitle('继续推进', true, t)).toBe(`继续推进 · ${t('task.disabledRunning')}`)
    expect(taskActionButtonTitle('继续推进', false, t)).toBe('继续推进')
  })
})
