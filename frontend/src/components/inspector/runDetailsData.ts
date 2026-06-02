import type {
  FinalReportData,
  RunArtifactData,
  RunDetails,
  RunDiffSummaryFile,
  RunValidationEvidenceData,
  RunUnifiedDiffFile,
  TaskRunData,
} from './runDetailsTypes'

export interface SessionEvent {
  id: string
  type: string
  thread_id?: string
  position: number
  data?: unknown
  created_at?: string
}

export function buildRunDetails(events: SessionEvent[]): RunDetails[] {
  const runs = new Map<string, RunDetails>()
  for (const evt of events) {
    if (evt.type !== 'task.run' && evt.type !== 'run.report' && evt.type !== 'run.artifact') continue
    const data = asRecord(evt.data)
    const runId = stringValue(data.run_id || evt.thread_id)
    if (!runId) continue
    let run = runs.get(runId)
    if (!run) {
      run = { runId, latestStatus: '', taskEvents: [] }
      runs.set(runId, run)
    }
    if (evt.type === 'task.run') {
      const task = data as TaskRunData
      if (task.status) run.latestStatus = task.status
      run.taskEvents.push(task)
    } else {
      if (evt.type === 'run.report') {
        const report = data as FinalReportData
        run.report = report
        if (report.status) run.latestStatus = report.status
      } else {
        const artifact = data as RunArtifactData
        if (artifact.artifact_type === 'timeline' && Array.isArray(artifact.items)) {
          run.timeline = artifact.items
        } else if (artifact.artifact_type === 'diff_summary' && Array.isArray(artifact.files)) {
          run.diffSummary = artifact.files as RunDiffSummaryFile[]
        } else if (artifact.artifact_type === 'validation_evidence') {
          run.validationEvidence = artifact as RunValidationEvidenceData
        } else if (artifact.artifact_type === 'unified_diff' && Array.isArray(artifact.files)) {
          run.unifiedDiff = artifact.files as RunUnifiedDiffFile[]
        }
      }
    }
  }
  return Array.from(runs.values()).reverse()
}

export function asRecord(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value) ? value as Record<string, unknown> : {}
}

export function stringValue(value: unknown) {
  return typeof value === 'string' ? value : value == null ? '' : String(value)
}

export function sessionEventsSignature(sessionId: string, events: SessionEvent[], latestPosition?: number) {
  const latest = latestPosition ?? events[events.length - 1]?.position ?? 0
  return `${sessionId}:${latest}:${events.length}`
}
