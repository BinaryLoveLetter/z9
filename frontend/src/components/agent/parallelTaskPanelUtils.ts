export type ParallelRunStatus = 'pending' | 'running' | 'completed' | 'failed'

export const MAX_PARALLEL_TASKS = 10

export const hasReachedParallelTaskLimit = (taskCount: number): boolean =>
  Number.isFinite(taskCount) && taskCount >= MAX_PARALLEL_TASKS

export type ParallelTaskSnapshot = {
  id: string
  prompt: string
  status: ParallelRunStatus
  progress?: number
  result?: string
  error?: string
  startedAt?: string
  completedAt?: string
}

export type ParallelConflictSeverity = 'low' | 'medium' | 'high'

export type ParallelFileConflictSnapshot = {
  file: string
  task_ids: string[]
  conflict_type: string
  severity: ParallelConflictSeverity
}

export type ParallelSessionSnapshot = {
  id: string
  title?: string
  created_at?: string | number
}

export type ParallelRunSnapshot = {
  id: string
  tasks: ParallelTaskSnapshot[]
  status: ParallelRunStatus
  startedAt: string
  completedAt?: string
}

export type ApiEnvelope<T> = {
  ok?: boolean
  data?: T
}

export const pickApiData = <T,>(response: unknown): T | undefined => {
  if (response === null || typeof response !== 'object') {
    return undefined
  }
  const envelope = response as Record<string, unknown>
  if ('data' in envelope) {
    return envelope.data as T
  }
  return response as T
}

const INTEGER_TIMESTAMP_PATTERN = /^-?\d+$/

const dateToISOString = (date: Date): string | undefined => {
  if (Number.isNaN(date.getTime())) {
    return undefined
  }
  try {
    return date.toISOString()
  } catch {
    return undefined
  }
}

const normalizeTimestampToISOString = (raw: string | number): string | undefined => {
  if (typeof raw === 'number' && Number.isFinite(raw)) {
    const millis = raw > 1e12 ? raw : raw * 1000
    return dateToISOString(new Date(millis))
  }
  if (typeof raw === 'string' && raw.trim()) {
    const trimmed = raw.trim()
    if (INTEGER_TIMESTAMP_PATTERN.test(trimmed)) {
      const parsed = Number.parseInt(trimmed, 10)
      const millis = parsed > 1e12 ? parsed : parsed * 1000
      return dateToISOString(new Date(millis))
    }
    return dateToISOString(new Date(trimmed))
  }
  return undefined
}

export const normalizeSessionCreatedAt = (raw?: string | number): string => {
  if (typeof raw === 'number' || typeof raw === 'string') {
    const normalized = normalizeTimestampToISOString(raw)
    if (normalized) {
      return normalized
    }
  }
  return new Date().toISOString()
}

export const formatParallelRunTime = (timestamp: string): string => {
  const date = new Date(timestamp)
  if (Number.isNaN(date.getTime())) {
    return '--'
  }
  return date.toLocaleTimeString()
}

export const normalizeRunStatus = (rawStatus: string | undefined): ParallelRunStatus | null => {
  if (!rawStatus) {
    return null
  }
  const normalized = rawStatus.trim().toLowerCase()
  if (['pending', 'unknown', 'not_found'].includes(normalized)) {
    return 'pending'
  }
  if (['running', 'queued', 'in_progress', 'processing', 'started', 'start', 'analyzing'].includes(normalized)) {
    return 'running'
  }
  if (['completed', 'done', 'success', 'succeeded', 'finished'].includes(normalized)) {
    return 'completed'
  }
  if (['failed', 'error', 'canceled', 'cancelled', 'aborted', 'stopped', 'timeout', 'timed_out'].includes(normalized)) {
    return 'failed'
  }
  return null
}

export const mapStreamStatus = (rawStatus: string | undefined): 'submitting' | 'analyzing' | 'completed' | 'error' | '' => {
  const raw = rawStatus?.trim().toLowerCase()
  if (raw === 'analyzing') {
    return 'analyzing'
  }
  const normalized = normalizeRunStatus(rawStatus)
  if (normalized === 'running') {
    return 'analyzing'
  }
  if (normalized === 'completed') {
    return 'completed'
  }
  if (normalized === 'failed') {
    return 'error'
  }
  return ''
}

