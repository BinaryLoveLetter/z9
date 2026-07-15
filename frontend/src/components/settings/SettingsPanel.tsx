import { useCallback, useEffect, useState } from 'react'
import { X, Monitor, Zap, Settings, Shield, Eye, Sparkles, Bell, Wrench, GitBranch, KeyRound, RefreshCw, CheckCircle2, AlertTriangle, Code2, MessageCircle, SlidersHorizontal } from 'lucide-react'
import { useSettingsStore, type ApprovalMode, type WorkMode } from '../../store/settingsStore'
import { fetchWithAuth, logoutAuthSession } from '../../services/auth'
import { useTranslation, type Locale, type TranslationKey } from '../../i18n'
import { withTraceHeader } from '../../utils/trace'
import {
  defaultShortcutConfig,
  formatShortcut,
  getShortcutConflictLabelKey,
  isValidShortcut,
  resetShortcutBinding,
  resetShortcutConfig,
  setShortcutBinding,
  shortcutActions,
  shortcutFromKeyboardEvent,
  useShortcutConfig,
  type ShortcutActionId,
} from '../../utils/shortcuts'

interface SettingsPanelProps {
  onClose: () => void
}

interface ToggleDef {
  key: keyof ReturnType<typeof useSettingsStore.getState>
  labelKey: TranslationKey
  descKey: TranslationKey
  icon: typeof Sparkles
  category: 'features' | 'upcoming'
}

const toggles: ToggleDef[] = [
  { key: 'storylineEnabled', labelKey: 'settings.storyline', descKey: 'settings.storylineDesc', icon: Sparkles, category: 'features' },
  { key: 'achievementsEnabled', labelKey: 'settings.achievements', descKey: 'settings.achievementsDesc', icon: Bell, category: 'features' },
  { key: 'mcpEnabled', labelKey: 'settings.mcp', descKey: 'settings.mcpDesc', icon: Wrench, category: 'features' },
  { key: 'healthReportEnabled', labelKey: 'settings.healthReport', descKey: 'settings.healthReportDesc', icon: Monitor, category: 'features' },
  { key: 'digestEnabled', labelKey: 'settings.digest', descKey: 'settings.digestDesc', icon: Settings, category: 'features' },
  { key: 'contextHintsEnabled', labelKey: 'settings.contextHints', descKey: 'settings.contextHintsDesc', icon: Eye, category: 'features' },
  { key: 'diffEditorEnabled', labelKey: 'settings.diffEditor', descKey: 'settings.diffEditorDesc', icon: GitBranch, category: 'features' },
  { key: 'onboardingEnabled', labelKey: 'settings.onboarding', descKey: 'settings.onboardingDesc', icon: Sparkles, category: 'features' },
  { key: 'contextMenuEnabled', labelKey: 'settings.contextMenu', descKey: 'settings.contextMenuDesc', icon: Monitor, category: 'features' },
  { key: 'dataExportEnabled', labelKey: 'settings.dataExport', descKey: 'settings.dataExportDesc', icon: Settings, category: 'features' },
  { key: 'memoryEnabled', labelKey: 'settings.memory', descKey: 'settings.memoryDesc', icon: Sparkles, category: 'features' },
]

const approvalModes: { mode: ApprovalMode; labelKey: TranslationKey; descKey: TranslationKey }[] = [
  { mode: 'manual', labelKey: 'settings.approval.manual', descKey: 'settings.approval.manualDesc' },
  { mode: 'review-only', labelKey: 'settings.approval.review', descKey: 'settings.approval.reviewDesc' },
  { mode: 'auto', labelKey: 'settings.approval.auto', descKey: 'settings.approval.autoDesc' },
]

const workModeOptions: { mode: WorkMode; icon: typeof Code2; labelKey: TranslationKey; descKey: TranslationKey }[] = [
  { mode: 'coding', icon: Code2, labelKey: 'settings.workMode.coding', descKey: 'settings.workMode.codingDesc' },
  { mode: 'daily', icon: MessageCircle, labelKey: 'settings.workMode.daily', descKey: 'settings.workMode.dailyDesc' },
]

interface ModelSettingsStatus {
  ok: boolean
  provider: string
  base_url: string
  model: string
  env_var?: string
  credential_loaded: boolean
  credential_source: string
  runtime_only: boolean
  provider_defaults?: Record<string, ModelSettingsProviderDefault>
}

interface ModelSettingsProviderDefault {
  base_url?: string
  model?: string
  env_var?: string
}

interface ModelSettingsResult {
  ok: boolean
  applied: boolean
  status: string
  reason: string
  message: string
  provider?: string
  base_url?: string
  model?: string
  credential_loaded?: boolean
  credential_source?: string
  duration_ms?: number
  http_status?: number
  assistant_preview?: string
  error_preview?: string
  runtime_only?: boolean
  stores_secret_value?: boolean
  stores_full_response?: boolean
}

