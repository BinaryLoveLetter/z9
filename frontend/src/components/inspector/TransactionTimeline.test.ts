import { describe, it, expect } from 'vitest'
import { transactionLabel, transactionTone } from './TransactionTimeline'
import type { Translate } from './runDetailsTypes'

// 透传 translate 函数，便于断言返回的 key
const t: Translate = (key: string) => key

describe('transactionLabel', () => {
  it('returns transactionStart key for start operation', () => {
    expect(transactionLabel('start', t)).toBe('events.transactionStart')
  })

  it('returns transactionCommit key for commit operation', () => {
    expect(transactionLabel('commit', t)).toBe('events.transactionCommit')
  })

  it('returns transactionRollback key for rollback operation', () => {
    expect(transactionLabel('rollback', t)).toBe('events.transactionRollback')
  })

  it('returns raw operation string for unknown operation', () => {
    expect(transactionLabel('unknown', t)).toBe('unknown')
    expect(transactionLabel('', t)).toBe('')
  })
})

describe('transactionTone', () => {
  it('returns green for commit operation', () => {
    expect(transactionTone('commit')).toBe('var(--green)')
  })

  it('returns orange for rollback operation', () => {
    expect(transactionTone('rollback')).toBe('var(--orange)')
  })

  it('returns accent for start and unknown operations', () => {
    expect(transactionTone('start')).toBe('var(--accent)')
    expect(transactionTone('unknown')).toBe('var(--accent)')
    expect(transactionTone('')).toBe('var(--accent)')
  })
})
