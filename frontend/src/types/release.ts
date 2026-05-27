export type ReleaseStatus = 'pending' | 'running' | 'passed' | 'failed' | 'skipped'

export interface ReleaseRunDefinition {
  id: string
  title: string
  kind: string
  command?: string
  description: string
  required: boolean
}

export interface ReleaseRun {
  definition: ReleaseRunDefinition
  status: ReleaseStatus
  duration: number
  summary?: string
  started_at?: string
  finished_at?: string
}

export interface ReleasePreflightIssue {
  id: string
  title?: string
  required: boolean
  status: string
  summary?: string
}

export type ReleasePreflightCheckStatus = ReleasePreflightIssue

export interface ReleasePreflightSummary {
  overall_status: string
  checklist_status: string
  required_status: string
  counts?: Partial<Record<ReleaseStatus | string, number>>
  failed?: ReleasePreflightIssue[]
  local_runner: ReleasePreflightCheckStatus
  cloud_runner?: Record<string, unknown>
  secret_scan: ReleasePreflightCheckStatus
  recommended_next_action: string
}

export interface ReleaseChecklistResponse {
  checklist: { runs: ReleaseRun[] }
  counts?: Partial<Record<ReleaseStatus, number>>
  preflight?: ReleasePreflightSummary
  job_id?: string
  status?: ReleaseStatus
  error?: string
}
