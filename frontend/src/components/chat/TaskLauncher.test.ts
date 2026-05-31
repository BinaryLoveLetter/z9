import { describe, expect, it } from 'vitest'
import { taskLauncherTemplates } from './TaskLauncher'

describe('taskLauncherTemplates', () => {
  it('keeps the personal task starter set stable', () => {
    expect(taskLauncherTemplates.map((item) => item.labelKey)).toEqual([
      'task.continue',
      'task.fixValidation',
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
})
