import { useState, useEffect } from 'react'
import { Activity, BarChart3, Database, DollarSign, Layers, TrendingUp } from 'lucide-react'
import { api } from '../../services/api'
import { useSessionStore } from '../../store/sessionStore'
import { useTranslation, type TranslationKey } from '../../i18n'
import Skeleton from '../common/Skeleton'
import { template } from '../../utils/template'

interface UsageWindow {
  calls?: number
  input_tokens?: number
  output_tokens?: number
  cache_read_tokens?: number
  cache_creation_tokens?: number
  cost?: number
  cache_hit_rate?: number
  cache_reusable_rate?: number
  by_model?: Record<string, number>
}

interface CostData {
  session_cost: number; today_cost: number; month_cost: number
  cache_hit_rate?: number
  cache_reusable_rate?: number
  cache_read_tokens?: number
  cache_creation_tokens?: number
  input_tokens?: number
  output_tokens?: number
  session_usage?: UsageWindow
  today_usage?: UsageWindow
  month_usage?: UsageWindow
  by_model?: Record<string, number>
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
  const sessionUsage = data.session_usage || { cost: data.session_cost }
  const todayUsage = data.today_usage || { cost: data.today_cost }
  const monthUsage = data.month_usage || {
    cost: data.month_cost,
    input_tokens: data.input_tokens,
    output_tokens: data.output_tokens,
    cache_read_tokens: data.cache_read_tokens,
    cache_creation_tokens: data.cache_creation_tokens,
    cache_hit_rate: data.cache_hit_rate,
    cache_reusable_rate: data.cache_reusable_rate,
    by_model: data.by_model,
  }
  const cacheHealth = cacheHealthMeta(monthUsage.cache_hit_rate, monthUsage.calls || 0, t)
  const tokenMix = tokenMixPercentages(monthUsage)
  const cacheHitPercent = Math.min(Math.max((monthUsage.cache_hit_rate || 0) * 100, 0), 100)
  const budgetPercent = Math.min(Math.max((total / budget) * 100, 0), 100)

  return (
    <div className="p-2 space-y-3 text-xs">
      <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--text)' }}>
        <DollarSign size={13} style={{ color: 'var(--accent)' }} />
        {t('cost.title')}
      </div>

      <div className="grid grid-cols-3 gap-2">
        <CostCard label={t('cost.session')} value={data.session_cost} />
        <CostCard label={t('cost.today')} value={data.today_cost} />
        <CostCard label={t('cost.month')} value={data.month_cost} />
      </div>

      <div className="rounded-lg p-2.5 space-y-2" style={{ background: 'var(--bg3)' }}>
        <div className="flex items-center justify-between">
          <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
            <Database size={12} />{t('cost.cacheHealth')}
          </span>
          <span className="font-mono" style={{ color: cacheHealth.color }}>
            {cacheHealth.label}
          </span>
        </div>
        <div
          className="h-2 rounded-full overflow-hidden"
          role="progressbar"
          aria-label={t('cost.cacheHealth')}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={Math.round(cacheHitPercent)}
          style={{ background: 'var(--bg)' }}
        >
          <div className="h-full rounded-full transition-all" style={{
            width: `${cacheHitPercent}%`,
            background: cacheHealth.color,
          }} />
        </div>
        <div className="grid grid-cols-3 gap-1.5" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          <MetricPill label={t('cost.cacheHitRate')} value={formatPercent(monthUsage.cache_hit_rate)} />
          <MetricPill label={t('cost.cacheReusable')} value={formatPercent(monthUsage.cache_reusable_rate)} />
          <MetricPill label={t('cost.calls')} value={formatInteger(monthUsage.calls)} />
        </div>
        <div className="h-2 rounded-full overflow-hidden flex" style={{ background: 'var(--bg)' }}>
          <div style={{ width: `${tokenMix.fresh}%`, background: 'var(--accent)' }} />
          <div style={{ width: `${tokenMix.cacheRead}%`, background: 'var(--green)' }} />
          <div style={{ width: `${tokenMix.cacheWrite}%`, background: 'var(--orange)' }} />
        </div>
        <div className="grid grid-cols-2 gap-x-2 gap-y-1" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          <span>{t('cost.input')} {formatTokens(monthUsage.input_tokens)}</span>
          <span>{t('cost.output')} {formatTokens(monthUsage.output_tokens)}</span>
          <span>{t('cost.cacheRead')} {formatTokens(monthUsage.cache_read_tokens)}</span>
          <span>{t('cost.cacheWrite')} {formatTokens(monthUsage.cache_creation_tokens)}</span>
        </div>
        <div className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: '10px' }}>
          {cacheHealth.hint}
        </div>
      </div>

      <div className="rounded-lg p-2.5" style={{ background: 'var(--bg3)' }}>
        <div className="flex items-center justify-between mb-1">
          <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
            <Activity size={12} />{t('cost.monthTrend')}
          </span>
          <span style={{ color: 'var(--text2)' }}>{template(t('cost.budget'), { total: total.toFixed(2), budget: budget.toFixed(0) })}</span>
        </div>
        <div
          className="h-2 rounded-full overflow-hidden"
          role="progressbar"
          aria-label={t('cost.monthTrend')}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={Math.round(budgetPercent)}
          style={{ background: 'var(--bg)' }}
        >
          <div className="h-full rounded-full transition-all" style={{
            width: `${budgetPercent}%`,
            background: total > budget * 0.8 ? 'var(--red)' : total > budget * 0.5 ? 'var(--orange)' : 'var(--accent)',
          }} />
        </div>
      </div>

      <div className="rounded-lg p-2.5 space-y-1.5" style={{ background: 'var(--bg3)' }}>
        <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--text)' }}>
          <Layers size={12} />
          {t('cost.usageWindows')}
        </div>
        <UsageWindowRow label={t('cost.session')} usage={sessionUsage} />
        <UsageWindowRow label={t('cost.today')} usage={todayUsage} />
        <UsageWindowRow label={t('cost.month')} usage={monthUsage} />
      </div>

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

      <div className="rounded-lg p-2 text-xs" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
        <TrendingUp size={10} className="inline mr-1" style={{ color: 'var(--green)' }} />
        {formatSavingTip(t('cost.savingTip'))}
      </div>
    </div>
  )
}

