import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it, vi } from 'vitest'
import SettingsPanel, { getFallbackModelProviderDefault } from './SettingsPanel'

vi.mock('../../i18n', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    locale: 'zh',
    setLocale: vi.fn(),
  }),
}))

describe('SettingsPanel model provider settings', () => {
  it('offers MiMo without exposing a model API key in rendered settings', () => {
    const html = renderToStaticMarkup(<SettingsPanel onClose={vi.fn()} />)

    expect(html).toContain('<option value="mimo">mimo</option>')
    expect(html).toMatch(/type="password"[^>]*value=""/)
    expect(html).toContain('autoComplete="new-password"')
  })

  it('uses the MiMo Token Plan endpoint when provider defaults are unavailable', () => {
    expect(getFallbackModelProviderDefault('mimo')).toEqual({
      baseUrl: 'https://token-plan-cn.xiaomimimo.com/v1',
      model: 'mimo-v2.5-pro',
    })
  })
})
