import { useEffect, useState } from 'react'
import { useAchievementStore, ACHIEVEMENTS } from '../../store/achievementStore'
import { useSettingsStore } from '../../store/settingsStore'
import { useTranslation } from '../../i18n'
import MascotAvatar from './MascotAvatar'

export default function AchievementNotification() {
  const { t } = useTranslation()
  const enabled = useSettingsStore((s) => s.achievementsEnabled)
  const newUnlock = useAchievementStore((s) => s.newUnlock)
  const dismiss = useAchievementStore((s) => s.dismissNewUnlock)
  const [visible, setVisible] = useState(false)
  const [phase, setPhase] = useState<'enter' | 'show' | 'exit'>('enter')

  // Always call hooks, render null early
  useEffect(() => {
    const timers: ReturnType<typeof setTimeout>[] = []
    const schedule = (fn: () => void, delay: number) => {
      const timer = setTimeout(fn, delay)
      timers.push(timer)
    }

    if (!enabled) {
      schedule(() => setVisible(false), 0)
      return () => timers.forEach(clearTimeout)
    }
    if (!newUnlock) {
      schedule(() => setVisible(false), 0)
      return () => timers.forEach(clearTimeout)
    }
    const ach = ACHIEVEMENTS.find((a) => a.id === newUnlock)
    if (!ach) {
      schedule(() => setVisible(false), 0)
      return () => timers.forEach(clearTimeout)
    }

    schedule(() => {
      setVisible(true)
      setPhase('enter')
    }, 0)

    // Enter → Show after 0.5s
    schedule(() => setPhase('show'), 500)
    // Show → Exit after 3.5s
    schedule(() => setPhase('exit'), 3500)
    // Dismiss after exit animation completes
    schedule(() => { dismiss(); setVisible(false) }, 4000)

    return () => timers.forEach(clearTimeout)
  }, [newUnlock, dismiss, enabled])

  if (!enabled || !visible || !newUnlock) return null
  const ach = ACHIEVEMENTS.find((a) => a.id === newUnlock)
  if (!ach) return null

  const trans = phase === 'enter'
    ? 'translateX(-50%) translateY(16px) scale(0.9)'
    : phase === 'show'
    ? 'translateX(-50%) translateY(0) scale(1)'
    : 'translateX(-50%) translateY(8px) scale(0.95)'

  return (
    <div
      className="fixed z-[200] transition-all duration-300"
      style={{
        top: 60,
        left: '50%',
        transform: trans,
        opacity: phase === 'show' ? 1 : 0,
        pointerEvents: phase === 'show' ? 'auto' : 'none',
      }}
    >
      <div className="flex items-center gap-3 px-4 py-3 rounded-xl shadow-2xl border"
        style={{ background: 'var(--bg2)', borderColor: 'var(--border)', minWidth: 300 }}>
        {/* Mascot bouncing */}
        <div className={phase === 'enter' ? 'animate-bounce' : ''} style={{ width: 36, height: 40 }}>
          <MascotAvatar active size={36} />
        </div>

        <div className="flex-1 min-w-0">
          <div className="text-xs font-bold" style={{ color: 'var(--accent)' }}>
            {t('achievement.unlocked')}
          </div>
          <div className="text-sm font-bold mt-0.5" style={{ color: 'var(--text)' }}>
            {ach.icon} {t(ach.titleKey)}
          </div>
          <div className="text-xs mt-0.5" style={{ color: 'var(--text2)' }}>
            {t(ach.descKey)}
          </div>
        </div>

        {/* Close button */}
        <button
          type="button"
          aria-label={t('dialog.cancel')}
          onClick={() => { setPhase('exit'); setTimeout(dismiss, 400) }}
          className="text-xs px-2 py-1 rounded transition-colors shrink-0"
          style={{ color: 'var(--text2)' }}
          title={t('dialog.cancel')}>
          ✕
        </button>
      </div>
    </div>
  )
}
