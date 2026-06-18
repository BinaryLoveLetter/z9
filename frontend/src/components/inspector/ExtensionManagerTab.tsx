import { useCallback, useEffect, useMemo, useState } from 'react'
import { AlertTriangle, CheckCircle2, Command, Plug, RefreshCw, ShieldAlert, Sparkles, Wrench } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation } from '../../i18n'
import Skeleton from '../common/Skeleton'

type ExtensionType = 'all' | 'mcp' | 'skill' | 'plugin' | 'command'

interface ExtensionSummary {
  total: number
  attention: number
  mcp: number
  skills: number
  plugins: number
  commands: number
}

interface ExtensionItem {
  id: string
  type: Exclude<ExtensionType, 'all'>
  name: string
  source?: string
  status: string
  enabled: boolean
  risk: string
  health: string
  details?: string
  env_vars?: string[]
  tool_count?: number
  resource_count?: number
  prompt_count?: number
  actions?: string[]
}

interface ExtensionResponse {
  summary: ExtensionSummary
  items: ExtensionItem[]
}

interface DryRunCheck {
  name: string
  status: string
  message?: string
}

interface DryRunResponse {
  ok: boolean
  id: string
  status: string
  checks: DryRunCheck[]
}

const typeIcons: Record<Exclude<ExtensionType, 'all'>, typeof Plug> = {
  mcp: Plug,
  skill: Sparkles,
  plugin: ShieldAlert,
  command: Command,
}

export default function ExtensionManagerTab() {
  const { t } = useTranslation()
  const [data, setData] = useState<ExtensionResponse | null>(null)
  const [loading, setLoading] = useState(false)
  const [filter, setFilter] = useState<ExtensionType>('all')
  const [dryRuns, setDryRuns] = useState<Record<string, DryRunResponse>>({})

  const load = useCallback(() => {
    setLoading(true)
    api.get<ExtensionResponse>('/extensions/summary')
      .then(setData)
      .catch((err) => { console.warn('[ExtensionManagerTab] 加载扩展清单失败', err) })
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    const timer = setTimeout(load, 0)
    return () => clearTimeout(timer)
  }, [load])

  const items = useMemo(() => {
    const list = data?.items || []
    return filter === 'all' ? list : list.filter((item) => item.type === filter)
  }, [data?.items, filter])

  return (
    <div className="flex h-full flex-col">
      <div className="flex items-center justify-between px-2 pb-1 pt-2">
        <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
          <Wrench size={13} style={{ color: 'var(--accent)' }} />
          {t('extensions.title')}
        </div>
        <button onClick={load} className="rounded p-0.5 transition-colors" style={{ color: 'var(--text2)' }} title={t('extensions.refresh')}>
          <RefreshCw size={12} />
        </button>
      </div>

      {data && <SummaryBar summary={data.summary} />}

      <div className="flex gap-1 px-2 pb-2">
        {(['all', 'mcp', 'skill', 'plugin', 'command'] as ExtensionType[]).map((type) => (
          <button
            key={type}
            onClick={() => setFilter(type)}
            className="rounded-full px-2 py-0.5 text-xs transition-colors"
            style={{
              background: filter === type ? 'var(--accent)' : 'var(--bg3)',
              color: filter === type ? '#fff' : 'var(--text2)',
            }}
          >
            {typeLabel(type, t)}
          </button>
        ))}
      </div>

      <div className="flex-1 space-y-1.5 overflow-y-auto px-2 pb-2">
        {loading && <Skeleton lines={4} />}
        {!loading && items.length === 0 && (
          <div className="py-8 text-center text-xs" style={{ color: 'var(--text2)' }}>
            <Wrench size={24} className="mx-auto mb-2 opacity-30" />
            <p>{t('extensions.empty')}</p>
          </div>
        )}
        {!loading && items.map((item) => (
          <ExtensionRow
            key={item.id}
            item={item}
            dryRun={dryRuns[item.id]}
            onDryRun={async () => {
              const result = await api.post<DryRunResponse>('/extensions/dry-run', { id: item.id })
              setDryRuns((prev) => ({ ...prev, [item.id]: result }))
            }}
          />
        ))}
      </div>
    </div>
  )
}

function SummaryBar({ summary }: { summary: ExtensionSummary }) {
  const { t } = useTranslation()
  return (
    <div className="grid grid-cols-4 gap-1.5 px-2 pb-2">
      <Metric label={t('extensions.total')} value={summary.total} color="var(--accent)" />
      <Metric label="MCP" value={summary.mcp} color="var(--green)" />
      <Metric label="Skills" value={summary.skills} color="var(--purple)" />
      <Metric label={t('extensions.attention')} value={summary.attention} color={summary.attention > 0 ? 'var(--orange)' : 'var(--text2)'} />
    </div>
  )
}

function Metric({ label, value, color }: { label: string; value: number; color: string }) {
  return (
    <div className="rounded p-1.5 text-center" style={{ background: 'var(--bg3)' }}>
      <div className="text-sm font-semibold" style={{ color }}>{value}</div>
      <div className="truncate text-xs" style={{ color: 'var(--text2)', fontSize: 10 }}>{label}</div>
    </div>
  )
}