interface ModelSettingsModelsResult {
  ok: boolean
  status: string
  reason: string
  message: string
  models: string[]
  duration_ms?: number
  http_status?: number
  error_preview?: string
  runtime_only?: boolean
  stores_secret_value?: boolean
  stores_full_response?: boolean
}

interface ModelSettingsForm {
  provider: string
  baseUrl: string
  model: string
  apiKey: string
}

const modelProviderOptions = ['deepseek', 'openai', 'openrouter', 'minimax', 'mimo', 'groq', 'xai', 'azure', 'local', 'ollama']

const fallbackModelProviderDefaults: Record<string, Pick<ModelSettingsForm, 'baseUrl' | 'model'>> = {
  deepseek: { baseUrl: 'https://api.deepseek.com', model: 'deepseek-v4-pro' },
  openai: { baseUrl: 'https://api.openai.com/v1', model: 'gpt-4.1' },
  openrouter: { baseUrl: 'https://openrouter.ai/api/v1', model: 'openrouter-claude-sonnet-4' },
  minimax: { baseUrl: 'https://api.minimaxi.com/v1', model: 'minimax-m2.7' },
  mimo: { baseUrl: 'https://token-plan-cn.xiaomimimo.com/v1', model: 'mimo-v2.5-pro' },
  groq: { baseUrl: 'https://api.groq.com/openai/v1', model: 'llama-4-maverick' },
  xai: { baseUrl: 'https://api.x.ai/v1', model: 'grok-4' },
  azure: { baseUrl: '', model: '' },
  local: { baseUrl: '', model: '' },
  ollama: { baseUrl: 'http://localhost:11434/v1', model: '' },
}

export function getFallbackModelProviderDefault(provider: string): Pick<ModelSettingsForm, 'baseUrl' | 'model'> {
  return fallbackModelProviderDefaults[provider] || { baseUrl: '', model: '' }
}

const defaultModelForm: ModelSettingsForm = {
  provider: 'deepseek',
  baseUrl: getFallbackModelProviderDefault('deepseek').baseUrl,
  model: getFallbackModelProviderDefault('deepseek').model,
  apiKey: '',
}

function normalizeModelProviderDefaults(
  raw: ModelSettingsStatus['provider_defaults'],
): Record<string, Pick<ModelSettingsForm, 'baseUrl' | 'model'>> {
  if (!raw) return {}
  const out: Record<string, Pick<ModelSettingsForm, 'baseUrl' | 'model'>> = {}
  for (const [provider, item] of Object.entries(raw)) {
    if (!item) continue
    out[provider] = {
      baseUrl: typeof item.base_url === 'string' ? item.base_url : '',
      model: typeof item.model === 'string' ? item.model : '',
    }
  }
  return out
}

