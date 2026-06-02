import { useState, useEffect } from 'react'
import { Activity, DollarSign, Zap } from 'lucide-react'
import { api } from '../../services/api'
import { useSessionStore } from '../../store/sessionStore'
import { useTranslation } from '../../i18n'
import { onPageVisible, shouldRunForegroundRefresh } from '../../utils/visibility'

export default function RuntimeTab() {
  const { t } = useTranslation()
  const [status, setStatus] = useState<Record<string, unknown>>({})
  const [cost, setCost] = useState({ session: 0, today: 0, month: 0 })
  const sid = useSessionStore((s) => s.currentSessionId) || ''

  useEffect(() => {
    const fetchData = () => {
      api.get<Record<string, unknown>>('/status').then(setStatus).catch(() => {})
      if (sid) {
        api.get<{ session_cost: number; today_cost: number; month_cost: number }>(`/usage?session_id=${sid}`)
          .then((d) => setCost({ session: d.session_cost || 0, today: d.today_cost || 0, month: d.month_cost || 0 }))
          .catch(() => {})
      }
    }
    fetchData()
    const timer = setInterval(() => {
      if (shouldRunForegroundRefresh()) fetchData()
    }, 15000)
    const cleanupVisible = onPageVisible(fetchData)
    return () => {
      clearInterval(timer)
      cleanupVisible()
    }
  }, [sid])

  return (
    <div className="p-3 text-xs space-y-3">
      <Section icon={Activity} label={t('runtime.title')}>
        <KV k={t('runtime.provider')} v={(status.provider as string) || '—'} />
        <KV k={t('runtime.tokenUsage')} v={String(status.tokens || 0)} />
        <KV k={t('runtime.permissionMode')} v={(status.mode as string) || '—'} />
      </Section>
      <Section icon={DollarSign} label={t('runtime.cost')}>
        <KV k={t('runtime.session')} v={'$' + cost.session.toFixed(4)} />
        <KV k={t('runtime.today')} v={'$' + cost.today.toFixed(4)} />
        <KV k={t('runtime.month')} v={'$' + cost.month.toFixed(4)} />
      </Section>
      <Section icon={Zap} label={t('runtime.tools')}>
        <div style={{ color: 'var(--text2)' }}>
          {Array.isArray(status.tools) ? (status.tools as string[]).slice(0, 6).join(', ') : '—'}
        </div>
      </Section>
    </div>
  )
}

function Section({ icon: Icon, label, children }: { icon: typeof Activity; label: string; children: React.ReactNode }) {
  return (
    <div>
      <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
        <Icon size={12} />{label}
      </div>
      {children}
    </div>
  )
}

function KV({ k, v }: { k: string; v: string }) {
  return (
    <div className="flex items-center justify-between py-0.5">
      <span style={{ color: 'var(--text2)' }}>{k}</span>
      <span style={{ color: 'var(--text)', fontFamily: 'var(--font-mono)', fontSize: '11px' }}>{v}</span>
    </div>
  )
}
