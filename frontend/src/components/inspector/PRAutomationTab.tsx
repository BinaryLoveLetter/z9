import { useState, useEffect, useCallback } from 'react'
import { Bot, CheckCircle, XCircle, Clock, RefreshCw, ExternalLink, Play, Pause } from 'lucide-react'
import { useTranslation } from '../../i18n'
import { useSettingsStore } from '../../store/settingsStore'
import Skeleton from '../common/Skeleton'

interface AutomationRun {
  id: string
  status: 'running' | 'success' | 'failed' | 'pending'
  message: string
  pr_url?: string
  started_at: string
  completed_at?: string
  steps: AutomationStep[]
}

interface AutomationStep {
  name: string
  status: 'pending' | 'running' | 'success' | 'failed'
  message?: string
  timestamp: string
}

export default function PRAutomationTab() {
  const { t } = useTranslation()
  const prAutomationEnabled = useSettingsStore((s) => s.prAutomationEnabled)
  const toggleSetting = useSettingsStore((s) => s.toggleSetting)
  const [runs, setRuns] = useState<AutomationRun[]>([])
  const [loading, setLoading] = useState(false)

  const loadRuns = useCallback(async () => {
    setLoading(true)
    try {
      // This would call a real API endpoint in production
      // For now, show sample data
      setRuns([
        {
          id: '1',
          status: 'success',
          message: 'PR #42 created and CI passed',
          pr_url: 'https://github.com/example/repo/pull/42',
          started_at: new Date(Date.now() - 3600000).toISOString(),
          completed_at: new Date(Date.now() - 3000000).toISOString(),
          steps: [
            { name: 'Commit changes', status: 'success', timestamp: new Date(Date.now() - 3600000).toISOString() },
            { name: 'Push to remote', status: 'success', timestamp: new Date(Date.now() - 3500000).toISOString() },
            { name: 'Create PR', status: 'success', message: 'PR #42 created', timestamp: new Date(Date.now() - 3400000).toISOString() },
            { name: 'Monitor CI', status: 'success', message: 'All checks passed', timestamp: new Date(Date.now() - 3000000).toISOString() },
          ],
        },
      ])
    } catch (err) {
      console.error('Failed to load automation runs:', err)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    const timer = setTimeout(() => loadRuns(), 0)
    return () => clearTimeout(timer)
  }, [loadRuns])

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
        <div className="flex items-center justify-between px-2 pt-2 pb-1">
          <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
            <Bot size={13} style={{ color: 'var(--accent)' }} />
            {t('prAutomation.title', 'PR Automation')}
          </div>
          <button
            type="button"
            aria-label={t('prAutomation.refresh', 'Refresh')}
            onClick={loadRuns}
            disabled={loading}
            className="p-0.5 rounded transition-colors"
            style={{ color: 'var(--text2)' }}
            title={t('prAutomation.refresh', 'Refresh')}
        >
          <RefreshCw size={12} className={loading ? 'animate-spin' : ''} />
        </button>
      </div>

      {/* Toggle */}
      <div className="px-2 pb-2">
        <div className="flex items-center justify-between rounded-lg p-2.5" style={{ background: 'var(--bg3)' }}>
          <div className="flex items-center gap-2">
            {prAutomationEnabled ? (
              <Play size={14} style={{ color: 'var(--green)' }} />
            ) : (
              <Pause size={14} style={{ color: 'var(--text2)' }} />
            )}
            <div>
              <div className="text-xs font-medium" style={{ color: 'var(--text)' }}>
                {t('prAutomation.autoPR', 'Auto Create PR')}
              </div>
              <div className="text-xs" style={{ color: 'var(--text2)', fontSize: '10px' }}>
                {t('prAutomation.autoPRHint', 'Automatically create PR after task completion')}
              </div>
            </div>
          </div>
          <button
            type="button"
            aria-pressed={prAutomationEnabled}
            aria-label={t('prAutomation.autoPR', 'Auto Create PR')}
            onClick={() => toggleSetting('prAutomationEnabled')}
            className="relative w-10 h-5 rounded-full transition-colors"
            style={{ background: prAutomationEnabled ? 'var(--accent)' : 'var(--bg)' }}
          >
            <div
              className="absolute top-0.5 left-0.5 w-4 h-4 rounded-full transition-transform"
              style={{
                background: '#fff',
                transform: prAutomationEnabled ? 'translateX(20px)' : 'translateX(0)',
              }}
            />
          </button>
        </div>
      </div>

      {/* Runs list */}
      <div className="flex-1 overflow-y-auto px-2 pb-2">
        {loading && <Skeleton lines={2} />}
        {!loading && runs.length === 0 && (
          <div className="text-xs text-center py-6" style={{ color: 'var(--text2)' }}>
            <Bot size={24} className="mx-auto mb-2 opacity-30" />
            <p>{t('prAutomation.noRuns', 'No automation runs yet')}</p>
            <p className="opacity-50 mt-1">{t('prAutomation.noRunsHint', 'Enable auto PR to get started')}</p>
          </div>
        )}
        {!loading && runs.map((run) => (
          <div
            key={run.id}
            className="rounded-lg mb-2 overflow-hidden"
            style={{ background: 'var(--bg3)' }}
          >
            {/* Run header */}
            <div className="flex items-center gap-2 px-2.5 py-2">
              {run.status === 'success' ? (
                <CheckCircle size={12} style={{ color: 'var(--green)' }} />
              ) : run.status === 'failed' ? (
                <XCircle size={12} style={{ color: 'var(--red)' }} />
              ) : run.status === 'running' ? (
                <Clock size={12} style={{ color: 'var(--orange)' }} className="animate-spin" />
              ) : (
                <Clock size={12} style={{ color: 'var(--text2)' }} />
              )}
              <span className="flex-1 text-xs" style={{ color: 'var(--text)' }}>
                {run.message}
              </span>
              {run.pr_url && (
                <a
                  href={run.pr_url}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-xs hover:underline"
                  style={{ color: 'var(--accent)' }}
                >
                  <ExternalLink size={12} />
                </a>
              )}
            </div>

            {/* Steps */}
            <div className="px-2.5 pb-2">
              {run.steps.map((step, idx) => (
                <div
                  key={idx}
                  className="flex items-center gap-2 py-1"
                  style={{ color: 'var(--text2)', fontSize: '10px' }}
                >
                  {step.status === 'success' ? (
                    <CheckCircle size={10} style={{ color: 'var(--green)' }} />
                  ) : step.status === 'failed' ? (
                    <XCircle size={10} style={{ color: 'var(--red)' }} />
                  ) : step.status === 'running' ? (
                    <Clock size={10} style={{ color: 'var(--orange)' }} className="animate-spin" />
                  ) : (
                    <div className="w-2.5 h-2.5 rounded-full" style={{ background: 'var(--border)' }} />
                  )}
                  <span className="flex-1">{step.name}</span>
                  {step.message && <span style={{ color: 'var(--text2)' }}>{step.message}</span>}
                </div>
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
