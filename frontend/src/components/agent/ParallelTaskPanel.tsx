import { useState, useEffect, useCallback, useRef } from 'react'
import { Play, RefreshCw, Trash2, CheckCircle, XCircle, Clock } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation } from '../../i18n'
import ConflictList from './ConflictList'
import {
  MAX_PARALLEL_TASKS,
  formatParallelRunTime,
  hasReachedParallelTaskLimit,
  mapStreamStatus,
  mergeParallelRunHistory,
  normalizeParallelConflicts,
  normalizeParallelRunID,
  normalizeParallelSessions,
  normalizeParallelTasks,
  normalizeProgress,
  normalizeRunStatus,
  normalizeSessionCreatedAt,
  parseParallelStreamPayload,
  pickApiData,
  type ApiEnvelope,
  type ParallelFileConflictSnapshot,
  type ParallelRunSnapshot,
  type ParallelTaskSnapshot,
  type ParallelRunStatus,
} from './parallelTaskPanelUtils'

type ParallelTask = ParallelTaskSnapshot

type ParallelRun = ParallelRunSnapshot

type FileConflict = ParallelFileConflictSnapshot

export default function ParallelTaskPanel() {
  const { t } = useTranslation()
  const [runs, setRuns] = useState<ParallelRun[]>([])
  const [historyLoading, setHistoryLoading] = useState(false)
  const [analysisRunning, setAnalysisRunning] = useState(false)
  const [newTaskPrompt, setNewTaskPrompt] = useState('')
  const [taskPrompts, setTaskPrompts] = useState<string[]>([])
  const [conflicts, setConflicts] = useState<FileConflict[]>([])
  const [analysisProgress, setAnalysisProgress] = useState(0)
  const [analysisStatus, setAnalysisStatus] = useState('')
  const eventSourceRef = useRef<EventSource | null>(null)
  const isMountedRef = useRef(true)
  const loadRunsRequestId = useRef(0)
  const analysisRunningRef = useRef(false)

  // Cleanup EventSource on unmount
  useEffect(() => {
    isMountedRef.current = true
    return () => {
      isMountedRef.current = false
      analysisRunningRef.current = false
      eventSourceRef.current?.close()
      eventSourceRef.current = null
    }
  }, [])

  const loadRuns = useCallback(async () => {
    setHistoryLoading(true)
    const requestId = ++loadRunsRequestId.current
    try {
      const response = await api.get<unknown>('/sessions')
      const sessions = normalizeParallelSessions(pickApiData<unknown>(response))
      const parallelSessions = sessions.filter((s) =>
        s.title?.toLowerCase().includes('parallel') || s.title?.toLowerCase().includes('并行')
      )
      const mapped: ParallelRun[] = parallelSessions.map((s) => ({
        id: s.id,
        tasks: [],
        status: 'pending' as const,
        startedAt: normalizeSessionCreatedAt(s.created_at),
      }))
      const statusCheckedRuns = await Promise.allSettled(
        mapped.map(async (run) => {
          const statusResponse = await api.get<ApiEnvelope<{ status?: string; threads?: unknown }>>(`/agent/parallel/status?run_id=${encodeURIComponent(run.id)}`)
          const statusData = pickApiData<{ status?: string; threads?: unknown }>(statusResponse)
          const parsed = normalizeRunStatus(statusData?.status)
          const tasks = normalizeParallelTasks(statusData?.threads)
          if (!parsed) {
            return tasks.length > 0 ? { ...run, tasks } : run
          }
          return {
            ...run,
            status: parsed,
            tasks: tasks.length > 0 ? tasks : run.tasks,
          }
        }),
      )
      const hydratedRuns = mapped.map((run, index) => {
        const checked = statusCheckedRuns[index]
        return checked.status === 'fulfilled' ? checked.value : run
      })
      if (isMountedRef.current && requestId === loadRunsRequestId.current) {
        setRuns((prev) => mergeParallelRunHistory(prev, hydratedRuns))
      }
    } catch (err) {
      console.warn('[ParallelTaskPanel] 加载并行任务列表失败', err)
      // 失败时保留历史列表，避免因瞬时请求问题导致页面内容闪烁回退
    } finally {
      if (isMountedRef.current && requestId === loadRunsRequestId.current) {
        setHistoryLoading(false)
      }
    }
  }, [])

  useEffect(() => {
    const timer = setTimeout(() => loadRuns(), 0)
    return () => clearTimeout(timer)
  }, [loadRuns])

  const finishAnalysis = useCallback((nextStatus: string | '' = '') => {
    analysisRunningRef.current = false
    if (!isMountedRef.current) {
      return
    }
    setAnalysisStatus(nextStatus)
    setAnalysisRunning(false)
  }, [])

  const closeEventSource = useCallback((eventSource: EventSource) => {
    eventSource.close()
    if (eventSourceRef.current === eventSource) {
      eventSourceRef.current = null
    }
  }, [])

  const updateRunStatus = (runId: string, status: ParallelRunStatus, completedAt?: string, tasks?: ParallelTask[]) => {
    setRuns((prev) => prev.map((run) => {
      if (run.id !== runId) return run
      return {
        ...run,
        status,
        completedAt: completedAt ?? run.completedAt,
        tasks: tasks ?? run.tasks,
      }
    }))
  }

  const addTask = () => {
    if (analysisRunning) return
    if (analysisRunningRef.current || hasReachedParallelTaskLimit(taskPrompts.length)) return
    const prompt = newTaskPrompt.trim()
    if (!prompt) return
    setTaskPrompts((prev) => {
      if (hasReachedParallelTaskLimit(prev.length)) {
        return prev
      }
      return [...prev, prompt]
    })
    setNewTaskPrompt('')
  }

  const removeTask = (index: number) => {
    if (analysisRunning) return
    if (analysisRunningRef.current) return
    setTaskPrompts((prev) => prev.filter((_, i) => i !== index))
  }

  const submitParallelRun = async () => {
    if (analysisRunning || analysisRunningRef.current || taskPrompts.length === 0 || taskPrompts.length > MAX_PARALLEL_TASKS) return
    analysisRunningRef.current = true
    setAnalysisRunning(true)
    setAnalysisProgress(0)
    setAnalysisStatus('submitting')
    setConflicts([])
    try {
      const response = await api.post<ApiEnvelope<{ run_id?: unknown; tasks?: unknown; conflicts?: unknown }>>('/agent/run-parallel', {
        tasks: taskPrompts,
      })
      if (!isMountedRef.current) {
        analysisRunningRef.current = false
        return
      }
      const data = pickApiData<{ run_id?: unknown; tasks?: unknown; conflicts?: unknown }>(response)
      const runId = normalizeParallelRunID(data?.run_id)
      if (runId) {
        setTaskPrompts([])
        setConflicts(normalizeParallelConflicts(data?.conflicts))
        // 添加到运行历史
        const newRun: ParallelRun = {
          id: runId,
          tasks: normalizeParallelTasks(data?.tasks),
          status: 'running',
          startedAt: new Date().toISOString(),
        }
        setRuns((prev) => [newRun, ...prev])

        // 监听 SSE 进度
        if (eventSourceRef.current) {
          closeEventSource(eventSourceRef.current)
        }
        const eventSource = new EventSource(`/api/agent/parallel/stream?run_id=${encodeURIComponent(runId)}`)
        eventSourceRef.current = eventSource
        eventSource.onmessage = (event) => {
          if (!isMountedRef.current || eventSourceRef.current !== eventSource) {
            return
          }
          const status = parseParallelStreamPayload(event.data)
          if (!status) {
            return
          }
          if (typeof status !== 'object' || status === null) {
            return
          }
          const payload = status as { status?: string; progress?: unknown; tasks?: unknown }
          if (typeof payload.progress !== 'undefined') {
            setAnalysisProgress(normalizeProgress(payload.progress))
          }
          const streamStatus = mapStreamStatus(payload.status)
          if (streamStatus) {
            setAnalysisStatus(streamStatus)
          }
          const streamTasks = normalizeParallelTasks(payload.tasks)
          if (streamTasks.length > 0) {
            updateRunStatus(runId, 'running', undefined, streamTasks)
          }
          const streamRunStatus = normalizeRunStatus(payload.status)
          if (streamRunStatus === 'completed') {
            setAnalysisProgress(100)
            updateRunStatus(runId, 'completed', new Date().toISOString(), streamTasks.length > 0 ? streamTasks : undefined)
            closeEventSource(eventSource)
            finishAnalysis('completed')
          }
          if (streamRunStatus === 'failed') {
            updateRunStatus(runId, 'failed', new Date().toISOString(), streamTasks.length > 0 ? streamTasks : undefined)
            closeEventSource(eventSource)
            finishAnalysis('error')
          }
        }
        eventSource.onerror = () => {
          if (!isMountedRef.current || eventSourceRef.current !== eventSource) {
            return
          }
          closeEventSource(eventSource)
          updateRunStatus(runId, 'failed', new Date().toISOString())
          finishAnalysis('error')
        }
        return
      }
      setAnalysisStatus('error')
      setAnalysisProgress(0)
      finishAnalysis('error')
    } catch (err) {
      console.error('Failed to submit parallel run:', err)
      if (!isMountedRef.current) {
        return
      }
      setAnalysisProgress(0)
      finishAnalysis('error')
    }
  }

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'completed':
        return <CheckCircle size={14} style={{ color: 'var(--green)' }} />
      case 'failed':
        return <XCircle size={14} style={{ color: 'var(--red)' }} />
      case 'running':
        return <Clock size={14} style={{ color: 'var(--orange)' }} className="animate-spin" />
      default:
        return <Clock size={14} style={{ color: 'var(--text2)' }} />
    }
  }

  const analysisStatusText = analysisStatus === 'submitting'
    ? t('parallel.submitting', 'Submitting tasks...')
    : analysisStatus === 'analyzing'
      ? t('parallel.analyzingTasks', 'Analyzing tasks with LLM...')
      : analysisStatus === 'completed'
        ? t('parallel.analysisComplete', 'Analysis complete!')
        : analysisStatus === 'error'
          ? t('parallel.analysisError', 'Analysis failed, using fallback')
          : ''
  const hasReachedTaskLimit = hasReachedParallelTaskLimit(taskPrompts.length)
  const canRunParallel = taskPrompts.length > 0 && taskPrompts.length <= MAX_PARALLEL_TASKS
  const addTaskLimitTitle = hasReachedTaskLimit
    ? t('parallel.maxTasksReached', `Maximum ${MAX_PARALLEL_TASKS} tasks`)
    : undefined

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="flex items-center justify-between px-4 pt-4 pb-3">
        <div className="flex items-center gap-2">
          <div className="w-8 h-8 rounded-lg flex items-center justify-center" style={{ background: 'linear-gradient(135deg, var(--accent), var(--accent-dark))' }}>
            <Play size={16} className="text-white" />
          </div>
          <div>
            <h3 className="text-sm font-semibold" style={{ color: 'var(--text)' }}>
              {t('parallel.title', 'Parallel Tasks')}
            </h3>
            <p className="text-xs" style={{ color: 'var(--text2)' }}>
              {t('parallel.subtitle', 'Run multiple tasks in parallel')}
            </p>
          </div>
        </div>
        <button
          type="button"
          aria-label={t('parallel.refresh', 'Refresh')}
          onClick={loadRuns}
          disabled={historyLoading}
          aria-busy={historyLoading}
          className="btn btn-secondary p-2"
          title={t('parallel.refresh', 'Refresh')}
        >
          <RefreshCw size={14} className={historyLoading ? 'animate-spin' : ''} />
        </button>
      </div>

      {/* Task Input */}
      <div className="px-4 pb-4">
        <div className="flex gap-3">
          <input
            type="text"
            value={newTaskPrompt}
            onChange={(e) => setNewTaskPrompt(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && addTask()}
            placeholder={t('parallel.addTask', 'Add a task...')}
            aria-label={t('parallel.addTask', 'Add a task...')}
            disabled={analysisRunning || hasReachedTaskLimit}
            title={addTaskLimitTitle}
            className="input flex-1"
          />
          <button
            type="button"
            onClick={addTask}
            disabled={analysisRunning || hasReachedTaskLimit || !newTaskPrompt.trim()}
            title={addTaskLimitTitle}
            className="btn btn-primary"
          >
            {t('parallel.add', 'Add')}
          </button>
        </div>

        {/* Task List */}
        {taskPrompts.length > 0 && (
          <div className="mt-4 space-y-2">
            {taskPrompts.map((prompt, index) => (
              <div
                key={index}
                className="card flex items-center gap-3 group"
              >
                <div className="w-6 h-6 rounded-full flex items-center justify-center text-xs font-medium" style={{ background: 'var(--accent)', color: '#fff' }}>
                  {index + 1}
                </div>
                <span className="flex-1 text-sm truncate" style={{ color: 'var(--text)' }}>
                  {prompt}
                </span>
                <button
                  type="button"
                  aria-label={t('parallel.removeTask', 'Remove task')}
                  title={t('parallel.removeTask', 'Remove task')}
                  onClick={() => removeTask(index)}
                  disabled={analysisRunning}
                  className="opacity-0 group-hover:opacity-100 p-1.5 rounded-lg transition-all hover:bg-red-50 dark:hover:bg-red-900/20 disabled:opacity-50 disabled:cursor-not-allowed"
                  style={{ color: 'var(--red)' }}
                >
                  <Trash2 size={14} />
                </button>
              </div>
            ))}

            <button
              type="button"
              onClick={submitParallelRun}
              disabled={analysisRunning || !canRunParallel}
              aria-disabled={analysisRunning || !canRunParallel}
              aria-busy={analysisRunning}
              aria-label={analysisRunning ? t('parallel.analyzing', 'Analyzing...') : t('parallel.runAll', 'Run All Parallel')}
              className="btn btn-primary w-full disabled:opacity-50"
            >
              <Play size={16} />
              {analysisRunning ? t('parallel.analyzing', 'Analyzing...') : t('parallel.runAll', 'Run All Parallel')}
            </button>

            {/* Progress Bar */}
            {analysisRunning && (
              <div className="mt-4">
                <div className="flex items-center justify-between mb-2">
                  <span className="text-xs font-medium" style={{ color: 'var(--text2)' }}>
                    {t('parallel.analysisProgress', 'Analysis Progress')}
                  </span>
                  <span className="text-xs font-medium" style={{ color: 'var(--accent)' }}>
                    {analysisProgress}%
                  </span>
                </div>
                <div
                  className="progress-bar"
                  role="progressbar"
                  aria-label={t('parallel.analysisProgress', 'Analysis Progress')}
                  aria-valuemin={0}
                  aria-valuemax={100}
                  aria-valuenow={analysisProgress}
                  aria-valuetext={analysisStatusText || `${analysisProgress}%`}
                >
                  <div
                    className="progress-bar-fill"
                    style={{
                      width: `${analysisProgress}%`,
                      background: analysisStatus === 'completed'
                        ? 'linear-gradient(90deg, var(--green), #34d399)'
                        : 'linear-gradient(90deg, var(--accent), var(--accent-light))',
                    }}
                  />
                </div>
                <div
                  className="mt-2 flex items-center gap-2"
                  role="status"
                  aria-live="polite"
                  aria-atomic="true"
                  aria-label={analysisStatusText || t('parallel.analysisProgress', 'Analysis Progress')}
                >
                  {analysisStatus === 'submitting' && (
                    <>
                      <div className="animate-spin rounded-full h-3 w-3 border-2 border-t-transparent" style={{ borderColor: 'var(--accent)', borderTopColor: 'transparent' }} />
                      <span className="text-xs" style={{ color: 'var(--text2)' }}>{t('parallel.submitting', 'Submitting tasks...')}</span>
                    </>
                  )}
                  {analysisStatus === 'analyzing' && (
                    <>
                      <div className="animate-spin rounded-full h-3 w-3 border-2 border-t-transparent" style={{ borderColor: 'var(--accent)', borderTopColor: 'transparent' }} />
                      <span className="text-xs" style={{ color: 'var(--text2)' }}>{t('parallel.analyzingTasks', 'Analyzing tasks with LLM...')}</span>
                    </>
                  )}
                  {analysisStatus === 'completed' && (
                    <>
                      <CheckCircle size={14} style={{ color: 'var(--green)' }} />
                      <span className="text-xs" style={{ color: 'var(--green)' }}>{t('parallel.analysisComplete', 'Analysis complete!')}</span>
                    </>
                  )}
                  {analysisStatus === 'error' && (
                    <>
                      <XCircle size={14} style={{ color: 'var(--red)' }} />
                      <span className="text-xs" style={{ color: 'var(--red)' }}>{t('parallel.analysisError', 'Analysis failed, using fallback')}</span>
                    </>
                  )}
                </div>
              </div>
            )}
          </div>
        )}

        {/* Conflict List */}
        {conflicts.length > 0 && (
          <div className="mt-3">
            <ConflictList
              conflicts={conflicts}
              onResolve={(_strategy) => {
                setConflicts([])
              }}
            />
          </div>
        )}
      </div>

      {/* Runs History */}
      <div className="flex-1 overflow-y-auto px-3 pb-3">
        <h4 className="text-xs font-medium mb-2" style={{ color: 'var(--text2)' }}>
          {t('parallel.history', 'History')}
        </h4>

        {runs.length === 0 && (
          <div className="text-center py-8" style={{ color: 'var(--text2)' }}>
            <Play size={32} className="mx-auto mb-2 opacity-30" />
            <p className="text-sm">{t('parallel.noRuns', 'No parallel runs yet')}</p>
            <p className="text-xs mt-1 opacity-60">
              {t('parallel.noRunsHint', 'Add tasks above and run them in parallel')}
            </p>
          </div>
        )}

        {runs.map((run) => (
          <div
            key={run.id}
            className="mb-3 rounded-lg overflow-hidden"
            style={{ background: 'var(--bg3)' }}
          >
            {/* Run Header */}
            <div className="flex items-center gap-2 px-3 py-2" style={{ borderBottom: '1px solid var(--border)' }}>
              {getStatusIcon(run.status)}
              <span className="flex-1 text-xs font-medium" style={{ color: 'var(--text)' }}>
                {run.tasks.length} {t('parallel.tasks', 'tasks')}
              </span>
              <span className="text-xs" style={{ color: 'var(--text2)' }}>
                {formatParallelRunTime(run.startedAt)}
              </span>
            </div>

            {/* Tasks */}
            <div className="px-3 py-2 space-y-1.5">
              {run.tasks.map((task) => (
                <div key={task.id} className="flex items-center gap-2">
                  {getStatusIcon(task.status)}
                  <span className="flex-1 text-xs truncate" style={{ color: 'var(--text)' }}>
                    {task.prompt}
                  </span>
                  {task.progress !== undefined && (
                    <span className="text-xs" style={{ color: 'var(--text2)' }}>
                      {task.progress}%
                    </span>
                  )}
                </div>
              ))}
            </div>

            {/* Merge Result */}
            {run.status === 'completed' && (
              <div className="px-3 py-2" style={{ borderTop: '1px solid var(--border)' }}>
                <div className="flex items-center gap-2">
                  <CheckCircle size={12} style={{ color: 'var(--green)' }} />
                  <span className="text-xs" style={{ color: 'var(--text)' }}>
                    {t('parallel.mergeSuccess', 'Results merged successfully')}
                  </span>
                </div>
              </div>
            )}
            {run.status === 'failed' && (
              <div className="px-3 py-2" style={{ borderTop: '1px solid var(--border)' }}>
                <div className="flex items-center gap-2">
                  <XCircle size={12} style={{ color: 'var(--red)' }} />
                  <span className="text-xs" style={{ color: 'var(--text)' }}>
                    {t('parallel.mergeFailed', 'Merge failed - manual resolution required')}
                  </span>
                </div>
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  )
}
