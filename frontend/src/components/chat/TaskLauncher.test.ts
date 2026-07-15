import { describe, expect, it } from 'vitest'
import { t } from '../../i18n'
import {
  getTaskLauncherTargetTab,
  isTaskInlineActionEmphasized,
  prioritizeTaskInlineActions,
  taskActionTitle,
  taskDailyActions,
  taskInlineActions,
  taskLauncherTemplates,
  taskWorkbenchActions,
} from './TaskLauncher'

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

  it('keeps daily mode starters conversational instead of coding-first', () => {
    expect(taskDailyActions.map((item) => item.labelKey)).toEqual([
      'task.dailyAnalyzeAccount',
      'task.dailyResearch',
      'task.dailySummarize',
      'task.dailyPlan',
    ])
    expect(t('task.dailyTitle')).toContain('完成')
    expect([
      t('task.dailyAnalyzeAccount'),
      t('task.dailyResearch'),
      t('task.dailySummarize'),
      t('task.dailyPlan'),
    ].every((label) => label.length <= 4)).toBe(true)
    expect(t('task.prompt.dailyAnalyzeAccount')).toContain('事实、推断和数据缺失')
    expect(taskDailyActions.every((item) => item.tab === undefined)).toBe(true)
  })

  it('keeps inline task actions focused on the running conversation loop', () => {
    expect(taskInlineActions.map((item) => item.labelKey)).toEqual([
      'task.continue',
      'task.fixValidation',
      'task.reviewChanges',
      'task.localGate',
    ])
    expect(taskInlineActions.find((item) => item.labelKey === 'task.fixValidation')?.tab).toBe('diagnostics')
    expect(taskInlineActions.find((item) => item.labelKey === 'task.reviewChanges')?.tab).toBe('changes')
    expect(taskInlineActions.find((item) => item.labelKey === 'task.localGate')?.tab).toBe('diagnostics')
  })

  it('formats task action titles with descriptions for compact buttons', () => {
    expect(taskActionTitle('继续推进', '接上当前进度')).toBe('继续推进 · 接上当前进度')
    expect(taskActionTitle('看变更', '')).toBe('看变更')
  })

  it('prioritizes inline actions from the latest validation state', () => {
    expect(prioritizeTaskInlineActions(taskInlineActions, 'failed')[0].labelKey).toBe('task.fixValidation')
    expect(prioritizeTaskInlineActions(taskInlineActions, 'not_run')[0].labelKey).toBe('task.localGate')
    expect(prioritizeTaskInlineActions(taskInlineActions, 'passed')[0].labelKey).toBe('task.continue')
  })

  it('emphasizes the action matching validation risk', () => {
    expect(isTaskInlineActionEmphasized('task.fixValidation', 'failed')).toBe(true)
    expect(isTaskInlineActionEmphasized('task.localGate', 'pending')).toBe(true)
    expect(isTaskInlineActionEmphasized('task.reviewChanges', 'failed')).toBe(false)
    expect(isTaskInlineActionEmphasized('task.continue', 'passed')).toBe(false)
  })
})