export function cacheHealthMeta(hitRate: number | undefined, calls: number, t: (key: TranslationKey, fallback?: string) => string) {
  if (!calls) return { label: t('cost.cacheNoCalls'), color: 'var(--text2)', hint: t('cost.cacheNoCallsHint') }
  if (typeof hitRate !== 'number' || !Number.isFinite(hitRate) || hitRate <= 0) {
    return { label: t('cost.cacheCold'), color: 'var(--orange)', hint: t('cost.cacheColdHint') }
  }
  if (hitRate >= 0.35) return { label: t('cost.cacheGood'), color: 'var(--green)', hint: t('cost.cacheGoodHint') }
  if (hitRate >= 0.15) return { label: t('cost.cacheReview'), color: 'var(--orange)', hint: t('cost.cacheReviewHint') }
  return { label: t('cost.cacheCold'), color: 'var(--red)', hint: t('cost.cacheColdHint') }
}

export function tokenMixPercentages(usage: UsageWindow) {
  const input = positiveNumber(usage.input_tokens)
  const cacheRead = Math.min(positiveNumber(usage.cache_read_tokens), input)
  const cacheWrite = Math.min(positiveNumber(usage.cache_creation_tokens), input)
  const fresh = Math.max(input - cacheRead - cacheWrite, 0)
  const total = fresh + cacheRead + cacheWrite
  if (total <= 0) return { fresh: 0, cacheRead: 0, cacheWrite: 0 }
  return {
    fresh: Math.round((fresh / total) * 100),
    cacheRead: Math.round((cacheRead / total) * 100),
    cacheWrite: Math.max(0, 100 - Math.round((fresh / total) * 100) - Math.round((cacheRead / total) * 100)),
  }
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

export function formatPercent(value: number | undefined) {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  return `${(value * 100).toFixed(1)}%`
}

export function formatTokens(value: number | undefined) {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`
  if (value >= 1_000) return `${(value / 1_000).toFixed(1)}K`
  return String(value)
}

function formatInteger(value: number | undefined) {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '0'
  return String(value)
}

function positiveNumber(value: number | undefined) {
  return typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : 0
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

function MetricPill({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded px-1.5 py-1" style={{ background: 'var(--bg)' }}>
      <div className="font-mono" style={{ color: 'var(--text)' }}>{value}</div>
      <div>{label}</div>
    </div>
  )
}

function UsageWindowRow({ label, usage }: { label: string; usage: UsageWindow }) {
  return (
    <div className="grid grid-cols-[64px_1fr_auto] gap-2 items-center rounded px-1.5 py-1" style={{ background: 'var(--bg)', color: 'var(--text2)' }}>
      <span>{label}</span>
      <span className="truncate">
        {formatInteger(usage.calls)} calls / {formatTokens(usage.input_tokens)} in / {formatTokens(usage.output_tokens)} out
      </span>
      <span className="font-mono" style={{ color: 'var(--text)' }}>${typeof usage.cost === 'number' ? usage.cost.toFixed(4) : '—'}</span>
    </div>
  )
}
