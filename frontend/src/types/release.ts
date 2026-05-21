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

export interface ReleaseChecklistResponse {
  checklist: { runs: ReleaseRun[] }
  counts?: Partial<Record<ReleaseStatus, number>>
  job_id?: string
  status?: ReleaseStatus
  error?: string
}
