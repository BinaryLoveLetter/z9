import { RefreshCw } from 'lucide-react'
import type { HealthCost, HealthData, HealthSummary, ReleaseSummary } from './healthTypes'
import { CompactMetric } from './healthCommon'
import { gitDirtyCount } from './healthUtils'
import { useTranslation } from '../../i18n'

export default function HealthOverview({
  summary,
  cost,
  lsp,
  git,
  stats,
  release,
}: {
  summary: HealthSummary
  cost: HealthCost
  lsp?: HealthData['lsp']
  git?: HealthData['git']
  stats?: HealthData['session_stats']
  release: ReleaseSummary
}) {
  const { t } = useTranslation()
  return (
    <div className="rounded-lg p-3 space-y-3" style={{ background: 'var(--bg3)' }}>
      <div className="flex items-center gap-3">
        <div className="text-2xl font-bold" style={{ color: summary.color, fontFamily: 'var(--font-mono)' }}>
          {summary.grade}
        </div>
        <div className="min-w-0 flex-1">
          <div className="font-medium" style={{ color: 'var(--text)' }}>{t('health.overviewTitle')}</div>
          <div className="mt-0.5" style={{ color: 'var(--text2)' }}>
            {summary.score}/100 · {summary.label}
          </div>
        </div>
        <button
          type="button"
          onClick={() => window.dispatchEvent(new CustomEvent('alaric-refresh-health'))}
          className="p-1 rounded transition-opacity hover:opacity-80"
          style={{ color: 'var(--text2)' }}
          title={t('health.refresh')}
        >
          <RefreshCw size={13} />
        </button>
      </div>

      <div className="grid grid-cols-4 gap-1.5">
        <CompactMetric label="LSP" value={lsp ? `${lsp.error_count} / ${lsp.warning_count}` : '—'} />
        <CompactMetric label="Git" value={git ? template(t('health.gitDirty'), { count: String(gitDirtyCount(git)) }) : '—'} />
        <CompactMetric label={t('health.metricSession')} value={stats ? template(t('health.turnsValue'), { count: String(stats.turn_count) }) : '—'} />
        <CompactMetric label={t('health.metricRelease')} value={release.overall} />
      </div>

      <div className="space-y-1 rounded p-2" style={{ background: 'var(--bg)' }}>
        {summary.signals.map((item) => (
          <div key={item.label} className="flex items-center justify-between gap-2">
            <span style={{ color: 'var(--text2)' }}>{item.label}</span>
            <span style={{ color: item.color }}>{item.value}</span>
          </div>
        ))}
      </div>

      <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg)' }}>
        <div style={{ color: 'var(--text)' }}>{summary.nextStep}</div>
        <div style={{ color: 'var(--text2)', fontSize: 11 }}>
          {template(t('health.costSession'), { cost: cost.session.toFixed(4) })} / {template(t('health.costToday'), { cost: cost.today.toFixed(4) })} / {template(t('health.costMonth'), { cost: cost.month.toFixed(4) })}
        </div>
      </div>
    </div>
  )
}

function template(value: string, replacements: Record<string, string>) {
  return Object.entries(replacements).reduce((text, [key, replacement]) => text.replace(`{${key}}`, replacement), value)
}
