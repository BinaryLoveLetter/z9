// OnboardingWizard — 3-step first-use guide
// Toggle: settingsStore.onboardingEnabled

import { useState } from 'react'
import { ArrowRight, Check, X } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { useTranslation } from '../../i18n'
import { readString, writeString } from '../../utils/storage'
import { formatShortcut, useShortcutConfig } from '../../utils/shortcuts'

export default function OnboardingWizard() {
  const { t } = useTranslation()
  const [step, setStep] = useState(0)
  const [dismissed, setDismissed] = useState(readString('alaric-onboarding-done') === 'true')
  const setInput = useChatStore((s) => s.setInput)
  const messageCount = useChatStore((s) => s.messages.length)
  const onboardingEnabled = useSettingsStore((s) => s.onboardingEnabled)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const shortcuts = useShortcutConfig()

  const STEPS = [
    {
      icon: '👋',
      title: t('onboarding.welcome'),
      desc: t('onboarding.tagline'),
    },
    {
      icon: '💡',
      title: t('onboarding.tryThese'),
      desc: t('onboarding.hint'),
      tasks: [
        { label: `🐛 ${t('onboarding.bugFix')}`, prompt: t('onboarding.bugFixPrompt') },
        { label: `✨ ${t('onboarding.feature')}`, prompt: t('onboarding.featurePrompt') },
        { label: `📝 ${t('onboarding.docs')}`, prompt: t('onboarding.docsPrompt') },
      ],
    },
    {
      icon: '🚀',
      title: t('onboarding.start'),
      desc: t('onboarding.inputHint', { shortcut: formatShortcut(shortcuts.sendMessage) }),
    },
  ]

  if (!onboardingEnabled || dismissed || messageCount > 0) return null

  const finish = () => {
    writeString('alaric-onboarding-done', 'true')
    setDismissed(true)
  }

  const current = STEPS[step]
  const currentDesc = current.desc

  return (
    <div className={`fixed inset-0 z-[180] flex pointer-events-none ${isMobile ? 'items-start justify-center p-3 pt-16' : 'items-end justify-end p-4 pb-20'}`}>
      <div className="pointer-events-auto w-[320px] max-w-[92vw] mr-1 mb-1 rounded-lg overflow-hidden shadow-2xl" style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }}>
        {/* Progress bar */}
        <div className="flex h-0.5">
          {STEPS.map((_, i) => (
            <div key={i} className="flex-1 transition-colors" style={{ background: i <= step ? 'var(--accent)' : 'var(--border)' }} />
          ))}
        </div>

        <div className="p-5 text-center">
          <div className="text-3xl mb-2.5">{current.icon}</div>
          <div className="text-base font-semibold mb-1.5" style={{ color: 'var(--text)' }}>{current.title}</div>
          <div className="text-sm mb-3.5" style={{ color: 'var(--text2)' }}>{currentDesc}</div>

          {/* Task templates (step 2) */}
          {'tasks' in current && current.tasks && (
            <div className="flex flex-wrap justify-center gap-2 mb-3.5">
              {current.tasks.map((task) => (
                <button key={task.label}
                  type="button"
                  onClick={() => { setInput(task.prompt); finish() }}
                  className="px-3 py-1.5 rounded-md text-xs font-medium transition-colors hover:opacity-80"
                  style={{ background: 'var(--bg3)', color: 'var(--text)', border: '1px solid var(--border)' }}>
                  {task.label}
                </button>
              ))}
            </div>
          )}

          {/* Navigation */}
          <div className="flex items-center justify-between">
            <button type="button" onClick={finish} className="text-xs" style={{ color: 'var(--text2)' }}>
              <X size={14} className="inline mr-1" />{t('onboarding.skip')}
            </button>
            <div className="flex gap-1">
              {STEPS.map((_, i) => (
                <span key={i} className="w-2 h-2 rounded-full" style={{ background: i === step ? 'var(--accent)' : 'var(--border)' }} />
              ))}
            </div>
            {step < STEPS.length - 1 ? (
              <button type="button" onClick={() => setStep(step + 1)} className="flex items-center gap-1 text-xs font-medium"
                style={{ color: 'var(--accent)' }}>
                {t('onboarding.next')} <ArrowRight size={12} />
              </button>
            ) : (
              <button type="button" onClick={finish} className="flex items-center gap-1 text-xs font-medium"
                style={{ color: 'var(--green)' }}>
                <Check size={14} /> {t('onboarding.begin')}
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