export default function SettingsPanel({ onClose }: SettingsPanelProps) {
  const store = useSettingsStore()
  const { t, locale, setLocale } = useTranslation()
  const shortcuts = useShortcutConfig()
  const [recording, setRecording] = useState<ShortcutActionId | null>(null)
  const [shortcutError, setShortcutError] = useState('')
  const [modelForm, setModelForm] = useState<ModelSettingsForm>(defaultModelForm)
  const [modelStatus, setModelStatus] = useState<ModelSettingsStatus | null>(null)
  const [modelResult, setModelResult] = useState<ModelSettingsResult | null>(null)
  const [modelOptions, setModelOptions] = useState<string[]>([])
  const [modelListResult, setModelListResult] = useState<ModelSettingsModelsResult | null>(null)
  const [modelProviderDefaults, setModelProviderDefaults] = useState(fallbackModelProviderDefaults)
  const [modelLoading, setModelLoading] = useState<'load' | 'models' | 'test' | 'apply' | ''>('')
  const modelBusy = modelLoading !== ''

  const refreshModelSettings = useCallback(async (showLoading = true) => {
    if (showLoading) setModelLoading('load')
    try {
      const res = await fetchWithAuth('/api/model/settings', {
        headers: withTraceHeader(),
      })
      const data = await res.json().catch(() => null) as ModelSettingsStatus | { error?: string } | null
      if (!res.ok || !data || !('provider' in data)) {
        const errorText = data && 'error' in data ? data.error : ''
        throw new Error(errorText || res.statusText)
      }
      setModelStatus(data)
      const providerDefaults = normalizeModelProviderDefaults(data.provider_defaults)
      if (Object.keys(providerDefaults).length > 0) {
        setModelProviderDefaults((prev) => ({ ...prev, ...providerDefaults }))
      }
      setModelForm((prev) => ({
        ...prev,
        provider: typeof data.provider === 'string' ? data.provider : prev.provider,
        baseUrl: typeof data.base_url === 'string' ? data.base_url : prev.baseUrl,
        model: typeof data.model === 'string' ? data.model : prev.model,
      }))
    } catch (err) {
      if (showLoading) {
        setModelResult({
          ok: false,
          applied: false,
          status: 'block',
          reason: 'status_load_failed',
          message: errorMessage(err) || t('settings.modelLoadFailed'),
        })
      }
    } finally {
      if (showLoading) setModelLoading('')
    }
  }, [t])

  useEffect(() => {
    const id = window.setTimeout(() => {
      void refreshModelSettings()
    }, 0)
    return () => window.clearTimeout(id)
  }, [refreshModelSettings])

  const buildModelSettingsPayload = (includeModel: boolean) => {
    const payload: Record<string, string | number> = {
      provider: modelForm.provider.trim(),
      base_url: modelForm.baseUrl.trim(),
      timeout_seconds: 30,
    }
    if (includeModel || modelForm.model.trim()) {
      payload.model = modelForm.model.trim()
    }
    payload['api_' + 'key'] = modelForm.apiKey.trim()
    return payload
  }

  const handleModelProviderChange = (provider: string) => {
    const defaults = modelProviderDefaults[provider] || getFallbackModelProviderDefault(provider)
    setModelForm((prev) => ({
      ...prev,
      provider,
      baseUrl: defaults.baseUrl,
      model: defaults.model,
      apiKey: '',
    }))
    setModelOptions([])
    setModelListResult(null)
    setModelResult(null)
  }

  const runModelSettings = async (action: 'test' | 'apply') => {
    setModelLoading(action)
    setModelResult(null)
    try {
      const res = await fetchWithAuth(`/api/model/settings/${action}`, {
        method: 'POST',
        headers: withTraceHeader({ 'Content-Type': 'application/json' }),
        body: JSON.stringify(buildModelSettingsPayload(true)),
      })
      const data = await res.json().catch(() => null) as (Partial<ModelSettingsResult> & { error?: string }) | null
      if (!res.ok) throw new Error(data?.error || res.statusText)
      const result: ModelSettingsResult = {
        ok: Boolean(data?.ok),
        applied: Boolean(data?.applied),
        status: String(data?.status || (data?.ok ? 'pass' : 'block')),
        reason: String(data?.reason || ''),
        message: String(data?.message || data?.error || ''),
        provider: data?.provider,
        base_url: data?.base_url,
        model: data?.model,
        credential_loaded: data?.credential_loaded,
        credential_source: data?.credential_source,
        duration_ms: data?.duration_ms,
        http_status: data?.http_status,
        assistant_preview: data?.assistant_preview,
        error_preview: data?.error_preview,
        runtime_only: data?.runtime_only,
        stores_secret_value: data?.stores_secret_value,
        stores_full_response: data?.stores_full_response,
      }
      setModelResult(result)
      if (action === 'apply' && result.ok && result.applied) {
        setModelForm((prev) => ({ ...prev, apiKey: '' }))
        await refreshModelSettings(false)
      }
    } catch (err) {
      setModelResult({
        ok: false,
        applied: false,
        status: 'block',
        reason: 'request_failed',
        message: errorMessage(err) || t('settings.modelRequestFailed'),
      })
    } finally {
      setModelLoading('')
    }
  }

  const loadProviderModels = async () => {
    setModelLoading('models')
    setModelListResult(null)
    try {
      const res = await fetchWithAuth('/api/model/settings/models', {
        method: 'POST',
        headers: withTraceHeader({ 'Content-Type': 'application/json' }),
        body: JSON.stringify(buildModelSettingsPayload(false)),
      })
      const data = await res.json().catch(() => null) as (Partial<ModelSettingsModelsResult> & { error?: string }) | null
      if (!res.ok) throw new Error(data?.error || res.statusText)
      const models = Array.isArray(data?.models)
        ? data.models.filter((model): model is string => typeof model === 'string' && model.trim() !== '')
        : []
      const result: ModelSettingsModelsResult = {
        ok: Boolean(data?.ok),
        status: String(data?.status || (data?.ok ? 'pass' : 'block')),
        reason: String(data?.reason || ''),
        message: String(data?.message || data?.error || ''),
        models,
        duration_ms: data?.duration_ms,
        http_status: data?.http_status,
        error_preview: data?.error_preview,
        runtime_only: data?.runtime_only,
        stores_secret_value: data?.stores_secret_value,
        stores_full_response: data?.stores_full_response,
      }
      setModelListResult(result)
      if (result.ok) {
        setModelOptions(models)
        setModelForm((prev) => (prev.model.trim() || models.length === 0 ? prev : { ...prev, model: models[0] }))
      }
    } catch (err) {
      setModelListResult({
        ok: false,
        status: 'block',
        reason: 'request_failed',
        message: errorMessage(err) || t('settings.modelListFailed'),
        models: [],
      })
    } finally {
      setModelLoading('')
    }
  }

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (recording) return
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  }, [onClose, recording])

  useEffect(() => {
    if (!recording) return
    const handler = (e: KeyboardEvent) => {
      e.preventDefault()
      e.stopPropagation()
      if (e.key === 'Escape') {
        setRecording(null)
        setShortcutError('')
        return
      }
      const binding = shortcutFromKeyboardEvent(e)
      if (!binding) return
      if (!isValidShortcut(binding)) {
        setShortcutError(t('shortcuts.invalid'))
        return
      }
      const conflictLabelKey = getShortcutConflictLabelKey(shortcuts, recording, binding)
      if (conflictLabelKey) {
        const conflictLabel = t(conflictLabelKey)
        setShortcutError(t('shortcuts.conflict').replace('{action}', conflictLabel))
        return
      }
      setShortcutBinding(recording, binding)
      setRecording(null)
      setShortcutError('')
    }
    document.addEventListener('keydown', handler, true)
    return () => document.removeEventListener('keydown', handler, true)
  }, [recording, shortcuts, t])

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="settings-title"
      className="fixed inset-0 z-[200] flex items-center justify-center settings-panel"
      style={{ background: 'rgba(0,0,0,0.5)' }}
      onClick={onClose}
    >
      <div className="w-[640px] max-w-[calc(100vw-2rem)] max-h-[85vh] rounded-xl overflow-hidden shadow-2xl flex flex-col" style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }} onClick={(e) => e.stopPropagation()}>
        <div className="flex items-center justify-between px-4 py-3 border-b shrink-0" style={{ borderColor: 'var(--border)' }}>
          <div className="flex items-center gap-2">
            <Settings size={16} style={{ color: 'var(--accent)' }} />
            <span id="settings-title" className="text-sm font-bold" style={{ color: 'var(--text)' }}>{t('settings.title')}</span>
          </div>
          <button
            type="button"
            aria-label={t('dialog.cancel')}
            onClick={onClose}
            className="p-1 rounded transition-colors hover:opacity-80"
            style={{ color: 'var(--text2)' }}
          ><X size={16} /></button>
        </div>

        <div className="overflow-y-auto flex-1">
          <Section icon={Monitor} title={t('settings.appearance')}>
            <div className="mb-2">
              <div className="mb-1.5 text-xs" style={{ color: 'var(--text2)' }}>{t('settings.language')}</div>
              <div className="settings-segment-row">
                {(['zh', 'en'] as Locale[]).map((item) => (
                  <button key={item}
                    type="button"
                    aria-pressed={locale === item}
                    onClick={() => setLocale(item)}
                    className="settings-segment-button ui-focus-ring"
                    style={{
                      background: locale === item ? 'var(--accent)' : 'var(--bg3)',
                      color: locale === item ? '#fff' : 'var(--text2)',
                    }}>
                    {t(item === 'zh' ? 'settings.language.zh' : 'settings.language.en')}
                  </button>
                ))}
              </div>
            </div>
            <div className="mt-3 mb-2">
              <div className="mb-1.5 text-xs" style={{ color: 'var(--text2)' }}>{t('settings.theme')}</div>
              <div className="settings-segment-row">
                {(['dark', 'light'] as const).map((themeOption) => (
                  <button key={themeOption}
                    type="button"
                    aria-pressed={store.theme === themeOption}
                    onClick={() => store.theme !== themeOption && store.toggleTheme()}
                    className="settings-segment-button ui-focus-ring"
                  style={{
                    background: store.theme === themeOption ? 'var(--accent)' : 'var(--bg3)',
                    color: store.theme === themeOption ? '#fff' : 'var(--text2)',
                  }}>
                  {themeOption === 'dark' ? t('settings.dark') : t('settings.light')}
                </button>
              ))}
              </div>
            </div>
            <label className="flex items-center gap-2.5 cursor-pointer mt-2">
              <Monitor size={13} style={{ color: store.themeAuto ? 'var(--accent)' : 'var(--text2)' }} />
              <span className="text-xs flex-1" style={{ color: store.themeAuto ? 'var(--text)' : 'var(--text2)' }}>{t('settings.themeAuto')}</span>
              <ToggleSwitch checked={store.themeAuto} onChange={() => store.setThemeAuto(!store.themeAuto)} />
            </label>
          </Section>

          <Section icon={SlidersHorizontal} title={t('settings.preferences')}>
            <div className="mb-2">
              <div className="mb-1.5 text-xs" style={{ color: 'var(--text2)' }}>{t('settings.workMode')}</div>
              <div className="grid grid-cols-2 gap-2">
                {workModeOptions.map(({ mode, icon: Icon, labelKey, descKey }) => (
                  <button
                    key={mode}
                    type="button"
                    aria-pressed={store.workMode === mode}
                    onClick={() => store.setWorkMode(mode)}
                    className="settings-mode-option ui-focus-ring"
                    style={{
                      background: store.workMode === mode ? 'color-mix(in srgb, var(--accent) 14%, var(--bg3))' : 'var(--bg3)',
                      borderColor: store.workMode === mode ? 'color-mix(in srgb, var(--accent) 28%, var(--border))' : 'var(--border)',
                    }}
                  >
                    <span className="settings-mode-icon" style={{ color: store.workMode === mode ? 'var(--accent)' : 'var(--text2)' }}>
                      <Icon size={14} />
                    </span>
                    <span className="min-w-0 flex-1 text-left">
                      <span className="block text-xs font-medium" style={{ color: 'var(--text)' }}>{t(labelKey)}</span>
                      <span className="block text-[10px] leading-snug" style={{ color: 'var(--text2)' }}>{t(descKey)}</span>
                    </span>
                  </button>
                ))}
              </div>
            </div>
            <div className="space-y-0.5">
              <ToggleRow
                icon={Bell}
                label={t('settings.desktopNotify')}
                desc={t('settings.desktopNotifyDesc')}
                checked={store.desktopNotify}
                onChange={() => store.toggleDesktopNotify()}
              />
              <ToggleRow
                icon={Eye}
                label={t('settings.verboseTools')}
                desc={t('settings.verboseToolsDesc')}
                checked={store.verboseTools}
                onChange={() => store.toggleVerboseTools()}
              />
            </div>
          </Section>

          <Section icon={KeyRound} title={t('settings.model')}>
            <div className="grid grid-cols-2 gap-2 mb-2">
              <label className="min-w-0">
                <span className="block mb-1 text-xs" style={{ color: 'var(--text2)' }}>{t('settings.modelProvider')}</span>
                <select
                  value={modelForm.provider}
                  onChange={(e) => handleModelProviderChange(e.target.value)}
                  className="w-full rounded px-2 py-1.5 text-xs outline-none"
                  style={modelFieldStyle}
                  disabled={modelBusy}
                >
                  {modelProviderOptions.map((provider) => (
                    <option key={provider} value={provider}>{provider}</option>
                  ))}
                </select>
              </label>
              <div className="min-w-0">
                <label htmlFor="settings-model-id" className="block mb-1 text-xs" style={{ color: 'var(--text2)' }}>{t('settings.modelId')}</label>
                <div className="flex items-center gap-1.5">
                  <input
                    id="settings-model-id"
                    value={modelForm.model}
                    onChange={(e) => setModelForm((prev) => ({ ...prev, model: e.target.value }))}
                    className="min-w-0 flex-1 rounded px-2 py-1.5 text-xs outline-none"
                    style={modelFieldStyle}
                    disabled={modelBusy}
                    list="settings-model-options"
                    spellCheck={false}
                  />
                  <button
                    type="button"
                    onClick={() => void loadProviderModels()}
                    disabled={modelBusy}
                    aria-label={t('settings.modelFetchModels')}
                    title={t('settings.modelFetchModelsTitle')}
                    className="h-7 w-7 rounded flex items-center justify-center transition-colors disabled:opacity-50"
                    style={{ background: 'var(--bg3)', color: 'var(--text2)' }}
                  >
                    <RefreshCw size={13} className={modelLoading === 'models' ? 'animate-spin' : ''} />
                  </button>
                </div>
                <datalist id="settings-model-options">
                  {modelOptions.map((model) => (
                    <option key={model} value={model} />
                  ))}
                </datalist>
              </div>
            </div>
            <label className="block mb-2">
              <span className="block mb-1 text-xs" style={{ color: 'var(--text2)' }}>{t('settings.modelBaseUrl')}</span>
              <input
                value={modelForm.baseUrl}
                onChange={(e) => {
                  setModelForm((prev) => ({ ...prev, baseUrl: e.target.value }))
                  setModelOptions([])
                  setModelListResult(null)
                }}
                className="w-full rounded px-2 py-1.5 text-xs outline-none"
                style={modelFieldStyle}
                disabled={modelBusy}
                placeholder="https://api.example.com/v1"
                spellCheck={false}
              />
            </label>
            <label className="block mb-2">
              <span className="block mb-1 text-xs" style={{ color: 'var(--text2)' }}>{t('settings.modelApiKey')}</span>
              <input
                value={modelForm.apiKey}
                onChange={(e) => {
                  setModelForm((prev) => ({ ...prev, apiKey: e.target.value }))
                  setModelOptions([])
                  setModelListResult(null)
                }}
                className="w-full rounded px-2 py-1.5 text-xs outline-none"
                style={modelFieldStyle}
                disabled={modelBusy}
                type="password"
                autoComplete="new-password"
                placeholder={t('settings.modelApiKeyPlaceholder')}
                spellCheck={false}
              />
            </label>
            <div className="grid grid-cols-2 gap-2 mb-2">
              <ModelMeta label={t('settings.modelCurrent')} value={modelStatus ? `${modelStatus.provider} / ${modelStatus.model}` : t('settings.modelNoStatus')} />
              <ModelMeta label={t('settings.modelCredential')} value={modelCredentialLabel(modelStatus, t)} tone={modelStatus?.credential_loaded ? 'pass' : 'block'} />
            </div>
            {modelStatus?.base_url && (
              <div className="mb-2 truncate rounded px-2 py-1 text-xs" style={{ background: 'var(--bg3)', color: 'var(--text2)' }} title={modelStatus.base_url}>
                {modelStatus.base_url}
              </div>
            )}
            {modelListResult && (
              <div
                role="status"
                className="mb-2 flex items-start gap-2 rounded px-2 py-2 text-xs"
                style={{ background: 'var(--bg3)', color: modelResultColor(modelListResult.status) }}
              >
                {modelListResult.ok ? <CheckCircle2 size={13} className="mt-0.5 shrink-0" /> : <AlertTriangle size={13} className="mt-0.5 shrink-0" />}
                <div className="min-w-0 flex-1">
                  <div className="font-medium" style={{ color: modelResultColor(modelListResult.status) }}>
                    {modelListResult.ok
                      ? t('settings.modelListLoaded', { count: modelListResult.models.length })
                      : modelListResult.message || t('settings.modelListFailed')}
                  </div>
                  {modelListResult.error_preview && (
                    <div className="mt-1 truncate" style={{ color: 'var(--text2)' }}>
                      {modelListResult.error_preview}
                    </div>
                  )}
                  <div className="mt-1 flex flex-wrap gap-2" style={{ color: 'var(--text2)', fontSize: 10 }}>
                    {modelListResult.duration_ms !== undefined && <span>{modelListResult.duration_ms}ms</span>}
                    {modelListResult.http_status !== undefined && modelListResult.http_status > 0 && <span>HTTP {modelListResult.http_status}</span>}
                    {modelListResult.runtime_only && <span>{t('settings.modelRuntimeOnly')}</span>}
                  </div>
                </div>
              </div>
            )}
            {modelResult && (
              <div
                role="status"
                className="mb-2 flex items-start gap-2 rounded px-2 py-2 text-xs"
                style={{ background: 'var(--bg3)', color: modelResultColor(modelResult.status) }}
              >
                {modelResult.ok ? <CheckCircle2 size={13} className="mt-0.5 shrink-0" /> : <AlertTriangle size={13} className="mt-0.5 shrink-0" />}
                <div className="min-w-0 flex-1">
                  <div className="font-medium" style={{ color: modelResultColor(modelResult.status) }}>
                    {modelResult.message || t('settings.modelResultUnknown')}
                  </div>
                  {(modelResult.error_preview || modelResult.assistant_preview) && (
                    <div className="mt-1 truncate" style={{ color: 'var(--text2)' }}>
                      {modelResult.error_preview || modelResult.assistant_preview}
                    </div>
                  )}
                  <div className="mt-1 flex flex-wrap gap-2" style={{ color: 'var(--text2)', fontSize: 10 }}>
                    {modelResult.duration_ms !== undefined && <span>{modelResult.duration_ms}ms</span>}
                    {modelResult.http_status !== undefined && modelResult.http_status > 0 && <span>HTTP {modelResult.http_status}</span>}
                    {modelResult.runtime_only && <span>{t('settings.modelRuntimeOnly')}</span>}
                  </div>
                </div>
              </div>
            )}
            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={() => void refreshModelSettings()}
                disabled={modelBusy}
                aria-label={t('settings.modelRefresh')}
                title={t('settings.modelRefresh')}
                className="h-8 w-8 rounded flex items-center justify-center transition-colors disabled:opacity-50"
                style={{ background: 'var(--bg3)', color: 'var(--text2)' }}
              >
                <RefreshCw size={13} className={modelLoading === 'load' ? 'animate-spin' : ''} />
              </button>
              <button
                type="button"
                onClick={() => void runModelSettings('test')}
                disabled={modelBusy}
                className="flex-1 h-8 rounded text-xs font-medium flex items-center justify-center gap-1.5 transition-colors disabled:opacity-50"
                style={{ background: 'var(--bg3)', color: 'var(--text)' }}
              >
                <Zap size={13} />
                {modelLoading === 'test' ? t('settings.modelLoading') : t('settings.modelTest')}
              </button>
              <button
                type="button"
                onClick={() => void runModelSettings('apply')}
                disabled={modelBusy}
                className="flex-1 h-8 rounded text-xs font-medium flex items-center justify-center gap-1.5 transition-colors disabled:opacity-50"
                style={{ background: 'var(--accent)', color: '#fff' }}
              >
                <CheckCircle2 size={13} />
                {modelLoading === 'apply' ? t('settings.modelLoading') : t('settings.modelApply')}
              </button>
            </div>
          </Section>

          <Section icon={Shield} title={t('settings.approval')}>
            <div className="space-y-1.5">
              {approvalModes.map(({ mode, labelKey, descKey }) => (
                <label key={mode}
                  className="flex items-start gap-2.5 px-3 py-2 rounded cursor-pointer transition-colors"
                  style={{ background: store.approvalMode === mode ? 'var(--bg3)' : 'transparent' }}>
                  <input
                    type="radio"
                    name="approval"
                    checked={store.approvalMode === mode}
                    onChange={() => store.setApprovalMode(mode)}
                    className="mt-0.5"
                  />
                  <div className="flex-1 min-w-0">
                    <div className="text-xs font-medium" style={{ color: 'var(--text)' }}>{t(labelKey)}</div>
                    <div className="text-xs mt-0.5" style={{ color: 'var(--text2)' }}>{t(descKey)}</div>
                  </div>
                </label>
              ))}
            </div>
            <ToggleRow
              icon={Zap}
              label={t('settings.heavyValidation')}
              desc={t('settings.heavyValidationDesc')}
              checked={store.autoRunHeavyValidation}
              onChange={() => store.toggleSetting('autoRunHeavyValidation')}
            />
          </Section>

          <Section icon={Zap} title={t('settings.activeFeatures')}>
            <div className="space-y-0.5">
              {toggles.filter((t) => t.category === 'features').map(({ key, labelKey, descKey, icon: Icon }) => (
                <ToggleRow key={key} icon={Icon} label={t(labelKey)} desc={t(descKey)} checked={store[key] as boolean} onChange={() => store.toggleSetting(key)} />
              ))}
            </div>
          </Section>

          <Section icon={Sparkles} title={t('settings.upcomingFeatures')}>
            <div className="space-y-0.5">
              {toggles.filter((t) => t.category === 'upcoming').map(({ key, labelKey, descKey, icon: Icon }) => (
                <ToggleRow key={key} icon={Icon} label={t(labelKey)} desc={t(descKey)} checked={store[key] as boolean} onChange={() => store.toggleSetting(key)} />
              ))}
            </div>
          </Section>

          <Section icon={Zap} title={t('settings.shortcuts')}>
            <div className="space-y-1.5 text-xs">
              {shortcutActions.map((action) => (
                <div key={action.id} className="flex items-center gap-2 py-0.5">
                  <span className="flex-1 min-w-0 truncate" style={{ color: 'var(--text2)' }}>{t(action.labelKey)}</span>
                  <kbd className="px-2 py-0.5 rounded text-xs" style={{ background: 'var(--bg3)', color: 'var(--accent)', fontFamily: 'var(--font-mono)' }}>
                    {recording === action.id ? t('shortcuts.recording') : formatShortcut(shortcuts[action.id])}
                  </kbd>
                  <button
                    type="button"
                    onClick={() => { setRecording(action.id); setShortcutError('') }}
                    className="px-2 py-0.5 rounded transition-colors"
                    style={{ background: 'var(--bg3)', color: 'var(--text2)' }}
                  >
                    {t('shortcuts.record')}
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      resetShortcutBinding(action.id)
                      setShortcutError('')
                      setRecording(null)
                    }}
                    disabled={shortcuts[action.id] === defaultShortcutConfig[action.id]}
                    className="px-2 py-0.5 rounded transition-colors disabled:opacity-40"
                    style={{ background: 'var(--bg3)', color: 'var(--text2)' }}
                  >
                    {t('shortcuts.reset')}
                  </button>
                </div>
              ))}
              {shortcutError && <div className="pt-1" style={{ color: 'var(--red)' }}>{shortcutError}</div>}
              <div className="flex justify-end pt-1">
                <button
                  type="button"
                  onClick={() => {
                    resetShortcutConfig()
                    setShortcutError('')
                    setRecording(null)
                  }}
                  className="px-2.5 py-1 rounded text-xs transition-colors"
                  style={{ background: 'var(--bg3)', color: 'var(--text2)' }}
                >
                  {t('shortcuts.resetAll')}
                </button>
              </div>
            </div>
          </Section>
        </div>

        <div className="px-4 py-3 border-t shrink-0 flex items-center justify-between" style={{ borderColor: 'var(--border)' }}>
          <button
            type="button"
            aria-label={t('settings.logout')}
            onClick={() => {
              logoutAuthSession().finally(() => {
                document.dispatchEvent(new CustomEvent('alaric-auth-logout'))
                onClose()
              })
            }}
            className="px-3 py-1.5 rounded text-xs transition-colors"
            style={{ background: 'var(--bg3)', color: 'var(--text2)' }}
          >
            {t('settings.logout')}
          </button>
          <div className="flex items-center gap-3">
            <span className="text-xs" style={{ color: 'var(--text2)' }}>{t('settings.autoSave')}</span>
            <button type="button"
              aria-label={t('settings.complete')}
              onClick={onClose}
              className="px-4 py-1.5 rounded text-xs font-medium transition-colors"
              style={{ background: 'var(--accent)', color: '#fff' }}>
              {t('settings.complete')}
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}