function ExtensionRow({ item, dryRun, onDryRun }: { item: ExtensionItem; dryRun?: DryRunResponse; onDryRun: () => Promise<void> }) {
  const { t } = useTranslation()
  const [running, setRunning] = useState(false)
  const Icon = typeIcons[item.type] || Wrench
  const attention = item.status === 'attention' || item.risk === 'high'
  const runDryRun = async () => {
    setRunning(true)
    try {
      await onDryRun()
    } finally {
      setRunning(false)
    }
  }
  return (
    <div className="rounded p-2 text-xs" style={{ background: 'var(--bg3)' }}>
      <div className="flex items-start gap-2">
        <div className="mt-0.5 shrink-0" style={{ color: attention ? 'var(--orange)' : 'var(--accent)' }}>
          <Icon size={13} />
        </div>
        <div className="min-w-0 flex-1">
          <div className="flex min-w-0 items-center gap-1.5">
            <span className="truncate font-medium" style={{ color: 'var(--text)' }}>{item.name}</span>
            <span className="rounded px-1 py-0.5" style={{ background: 'var(--bg)', color: riskColor(item.risk), fontSize: 10 }}>
              {riskLabel(item.risk, t)}
            </span>
          </div>
          <div className="mt-0.5 line-clamp-2" style={{ color: 'var(--text2)', fontSize: 11 }}>
            {item.health || item.details || t('extensions.noDetails')}
          </div>
        </div>
        <div className="shrink-0" style={{ color: item.enabled && !attention ? 'var(--green)' : attention ? 'var(--orange)' : 'var(--text2)' }}>
          {item.enabled && !attention ? <CheckCircle2 size={13} /> : <AlertTriangle size={13} />}
        </div>
      </div>

      <div className="mt-2 flex flex-wrap gap-1">
        <Tag text={typeLabel(item.type, t)} />
        {item.source && <Tag text={item.source} />}
        {item.tool_count ? <Tag text={`${item.tool_count} ${t('extensions.tools')}`} /> : null}
        {item.resource_count ? <Tag text={`${item.resource_count} ${t('extensions.resources')}`} /> : null}
        {item.prompt_count ? <Tag text={`${item.prompt_count} prompts`} /> : null}
        {item.env_vars?.map((name) => <Tag key={name} text={`env:${name}`} tone="warning" />)}
      </div>

      {item.actions && item.actions.length > 0 && (
        <div className="mt-2 flex flex-wrap gap-1">
          {item.actions.map((action) => action === 'dry-run' ? (
            <button
              key={action}
              onClick={() => { void runDryRun() }}
              className="rounded border px-1.5 py-0.5 transition-colors hover:bg-[var(--bg)]"
              style={{ borderColor: 'var(--border)', color: 'var(--text)', fontSize: 10 }}
            >
              {running ? t('extensions.running') : actionLabel(action, t)}
            </button>
          ) : (
            <span key={action} className="rounded border px-1.5 py-0.5" style={{ borderColor: 'var(--border)', color: 'var(--text2)', fontSize: 10 }}>
              {actionLabel(action, t)}
            </span>
          ))}
        </div>
      )}

      {dryRun && (
        <div className="mt-2 space-y-1 rounded p-1.5" style={{ background: 'var(--bg)' }}>
          <div style={{ color: dryRun.status === 'failed' ? 'var(--red)' : dryRun.status === 'warning' ? 'var(--orange)' : 'var(--green)', fontSize: 10 }}>
            {t('extensions.dryRunResult')}: {dryRun.status}
          </div>
          {dryRun.checks.map((check) => (
            <div key={`${check.name}:${check.status}`} className="flex gap-1.5" style={{ color: 'var(--text2)', fontSize: 10 }}>
              <span style={{ color: check.status === 'failed' ? 'var(--red)' : check.status === 'warning' ? 'var(--orange)' : 'var(--green)' }}>
                {check.status}
              </span>
              <span className="font-mono">{check.name}</span>
              {check.message && <span className="truncate">{check.message}</span>}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

function Tag({ text, tone }: { text: string; tone?: 'warning' }) {
  return (
    <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg)', color: tone === 'warning' ? 'var(--orange)' : 'var(--text2)', fontSize: 10 }}>
      {text}
    </span>
  )
}

function typeLabel(type: ExtensionType, translate: ReturnType<typeof useTranslation>['t']) {
  switch (type) {
    case 'all': return translate('extensions.filterAll')
    case 'mcp': return 'MCP'
    case 'skill': return 'Skills'
    case 'plugin': return 'Plugins'
    case 'command': return translate('extensions.commands')
  }
}

function riskLabel(risk: string, translate: ReturnType<typeof useTranslation>['t']) {
  switch (risk) {
    case 'high': return translate('extensions.riskHigh')
    case 'medium': return translate('extensions.riskMedium')
    default: return translate('extensions.riskLow')
  }
}

function riskColor(risk: string) {
  if (risk === 'high') return 'var(--red)'
  if (risk === 'medium') return 'var(--orange)'
  return 'var(--green)'
}

function actionLabel(action: string, translate: ReturnType<typeof useTranslation>['t']) {
  switch (action) {
    case 'dry-run': return translate('extensions.actionDryRun')
    case 'toggle': return translate('extensions.actionToggle')
    case 'remove': return translate('extensions.actionRemove')
    case 'inspect': return translate('extensions.actionInspect')
    default: return action
  }
}
