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

export interface ReleasePreflightRerunItem {
  id: string
  title?: string
  required: boolean
  status: string
  reason?: string
  action?: string
}

export interface ReleasePreflightRerunPlan {
  status: string
  priority_order?: string[]
  items?: ReleasePreflightRerunItem[]
  review_items?: ReleasePreflightRerunItem[]
  next_action: string
}

export interface ReleaseHealthMatrixItem {
  id: string
  label: string
  status: string
  source: string
  blocking: boolean
  required?: boolean
  reasons?: string[]
  evidence?: string[]
  next_action?: string
  execution_scope?: string
}

export interface ReleaseHealthMatrix {
  status: string
  items?: ReleaseHealthMatrixItem[]
  next_action: string
}

export interface ReleasePreflightSummary {
  overall_status: string
  checklist_status: string
  required_status: string
  counts?: Partial<Record<ReleaseStatus | string, number>>
  failed?: ReleasePreflightIssue[]
  local_runner: ReleasePreflightCheckStatus
  cloud_runner?: Record<string, unknown>
  secret_scan: ReleasePreflightCheckStatus
  rerun_plan?: ReleasePreflightRerunPlan
  release_health_matrix?: ReleaseHealthMatrix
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
