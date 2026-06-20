import { useEffect, useState } from 'react'
import { X, Monitor, Zap, Settings, Shield, Eye, Sparkles, Bell, Wrench, GitBranch } from 'lucide-react'
import { useSettingsStore, type ApprovalMode } from '../../store/settingsStore'
import { logoutAuthSession } from '../../services/auth'
import { useTranslation, type Locale, type TranslationKey } from '../../i18n'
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
  { key: 'verboseTools', labelKey: 'settings.verboseTools', descKey: 'settings.verboseToolsDesc', icon: Eye, category: 'features' },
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

export default function SettingsPanel({ onClose }: SettingsPanelProps) {
  const store = useSettingsStore()
  const { t, locale, setLocale } = useTranslation()
  const shortcuts = useShortcutConfig()
  const [recording, setRecording] = useState<ShortcutActionId | null>(null)
  const [shortcutError, setShortcutError] = useState('')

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
      <div className="w-[520px] max-h-[85vh] rounded-xl overflow-hidden shadow-2xl flex flex-col" style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }} onClick={(e) => e.stopPropagation()}>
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
              <div className="flex items-center gap-2">
                {(['zh', 'en'] as Locale[]).map((item) => (
                  <button key={item}
                    type="button"
                    aria-pressed={locale === item}
                    onClick={() => setLocale(item)}
                    className="flex-1 px-3 py-2 rounded text-xs transition-colors"
                    style={{
                      background: locale === item ? 'var(--accent)' : 'var(--bg3)',
                      color: locale === item ? '#fff' : 'var(--text2)',
                    }}>
                    {t(item === 'zh' ? 'settings.language.zh' : 'settings.language.en')}
                  </button>
                ))}
              </div>
            </div>
            <div className="flex items-center gap-2 mb-2">
                {(['dark', 'light'] as const).map((themeOption) => (
                  <button key={themeOption}
                    type="button"
                    aria-pressed={store.theme === themeOption}
                    onClick={() => store.theme !== themeOption && store.toggleTheme()}
                    className="flex-1 px-3 py-2 rounded text-xs transition-colors"
                  style={{
                    background: store.theme === themeOption ? 'var(--accent)' : 'var(--bg3)',
                    color: store.theme === themeOption ? '#fff' : 'var(--text2)',
                  }}>
                  {themeOption === 'dark' ? t('settings.dark') : t('settings.light')}
                </button>
              ))}
            </div>
            <label className="flex items-center gap-2.5 cursor-pointer">
              <Bell size={13} style={{ color: store.desktopNotify ? 'var(--accent)' : 'var(--text2)' }} />
              <span className="text-xs flex-1" style={{ color: store.desktopNotify ? 'var(--text)' : 'var(--text2)' }}>{t('settings.desktopNotify')}</span>
              <ToggleSwitch checked={store.desktopNotify} onChange={() => store.toggleDesktopNotify()} />
            </label>
            <label className="flex items-center gap-2.5 cursor-pointer mt-2">
              <Monitor size={13} style={{ color: store.themeAuto ? 'var(--accent)' : 'var(--text2)' }} />
              <span className="text-xs flex-1" style={{ color: store.themeAuto ? 'var(--text)' : 'var(--text2)' }}>{t('settings.themeAuto')}</span>
              <ToggleSwitch checked={store.themeAuto} onChange={() => store.setThemeAuto(!store.themeAuto)} />
            </label>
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