export const normalizeProgress = (value: unknown) => {
  if (typeof value === 'number' && Number.isFinite(value)) {
    return Math.max(0, Math.min(100, value))
  }
  if (typeof value === 'string' && value.trim()) {
    const parsed = Number.parseFloat(value)
    if (Number.isFinite(parsed)) {
      return Math.max(0, Math.min(100, parsed))
    }
  }
  return 0
}

const optionalString = (value: unknown): string | undefined => {
  if (typeof value !== 'string') {
    return undefined
  }
  const trimmed = value.trim()
  return trimmed ? trimmed : undefined
}

export const normalizeParallelRunID = (value: unknown): string | undefined => optionalString(value)

const optionalTimestamp = (value: unknown): string | number | undefined => {
  if (typeof value === 'string' || typeof value === 'number') {
    return value
  }
  return undefined
}

const optionalTaskTimestamp = (value: unknown): string | undefined => {
  if (typeof value === 'number') {
    return normalizeTimestampToISOString(value)
  }
  const text = optionalString(value)
  if (!text) {
    return undefined
  }
  if (INTEGER_TIMESTAMP_PATTERN.test(text)) {
    return normalizeTimestampToISOString(text)
  }
  return text
}

export const normalizeParallelSessions = (payload: unknown): ParallelSessionSnapshot[] => {
  const sessions: unknown[] = Array.isArray(payload)
    ? payload
    : payload !== null && typeof payload === 'object' && Array.isArray((payload as Record<string, unknown>).sessions)
      ? (payload as Record<string, unknown>).sessions as unknown[]
      : []
  return sessions
    .map((session): ParallelSessionSnapshot | null => {
      if (session === null || typeof session !== 'object') {
        return null
      }
      const record = session as Record<string, unknown>
      const id = optionalString(record.id)
      if (!id) {
        return null
      }
      const createdAt = optionalTimestamp(record.created_at) ?? optionalTimestamp(record.createdAt)
      return {
        id,
        title: optionalString(record.title),
        created_at: createdAt,
      }
    })
    .filter((session): session is ParallelSessionSnapshot => session !== null)
}

const mergeParallelRunStatus = (
  currentStatus: ParallelRunStatus,
  refreshedStatus: ParallelRunStatus,
): ParallelRunStatus => {
  if (refreshedStatus === 'pending' && currentStatus !== 'pending') {
    return currentStatus
  }
  if ((currentStatus === 'completed' || currentStatus === 'failed') && refreshedStatus === 'running') {
    return currentStatus
  }
  return refreshedStatus
}

const sortParallelRunsByStartedAtDesc = (runs: ParallelRunSnapshot[]): ParallelRunSnapshot[] =>
  runs
    .map((run, index) => ({
      index,
      run,
      startedAtMillis: new Date(run.startedAt).getTime(),
    }))
    .sort((a, b) => {
      const aValid = Number.isFinite(a.startedAtMillis)
      const bValid = Number.isFinite(b.startedAtMillis)
      if (aValid && bValid && a.startedAtMillis !== b.startedAtMillis) {
        return b.startedAtMillis - a.startedAtMillis
      }
      if (aValid !== bValid) {
        return aValid ? -1 : 1
      }
      return a.index - b.index
    })
    .map((item) => item.run)

export const mergeParallelRunHistory = (
  currentRuns: ParallelRunSnapshot[],
  refreshedRuns: ParallelRunSnapshot[],
): ParallelRunSnapshot[] => {
  const refreshedIds = new Set(refreshedRuns.map((run) => run.id))
  const currentById = new Map(currentRuns.map((run) => [run.id, run]))
  const localOnlyRuns = currentRuns.filter((run) => !refreshedIds.has(run.id))
  const mergedRefreshedRuns = refreshedRuns.map((run) => {
    const current = currentById.get(run.id)
    if (!current) {
      return run
    }
    return {
      ...current,
      ...run,
      status: mergeParallelRunStatus(current.status, run.status),
      completedAt: run.completedAt ?? current.completedAt,
      tasks: run.tasks.length > 0 ? run.tasks : current.tasks,
    }
  })
  return sortParallelRunsByStartedAtDesc([...localOnlyRuns, ...mergedRefreshedRuns])
}

