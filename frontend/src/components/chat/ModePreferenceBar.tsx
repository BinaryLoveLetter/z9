import { memo } from 'react'
import { Code2, MessagesSquare, PanelRight, ScrollText, ShieldCheck, SlidersHorizontal } from 'lucide-react'
import { useTranslation, type TranslationKey } from '../../i18n'
import { useSettingsStore, type ApprovalMode, type WorkMode } from '../../store/settingsStore'
import { useChatStore } from '../../store/chatStore'
import { useSessionStore } from '../../store/sessionStore'

const workModeOptions: { mode: WorkMode; icon: typeof Code2; labelKey: TranslationKey; titleKey: TranslationKey }[] = [
  { mode: 'daily', icon: MessagesSquare, labelKey: 'header.workModeDaily', titleKey: 'settings.workMode.dailyDesc' },
  { mode: 'coding', icon: Code2, labelKey: 'header.workModeCoding', titleKey: 'settings.workMode.codingDesc' },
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
  const collaborationPanelVisible = useSettingsStore((s) => s.collaborationPanelVisible)
  const toggleCollaborationPanel = useSettingsStore((s) => s.toggleCollaborationPanel)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const mobileInspectorOpen = useSettingsStore((s) => s.mobileInspectorOpen)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const running = useChatStore((s) => s.running)
  const evidenceCount = useChatStore((s) => s.messages.reduce((count, message) => (
    count + (message.role === 'tool_result' ? 1 : 0) + (message.images?.length || 0)
  ), 0))
  const currentTitle = useSessionStore((s) => s.sessions.find((session) => session.id === s.currentSessionId)?.title || '')
  const summary = modePreferenceSummary(workMode, verboseTools, approvalMode)
  const collaborationPanelOpen = isMobile ? mobileInspectorOpen : collaborationPanelVisible

  const toggleEvidencePanel = () => {
    if (isMobile) setMobileInspectorOpen(!mobileInspectorOpen)
    else toggleCollaborationPanel()
  }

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
        {workMode === 'daily' && (
          <div className="chat-mode-context" aria-live="polite">
            <span className={`chat-mode-context-dot ${running ? 'is-running' : ''}`} />
            <span className="chat-mode-context-copy">
              <span className="chat-mode-context-title">{currentTitle || t('modeBar.newCollaboration')}</span>
              <span className="chat-mode-context-status">{t(running ? 'modeBar.collaborationProcessing' : 'modeBar.collaborationReady')}</span>
            </span>
          </div>
        )}
        {workMode === 'coding' && <div className="chat-mode-preferences">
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
        </div>}
      </div>
      <div className="chat-mode-bar-actions">
        {workMode === 'daily' && (
          <button
            type="button"
            aria-pressed={collaborationPanelOpen}
            onClick={toggleEvidencePanel}
            className="chat-mode-settings chat-mode-evidence ui-focus-ring"
            title={t('modeBar.evidenceCount', { count: evidenceCount })}
            aria-label={t('modeBar.evidenceCount', { count: evidenceCount })}
          >
            <PanelRight size={14} />
            <span>{t('modeBar.evidence')}</span>
            {evidenceCount > 0 && <span className="chat-mode-evidence-count">{evidenceCount}</span>}
          </button>
        )}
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
    </div>
  )
}

export default memo(ModePreferenceBar)
