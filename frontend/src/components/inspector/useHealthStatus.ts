import { useCallback, useEffect, useRef, useState } from 'react'
import { api } from '../../services/api'
import { t } from '../../i18n'
import { useSessionStore } from '../../store/sessionStore'
import type { ReleaseChecklistResponse, ReleasePreflightSummary, ReleaseRun } from '../../types/release'
import type { HealthCost, HealthData, MaintenanceResponse, UseHealthStatusResult } from './healthTypes'

const RELEASE_POLL_MS = 1500

export function useHealthStatus(): UseHealthStatusResult {
  const [data, setData] = useState<HealthData | null>(null)
  const [loading, setLoading] = useState(false)
  const [cost, setCost] = useState<HealthCost>({ session: 0, today: 0, month: 0 })
  const [releaseRuns, setReleaseRuns] = useState<ReleaseRun[]>([])
  const [releasePreflight, setReleasePreflight] = useState<ReleasePreflightSummary | null>(null)
  const [releaseRunning, setReleaseRunning] = useState('')
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const pollingRef = useRef<boolean>(false)

  const loadHealth = useCallback(async () => {
    setLoading(true)
    try {
      const [status, maintenance, release, usage] = await Promise.all([
        api.get<HealthData>('/status').catch(() => null),
        api.get<MaintenanceResponse>('/maintenance').catch(() => null),
        api.get<ReleaseChecklistResponse>('/release/checklist').catch(() => null),
        sid
          ? api.get<{ session_cost: number; today_cost: number; month_cost: number }>(`/usage?session_id=${sid}`).catch(() => null)
          : Promise.resolve(null),
      ])
      if (status) {
        setData(maintenance?.summary ? { ...status, maintenance: maintenance.summary } : status)
      }
      if (release) {
        setReleaseRuns(release.checklist?.runs || [])
        setReleasePreflight(release.preflight || null)
      }
      if (usage) setCost({ session: usage.session_cost || 0, today: usage.today_cost || 0, month: usage.month_cost || 0 })
    } finally {
      setLoading(false)
    }
  }, [sid])

  useEffect(() => {
    const timer = setTimeout(() => { void loadHealth() }, 0)
    return () => clearTimeout(timer)
  }, [loadHealth])

  useEffect(() => {
    const refresh = () => { void loadHealth() }
    window.addEventListener('alaric-refresh-health', refresh)
    return () => window.removeEventListener('alaric-refresh-health', refresh)
  }, [loadHealth])

  const pollReleaseJob = async (jobId: string) => {
    pollingRef.current = true
    while (pollingRef.current) {
      await new Promise((resolve) => setTimeout(resolve, RELEASE_POLL_MS))
      const result = await api.get<ReleaseChecklistResponse>(`/release/checklist?job_id=${encodeURIComponent(jobId)}`)
      const nextRuns = result.checklist?.runs || []
      if (nextRuns.length > 0) setReleaseRuns(nextRuns)
      if (result.preflight) setReleasePreflight(result.preflight)
      if (result.status !== 'running') {
        pollingRef.current = false
      }
    }
  }

  // Cleanup polling on unmount
  useEffect(() => {
    return () => {
      pollingRef.current = false
    }
  }, [])

  const runReleaseChecks = async (ids?: string[]) => {
    const runningLabel = ids?.length === 1 ? ids[0] : 'all'
    setReleaseRunning(runningLabel)
    try {
      const payload = ids ? { ids } : { ids: releaseRuns.map((r) => r.definition.id), async: true }
      const result = await api.post<ReleaseChecklistResponse>('/release/checklist', payload)
      const nextRuns = result.checklist?.runs || []
      if (result.preflight) setReleasePreflight(result.preflight)
      if (ids?.length === 1) {
        const id = ids[0]
        const next = nextRuns.find((run) => run.definition.id === id)
        if (next) {
          setReleaseRuns((prev) => prev.map((run) => run.definition.id === id ? next : run))
        }
      } else {
        if (nextRuns.length > 0) setReleaseRuns(nextRuns)
        if (result.job_id) {
          await pollReleaseJob(result.job_id)
        }
      }
    } catch (err) {
      console.warn('[useHealthStatus] release checklist 执行失败', err)
    } finally {
      setReleaseRunning('')
    }
  }

  const runMaintenance = async (vacuum = false) => {
    const preview = await api.post<MaintenanceResponse>('/maintenance', { retention_days: 30, vacuum, confirm: false })
    const previewSummary = preview.summary
    if (previewSummary) {
      setData((prev) => prev ? { ...prev, maintenance: previewSummary } : prev)
      const hasCleanup = previewSummary.old_low_value_events > 0 || previewSummary.old_low_importance_memory > 0 || (previewSummary.old_usage_logs || 0) > 0
      if (!hasCleanup && !vacuum) {
        return
      }
      const confirmed = window.confirm(t('health.maintenanceConfirm', {
        events: previewSummary.old_low_value_events,
        memory: previewSummary.old_low_importance_memory,
        usage: previewSummary.old_usage_logs || 0,
        vacuum: vacuum ? t('health.enabled') : t('health.disabled'),
      }))
      if (!confirmed) {
        return
      }
    }
    const result = await api.post<MaintenanceResponse>('/maintenance', { retention_days: 30, vacuum, confirm: true })
    if (result.summary) {
      setData((prev) => prev ? { ...prev, maintenance: result.summary } : prev)
    }
    await loadHealth()
  }

  return {
    data,
    loading,
    cost,
    releaseRuns,
    releasePreflight,
    releaseRunning,
    runReleaseChecks,
    runMaintenance,
  }
}
