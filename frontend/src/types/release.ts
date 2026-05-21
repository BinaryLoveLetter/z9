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
}

export interface ReleaseChecklistResponse {
  checklist: { runs: ReleaseRun[] }
  counts?: Partial<Record<ReleaseStatus, number>>
}
