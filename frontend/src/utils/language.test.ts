import { describe, expect, it } from 'vitest'
import { detectLang } from './language'

describe('detectLang', () => {
  it('maps common source file extensions', () => {
    expect(detectLang('main.go')).toBe('go')
    expect(detectLang('App.tsx')).toBe('typescript')
    expect(detectLang('script.js')).toBe('javascript')
    expect(detectLang('README.md')).toBe('markdown')
  })

  it('falls back to plaintext for unknown or extensionless files', () => {
    expect(detectLang('Dockerfile')).toBe('plaintext')
    expect(detectLang('archive.unknown')).toBe('plaintext')
  })
})
