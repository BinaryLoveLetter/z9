import { describe, expect, it } from 'vitest'
import { cacheHealthMeta, formatPercent, formatTokens, tokenMixPercentages } from './CostTab'
import type { TranslationKey } from '../../i18n'

const t = (key: TranslationKey) => key

describe('CostTab helpers', () => {
  it('formats percentages and token counts', () => {
    expect(formatPercent(0.1234)).toBe('12.3%')
    expect(formatPercent(undefined)).toBe('—')
    expect(formatTokens(950)).toBe('950')
    expect(formatTokens(12_300)).toBe('12.3K')
    expect(formatTokens(1_250_000)).toBe('1.3M')
  })

  it('classifies cache health by calls and hit rate', () => {
    expect(cacheHealthMeta(0.5, 3, t).label).toBe('cost.cacheGood')
    expect(cacheHealthMeta(0.2, 3, t).label).toBe('cost.cacheReview')
    expect(cacheHealthMeta(0.05, 3, t).label).toBe('cost.cacheCold')
    expect(cacheHealthMeta(0.5, 0, t).label).toBe('cost.cacheNoCalls')
  })

  it('splits input tokens into fresh/read/write cache mix', () => {
    expect(tokenMixPercentages({ input_tokens: 100, cache_read_tokens: 25, cache_creation_tokens: 15 })).toEqual({
      fresh: 60,
      cacheRead: 25,
      cacheWrite: 15,
    })
    expect(tokenMixPercentages({ input_tokens: 0 })).toEqual({ fresh: 0, cacheRead: 0, cacheWrite: 0 })
  })
})