function Section({ icon: Icon, title, children }: { icon: typeof Settings; title: string; children: React.ReactNode }) {
  return (
    <div className="px-4 py-3" style={{ borderBottom: '1px solid var(--border)' }}>
      <div className="flex items-center gap-2 mb-2 text-xs font-medium" style={{ color: 'var(--text)' }}>
        <Icon size={13} />
        {title}
      </div>
      {children}
    </div>
  )
}

function ToggleRow({ icon: Icon, label, desc, checked, onChange }: {
  icon: typeof Sparkles; label: string; desc: string; checked: boolean; onChange: () => void
}) {
  return (
    <div
      role="switch"
      aria-checked={checked}
      tabIndex={0}
      onClick={onChange}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault()
          onChange()
        }
      }}
      className="flex items-center gap-2.5 px-2 py-1.5 rounded cursor-pointer transition-colors hover:opacity-90"
      style={{ background: checked ? 'var(--bg3)' : 'transparent' }}>
      <Icon size={13} style={{ color: checked ? 'var(--accent)' : 'var(--text2)', flexShrink: 0 }} />
      <div className="flex-1 min-w-0">
        <div className="text-xs font-medium" style={{ color: checked ? 'var(--text)' : 'var(--text2)' }}>{label}</div>
        <div className="text-xs mt-0.5" style={{ color: 'var(--text2)', fontSize: '10px' }}>{desc}</div>
      </div>
      <ToggleSwitch checked={checked} />
    </div>
  )
}

