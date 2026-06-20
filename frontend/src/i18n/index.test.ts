import { describe, it, expect } from 'vitest'
import { t, getLocale, preloadLocale, setLocale } from './index'

const I18N_LOAD_TIMEOUT_MS = 15000

describe('i18n t function', () => {
  it('returns translation for existing key', () => {
    const result = t('app.name')
    expect(result).toBeTruthy()
    expect(typeof result).toBe('string')
  })

  it('returns zh translation by default', () => {
    const result = t('app.name')
    expect(result).toBe('Alaric')
  })

  it('returns fallback for non-existent key', () => {
    const result = t('non.existent.key' as any, 'fallback value')
    expect(result).toBe('fallback value')
  })

  it('returns key itself when no fallback', () => {
    const result = t('non.existent.key' as any)
    expect(result).toBe('non.existent.key')
  })

  it('returns valid string for known sidebar keys', () => {
    expect(t('sidebar.sessions')).toBeTruthy()
    expect(t('sidebar.newSession')).toBeTruthy()
    expect(t('sidebar.search')).toBeTruthy()
  })

  it('returns valid string for status keys', () => {
    expect(t('status.passed')).toBeTruthy()
    expect(t('status.failed')).toBeTruthy()
    expect(t('status.notRun')).toBeTruthy()
  })

  it('loads en translations on demand', async () => {
    const en = await preloadLocale('en')
    expect(en['settings.language.en']).toBe('English')
  }, I18N_LOAD_TIMEOUT_MS)

  it('switches locale after loading messages', async () => {
    await setLocale('en')
    expect(getLocale()).toBe('en')
    expect(t('settings.language.en')).toBe('English')

    await setLocale('zh')
    expect(getLocale()).toBe('zh')
  }, I18N_LOAD_TIMEOUT_MS)
})

describe('getLocale', () => {
  it('returns a valid locale', () => {
    const locale = getLocale()
    expect(['zh', 'en']).toContain(locale)
  })
})