export const normalizeParallelTasks = (tasks: unknown): ParallelTaskSnapshot[] => {
  if (!Array.isArray(tasks)) {
    return []
  }
  return tasks
    .map((task, index): ParallelTaskSnapshot | null => {
      if (task === null || typeof task !== 'object') {
        return null
      }
      const record = task as Record<string, unknown>
      const id = optionalString(record.id) || optionalString(record.task_id) || optionalString(record.thread_id) || `task-${index + 1}`
      const agentLabel = [optionalString(record.agent_name), optionalString(record.agent_role)]
        .filter((value): value is string => Boolean(value))
        .join(' - ')
      const prompt = optionalString(record.prompt) || optionalString(record.title) || agentLabel || id
      const normalized: ParallelTaskSnapshot = {
        id,
        prompt,
        status: normalizeRunStatus(optionalString(record.status)) || 'pending',
      }
      if ('progress' in record) {
        normalized.progress = normalizeProgress(record.progress)
      }
      const result = optionalString(record.result)
      if (result) {
        normalized.result = result
      }
      const resultSummary = optionalString(record.result_summary)
      if (resultSummary && !normalized.result) {
        normalized.result = resultSummary
      }
      const error = optionalString(record.error) || optionalString(record.error_message)
      if (error) {
        normalized.error = error
      }
      const startedAt = optionalTaskTimestamp(record.startedAt) || optionalTaskTimestamp(record.started_at)
      if (startedAt) {
        normalized.startedAt = startedAt
      }
      const completedAt = optionalTaskTimestamp(record.completedAt) || optionalTaskTimestamp(record.completed_at)
      if (completedAt) {
        normalized.completedAt = completedAt
      }
      return normalized
    })
    .filter((task): task is ParallelTaskSnapshot => task !== null)
}

const normalizeConflictSeverity = (severity: unknown): ParallelConflictSeverity => {
  const normalized = optionalString(severity)?.toLowerCase()
  if (normalized === 'high' || normalized === 'critical' || normalized === 'error') {
    return 'high'
  }
  if (normalized === 'medium' || normalized === 'warning' || normalized === 'warn') {
    return 'medium'
  }
  return 'low'
}

const normalizeTaskIds = (taskIds: unknown): string[] => {
  if (!Array.isArray(taskIds)) {
    return []
  }
  return taskIds
    .map((taskId) => optionalString(taskId))
    .filter((taskId): taskId is string => Boolean(taskId))
}

export const normalizeParallelConflicts = (conflicts: unknown): ParallelFileConflictSnapshot[] => {
  if (!Array.isArray(conflicts)) {
    return []
  }
  return conflicts
    .map((conflict): ParallelFileConflictSnapshot | null => {
      if (conflict === null || typeof conflict !== 'object') {
        return null
      }
      const record = conflict as Record<string, unknown>
      const file = optionalString(record.file) || optionalString(record.path)
      if (!file) {
        return null
      }
      return {
        file,
        task_ids: normalizeTaskIds(Array.isArray(record.task_ids) ? record.task_ids : record.taskIds),
        conflict_type: optionalString(record.conflict_type) || optionalString(record.conflictType) || 'file_overlap',
        severity: normalizeConflictSeverity(record.severity),
      }
    })
    .filter((conflict): conflict is ParallelFileConflictSnapshot => conflict !== null)
}

export const parseParallelStreamPayload = (rawData: string) => {
  const trimmed = rawData.trim()
  if (!trimmed) {
    return null
  }
  try {
    return JSON.parse(trimmed)
  } catch {
    return null
  }
}
