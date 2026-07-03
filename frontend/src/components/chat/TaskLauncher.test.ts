import { describe, expect, it } from 'vitest'
import { t } from '../../i18n'
import { getTaskLauncherTargetTab, taskActionTitle, taskInlineActions, taskLauncherTemplates, taskWorkbenchActions } from './TaskLauncher'

describe('taskLauncherTemplates', () => {
  it('keeps the personal task starter set stable', () => {
    expect(taskLauncherTemplates.map((item) => item.labelKey)).toEqual([
      'task.continue',
      'task.fixValidation',
      'task.reviewChanges',
      'task.addTests',
      'task.refactor',
      'task.docsProgress',
      'task.localGate',
      'task.weeklyCheck',
    ])
  })

  it('keeps each starter tied to a prompt and description', () => {
    for (const item of taskLauncherTemplates) {
      expect(item.promptKey).toMatch(/^task\.prompt\./)
      expect(item.descKey).toMatch(/^task\.desc\./)
    }
  })

  it('keeps weekly check tied to the local checklist and safety boundary', () => {
    const weekly = taskLauncherTemplates.find((item) => item.labelKey === 'task.weeklyCheck')
    expect(weekly).toBeTruthy()
    const prompt = t(weekly!.promptKey)
    expect(prompt).toContain('docs/PERSONAL_WEEKLY_CHECKLIST.md')
    expect(prompt).toContain('不自动清理')
    expect(prompt).toContain('真实 API key')
  })

  it('keeps change review local only', () => {
    const reviewChanges = taskLauncherTemplates.find((item) => item.labelKey === 'task.reviewChanges')
    expect(reviewChanges).toBeTruthy()
    const prompt = t(reviewChanges!.promptKey)
    expect(prompt).toContain('Git 变更')
    expect(prompt).toContain('不要推送远端')
  })

  it('opens relevant context panels for actionable starters', () => {
    expect(getTaskLauncherTargetTab('task.reviewChanges')).toBe('changes')
    expect(getTaskLauncherTargetTab('task.fixValidation')).toBe('diagnostics')
    expect(getTaskLauncherTargetTab('task.snapshotReview')).toBe('snapshot')
    expect(getTaskLauncherTargetTab('task.localGate')).toBe('diagnostics')
    expect(getTaskLauncherTargetTab('task.continue')).toBeUndefined()
  })

  it('keeps Codex-like workbench actions close to diff, validation, and snapshot review', () => {
    expect(taskWorkbenchActions.map((item) => item.labelKey)).toEqual([
      'task.continue',
      'task.reviewChanges',
      'task.fixValidation',
      'task.snapshotReview',
      'task.localGate',
    ])
    expect(taskWorkbenchActions.find((item) => item.labelKey === 'task.snapshotReview')?.tab).toBe('snapshot')
    expect(t('task.prompt.snapshotReview')).toContain('只读恢复计划')
    expect(t('task.prompt.snapshotReview')).toContain('不要执行自动恢复或回滚')
  })

  it('keeps inline task actions focused on the running conversation loop', () => {
    expect(taskInlineActions.map((item) => item.labelKey)).toEqual([
      'task.continue',
      'task.fixValidation',
      'task.reviewChanges',
    ])
    expect(taskInlineActions.find((item) => item.labelKey === 'task.fixValidation')?.tab).toBe('diagnostics')
    expect(taskInlineActions.find((item) => item.labelKey === 'task.reviewChanges')?.tab).toBe('changes')
  })

  it('formats task action titles with descriptions for compact buttons', () => {
    expect(taskActionTitle('继续推进', '接上当前进度')).toBe('继续推进 · 接上当前进度')
    expect(taskActionTitle('看变更', '')).toBe('看变更')
  })
})