function ToggleSwitch({ checked, onChange }: { checked: boolean; onChange?: () => void }) {
  return (
    <div
      onClick={(e) => {
        if (!onChange) return
        e.preventDefault()
        onChange()
      }}
      className="relative w-9 h-5 rounded-full cursor-pointer transition-colors shrink-0"
      style={{ background: checked ? 'var(--accent)' : 'var(--border)' }}>
      <div className="absolute top-0.5 w-4 h-4 rounded-full bg-white transition-all shadow"
        style={{ left: checked ? 'calc(100% - 18px)' : '2px' }} />
    </div>
  )
}

const modelFieldStyle = {
  background: 'var(--bg3)',
  border: '1px solid var(--border)',
  color: 'var(--text)',
}

function ModelMeta({ label, value, tone }: { label: string; value: string; tone?: 'pass' | 'block' }) {
  const color = tone === 'pass' ? 'var(--green)' : tone === 'block' ? 'var(--red)' : 'var(--text)'
  return (
    <div className="min-w-0 rounded px-2 py-1.5" style={{ background: 'var(--bg3)' }}>
      <div className="text-[10px]" style={{ color: 'var(--text2)' }}>{label}</div>
      <div className="truncate text-xs font-medium" style={{ color }} title={value}>{value}</div>
    </div>
  )
}

function modelCredentialLabel(status: ModelSettingsStatus | null, t: (key: TranslationKey) => string): string {
  if (!status) return t('settings.modelNoStatus')
  if (!status.credential_loaded) return t('settings.modelCredentialMissing')
  if (status.credential_source === 'env') return `${t('settings.modelCredentialEnv')} ${status.env_var || ''}`.trim()
  if (status.credential_source === 'runtime') return t('settings.modelCredentialRuntime')
  if (status.credential_source === 'input') return t('settings.modelCredentialInput')
  return t('settings.modelCredentialLoaded')
}

function modelResultColor(status: string): string {
  if (status === 'pass') return 'var(--green)'
  if (status === 'review') return 'var(--orange)'
  return 'var(--red)'
}

function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message
  if (typeof err === 'string') return err
  return ''
}
