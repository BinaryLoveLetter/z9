import { AlertCircle } from 'lucide-react'
import type { TranslationKey } from '../../i18n'

type Translate = (key: TranslationKey, fallback?: string) => string

export function RunFollowupLists({ risks, nextSteps, t }: { risks: string[]; nextSteps: string[]; t: Translate }) {
  if (risks.length === 0 && nextSteps.length === 0) return null

  return (
    <>
      {risks.length > 0 && (
        <div className="space-y-1">
          <div style={{ color: 'var(--text)' }}>{t('events.risks')}</div>
          {risks.slice(0, 3).map((risk) => (
            <div key={risk} className="flex items-start gap-1.5" style={{ color: 'var(--orange)' }}>
              <AlertCircle size={11} className="shrink-0 mt-0.5" />
              <span>{risk}</span>
            </div>
          ))}
        </div>
      )}

      {nextSteps.length > 0 && (
        <div className="space-y-1">
          <div style={{ color: 'var(--text)' }}>{t('events.nextSteps')}</div>
          {nextSteps.slice(0, 2).map((step) => (
            <div key={step} className="rounded px-1.5 py-1" style={{ background: 'var(--bg)' }}>{step}</div>
          ))}
        </div>
      )}
    </>
  )
}
