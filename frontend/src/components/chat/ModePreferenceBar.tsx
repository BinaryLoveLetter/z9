import { memo } from 'react'
import { Code2, MessageCircle, ScrollText, ShieldCheck, SlidersHorizontal } from 'lucide-react'
import { useTranslation, type TranslationKey } from '../../i18n'
import { useSettingsStore, type ApprovalMode, type WorkMode } from '../../store/settingsStore'

const workModeOptions: { mode: WorkMode; icon: typeof Code2; labelKey: TranslationKey; titleKey: TranslationKey }[] = [
  { mode: 'coding', icon: Code2, labelKey: 'header.workModeCoding', titleKey: 'settings.workMode.codingDesc' },
  { mode: 'daily', icon: MessageCircle, labelKey: 'header.workModeDaily', titleKey: 'settings.workMode.dailyDesc' },
]

const approvalLabelKeys: Record<ApprovalMode, TranslationKey> = {
  manual: 'modeBar.approvalManual',
  'review-only': 'modeBar.approvalReview',
  auto: 'modeBar.approvalAuto',
}

export type ModePreferenceSummary = {
  workModeLabelKey: TranslationKey
  verboseLabelKey: TranslationKey
  verboseTitleKey: TranslationKey
  approvalLabelKey: TranslationKey
  approvalTone: 'manual' | 'review' | 'auto'
}

export function modePreferenceSummary(
  workMode: WorkMode,
  verboseTools: boolean,
  approvalMode: ApprovalMode,
): ModePreferenceSummary {
  return {
    workModeLabelKey: workMode === 'daily' ? 'header.workModeDaily' : 'header.workModeCoding',
    verboseLabelKey: verboseTools ? 'modeBar.verboseToolsOn' : 'modeBar.verboseToolsOff',
    verboseTitleKey: verboseTools ? 'modeBar.verboseToolsOnTitle' : 'modeBar.verboseToolsOffTitle',
    approvalLabelKey: approvalLabelKeys[approvalMode],
    approvalTone: approvalMode === 'auto' ? 'auto' : approvalMode === 'review-only' ? 'review' : 'manual',
  }
}

function openSettings() {
  document.dispatchEvent(new CustomEvent('alaric-open-settings'))
}

function ModePreferenceBar() {
  const { t } = useTranslation()
  const workMode = useSettingsStore((s) => s.workMode)
  const setWorkMode = useSettingsStore((s) => s.setWorkMode)
  const verboseTools = useSettingsStore((s) => s.verboseTools)
  const toggleVerboseTools = useSettingsStore((s) => s.toggleVerboseTools)
  const approvalMode = useSettingsStore((s) => s.approvalMode)
  const summary = modePreferenceSummary(workMode, verboseTools, approvalMode)

  return (
    <div className="chat-mode-bar" aria-label={t('modeBar.label')}>
      <div className="chat-mode-bar-primary">
        <div className="chat-mode-switch" role="group" aria-label={t('header.workMode')}>
          {workModeOptions.map(({ mode, icon: Icon, labelKey, titleKey }) => {
            const active = workMode === mode
            return (
              <button
                key={mode}
                type="button"
                aria-pressed={active}
                onClick={() => setWorkMode(mode)}
                className="chat-mode-option ui-focus-ring"
                title={t(titleKey)}
              >
                <Icon size={13} />
                <span>{t(labelKey)}</span>
              </button>
            )
          })}
        </div>
        <button
          type="button"
          aria-pressed={verboseTools}
          onClick={toggleVerboseTools}
          className="chat-mode-chip ui-focus-ring"
          title={t(summary.verboseTitleKey)}
        >
          <ScrollText size={13} />
          <span>{t(summary.verboseLabelKey)}</span>
        </button>
        <button
          type="button"
          onClick={openSettings}
          className="chat-mode-chip chat-mode-chip-muted ui-focus-ring"
          data-tone={summary.approvalTone}
          title={t('modeBar.openApproval')}
        >
          <ShieldCheck size={13} />
          <span>{t(summary.approvalLabelKey)}</span>
        </button>
      </div>
      <button
        type="button"
        onClick={openSettings}
        className="chat-mode-settings ui-focus-ring"
        title={t('modeBar.openPreferences')}
        aria-label={t('modeBar.openPreferences')}
      >
        <SlidersHorizontal size={14} />
        <span>{t('modeBar.preferences')}</span>
      </button>
    </div>
  )
}

export default memo(ModePreferenceBar)
