import { describe, expect, it } from 'vitest'
import { summarizeWorkflowChanges, workflowValidationCommand, workflowValidationStatus } from './WorkflowSummary'

describe('WorkflowSummary helpers', () => {
  it('summarizes Git changes with normalized kinds and safe line counts', () => {
    expect(summarizeWorkflowChanges([
      { file: 'new.ts', kind: 'added', additions: 10, deletions: 0 },
      { file: 'old.ts', kind: 'deleted', additions: 0, deletions: 8 },
      { file: 'rename.ts', kind: 'renamed', additions: 3, deletions: -1 },
      { file: 'config.json', kind: 'modify', additions: undefined, deletions: 2 },
    ])).toEqual({
      total: 4,
      added: 1,
      modified: 2,
      deleted: 1,
      additions: 13,
      deletions: 10,
    })
  })

  it('prefers explicit report validation status over evidence status', () => {
    expect(workflowValidationStatus({
      latestStatus: 'done',
      report: { validation: { status: 'passed' } },
      validationEvidence: { status: 'failed' },
    })).toBe('passed')
  })

  it('infers validation status from concrete validation items when status is absent', () => {
    expect(workflowValidationStatus({
      latestStatus: 'done',
      validationEvidence: {
        executed: [
          { command: 'npm test', status: 'failed' },
          { command: 'npm run lint', status: 'passed' },
        ],
      },
    })).toBe('failed')
  })

  it('uses not_run when no validation evidence exists', () => {
    expect(workflowValidationStatus({ latestStatus: 'done' })).toBe('not_run')
  })

  it('selects the most actionable validation command', () => {
    expect(workflowValidationCommand({
      latestStatus: 'done',
      report: {
        validation: {
          results: [
            { command: 'npm run lint', status: 'passed' },
            { command: 'npm test', status: 'failed' },
          ],
        },
      },
      validationEvidence: {
        executed: [
          { command: 'npm run build', status: 'failed' },
        ],
      },
    })).toBe('npm run build')
  })
})
