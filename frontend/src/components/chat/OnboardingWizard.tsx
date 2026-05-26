// OnboardingWizard — 3-step first-use guide
// Toggle: settingsStore.onboardingEnabled

import { useState } from 'react'
import { ArrowRight, Check, X } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'
import { readString, writeString } from '../../utils/storage'
import { formatShortcut, useShortcutConfig } from '../../utils/shortcuts'

const STEPS = [
  {
    icon: '👋',
    title: '欢迎使用 Alaric',
    desc: '你的 AI 编程伙伴，可以直接描述任务开始',
  },
  {
    icon: '💡',
    title: '试试这些',
    desc: '点击下方模板快速开始，或直接输入你的需求',
    tasks: [
      { label: '🐛 修复 Bug', prompt: '帮我修复以下 Bug：' },
      { label: '✨ 新功能', prompt: '帮我实现以下功能：' },
      { label: '📝 写文档', prompt: '帮我编写以下文档：' },
    ],
  },
  {
    icon: '🚀',
    title: '开始吧！',
    desc: '在下方输入框中描述你的任务',
  },
]

export default function OnboardingWizard() {
  const [step, setStep] = useState(0)
  const [dismissed, setDismissed] = useState(readString('alaric-onboarding-done') === 'true')
  const setInput = useChatStore((s) => s.setInput)
  const messages = useChatStore((s) => s.messages)
  const shortcuts = useShortcutConfig()

  if (dismissed || messages.length > 0) return null

  const finish = () => {
    writeString('alaric-onboarding-done', 'true')
    setDismissed(true)
  }

  const current = STEPS[step]
  const currentDesc = step === 2
    ? `在下方输入框中描述你的任务，${formatShortcut(shortcuts.sendMessage)} 发送`
    : current.desc

  return (
    <div className="fixed inset-0 z-[180] flex items-end justify-end p-4 pointer-events-none">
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
              {current.tasks.map((t) => (
                <button key={t.label}
                  onClick={() => { setInput(t.prompt); finish() }}
                  className="px-3 py-1.5 rounded-md text-xs font-medium transition-colors hover:opacity-80"
                  style={{ background: 'var(--bg3)', color: 'var(--text)', border: '1px solid var(--border)' }}>
                  {t.label}
                </button>
              ))}
            </div>
          )}

          {/* Navigation */}
          <div className="flex items-center justify-between">
            <button onClick={finish} className="text-xs" style={{ color: 'var(--text2)' }}>
              <X size={14} className="inline mr-1" />跳过
            </button>
            <div className="flex gap-1">
              {STEPS.map((_, i) => (
                <span key={i} className="w-2 h-2 rounded-full" style={{ background: i === step ? 'var(--accent)' : 'var(--border)' }} />
              ))}
            </div>
            {step < STEPS.length - 1 ? (
              <button onClick={() => setStep(step + 1)} className="flex items-center gap-1 text-xs font-medium"
                style={{ color: 'var(--accent)' }}>
                下一步 <ArrowRight size={12} />
              </button>
            ) : (
              <button onClick={finish} className="flex items-center gap-1 text-xs font-medium"
                style={{ color: 'var(--green)' }}>
                <Check size={14} /> 开始
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
