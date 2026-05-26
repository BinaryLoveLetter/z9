import { useState, useEffect } from 'react'
import { DollarSign, TrendingUp, BarChart3 } from 'lucide-react'
import { api } from '../../services/api'
import { useSessionStore } from '../../store/sessionStore'
import { useTranslation } from '../../i18n'
import Skeleton from '../common/Skeleton'

interface CostData {
  session_cost: number; today_cost: number; month_cost: number
  cache_hit_rate?: number
  cache_reusable_rate?: number
  cache_read_tokens?: number
  cache_creation_tokens?: number
  input_tokens?: number
  output_tokens?: number
  by_model?: Record<string, number>
  by_session?: Array<{ title: string; cost: number }>
}

export default function CostTab() {
  const { t } = useTranslation()
  const [data, setData] = useState<CostData | null>(null)
  const [loading, setLoading] = useState(false)
  const sid = useSessionStore((s) => s.currentSessionId) || ''

  useEffect(() => {
    const timer = setTimeout(() => {
      if (!sid) { setLoading(false); return }
      setLoading(true)
      api.get<CostData>(`/usage?session_id=${sid}`).then(setData).catch(() => {}).finally(() => setLoading(false))
    }, 0)
    return () => clearTimeout(timer)
  }, [sid])

  if (loading) return <div className="p-2"><Skeleton lines={4} /></div>
  if (!data) return <div className="p-4 text-xs text-center" style={{ color: 'var(--text2)' }}>{t('cost.empty')}</div>

  const total = (data.month_cost ?? data.today_cost ?? data.session_cost) || 0
  const budget = 10

  return (
    <div className="p-2 space-y-3 text-xs">
      {/* Header */}
      <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--text)' }}>
        <DollarSign size={13} style={{ color: 'var(--accent)' }} />
        {t('cost.title')}
      </div>

      {/* Big numbers */}
      <div className="grid grid-cols-3 gap-2">
        <CostCard label={t('cost.session')} value={data.session_cost} />
        <CostCard label={t('cost.today')} value={data.today_cost} />
        <CostCard label={t('cost.month')} value={data.month_cost} />
      </div>

      <div className="rounded-lg p-2.5 space-y-2" style={{ background: 'var(--bg3)' }}>
        <div className="flex items-center justify-between">
          <span style={{ color: 'var(--text)' }}>{t('cost.cacheHitRate')}</span>
          <span className="font-mono" style={{ color: 'var(--accent)' }}>
            {formatPercent(data.cache_hit_rate)}
          </span>
        </div>
        <div className="h-2 rounded-full overflow-hidden" style={{ background: 'var(--bg)' }}>
          <div className="h-full rounded-full transition-all" style={{
            width: `${Math.min((data.cache_hit_rate || 0) * 100, 100)}%`,
            background: 'var(--green)',
          }} />
        </div>
        <div className="grid grid-cols-3 gap-2" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          <span>{t('cost.input')} {formatTokens(data.input_tokens)}</span>
          <span>{t('cost.cacheRead')} {formatTokens(data.cache_read_tokens)}</span>
          <span>{t('cost.cacheWrite')} {formatTokens(data.cache_creation_tokens)}</span>
        </div>
        <div style={{ color: 'var(--text2)', fontSize: '10px' }}>
          {template(t('cost.reusableAndOutput'), { reusable: formatPercent(data.cache_reusable_rate), output: formatTokens(data.output_tokens) })}
        </div>
      </div>

      {/* Budget bar */}
      <div className="rounded-lg p-2.5" style={{ background: 'var(--bg3)' }}>
        <div className="flex items-center justify-between mb-1">
          <span style={{ color: 'var(--text)' }}>📊 {t('cost.monthTrend')}</span>
          <span style={{ color: 'var(--text2)' }}>{template(t('cost.budget'), { total: total.toFixed(2), budget: budget.toFixed(0) })}</span>
        </div>
        <div className="h-2 rounded-full overflow-hidden" style={{ background: 'var(--bg)' }}>
          <div className="h-full rounded-full transition-all" style={{
            width: `${Math.min((total / budget) * 100, 100)}%`,
            background: total > budget * 0.8 ? 'var(--red)' : total > budget * 0.5 ? 'var(--orange)' : 'var(--accent)',
          }} />
        </div>
      </div>

      {/* By model */}
      {data.by_model && Object.keys(data.by_model).length > 0 && (
        <div>
          <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
            <BarChart3 size={12} />
            {t('cost.byModel')}
          </div>
          {Object.entries(data.by_model).map(([model, cost]) => (
            <div key={model} className="flex items-center justify-between py-1">
              <span style={{ color: 'var(--text2)' }}>{model}</span>
              <span className="font-mono" style={{ color: 'var(--text)' }}>${(cost as number).toFixed(4)}</span>
            </div>
          ))}
        </div>
      )}

      {/* Saving tip */}
      <div className="rounded-lg p-2 text-xs" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
        <TrendingUp size={10} className="inline mr-1" style={{ color: 'var(--green)' }} />
        {formatSavingTip(t('cost.savingTip'))}
      </div>
    </div>
  )
}

function formatSavingTip(value: string) {
  const [before, after] = value.split('{command}')
  return (
    <>
      {before}
      <code style={{ color: 'var(--accent)' }}>/compact</code>
      {after}
    </>
  )
}

function template(value: string, replacements: Record<string, string>) {
  return Object.entries(replacements).reduce((text, [key, replacement]) => text.replace(`{${key}}`, replacement), value)
}

function formatPercent(value: number | undefined) {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  return `${(value * 100).toFixed(1)}%`
}

function formatTokens(value: number | undefined) {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`
  if (value >= 1_000) return `${(value / 1_000).toFixed(1)}K`
  return String(value)
}

function CostCard({ label, value }: { label: string; value: number | undefined }) {
  return (
    <div className="rounded p-2 text-center" style={{ background: 'var(--bg3)' }}>
      <div className="text-lg font-bold font-mono" style={{ color: 'var(--accent)' }}>
        ${typeof value === 'number' ? value.toFixed(4) : '—'}
      </div>
      <div style={{ color: 'var(--text2)', fontSize: '10px' }}>{label}</div>
    </div>
  )
}
