import { describe, expect, it } from 'vitest'
import { isRevertPlanNonDestructive, type SessionRevertPlan } from './SnapshotTab'

describe('isRevertPlanNonDestructive', () => {
  it('accepts missing or explicitly non-destructive plans', () => {
    expect(isRevertPlanNonDestructive(null)).toBe(true)
    expect(isRevertPlanNonDestructive({
      revert_plan: {
        executes_revert: false,
        destructive_command_generated: false,
      },
      sensitive_policy: {
        executes_revert: false,
        destructive_command_generated: false,
      },
    })).toBe(true)
  })

  it('flags execution or destructive-command declarations for review', () => {
    const riskyPlans: SessionRevertPlan[] = [
      { revert_plan: { executes_revert: true } },
      { revert_plan: { destructive_command_generated: true } },
      { sensitive_policy: { executes_revert: true } },
      { sensitive_policy: { destructive_command_generated: true } },
    ]

    for (const plan of riskyPlans) {
      expect(isRevertPlanNonDestructive(plan)).toBe(false)
    }
  })
})
