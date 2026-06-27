export interface AgentThread {
  id: string
  session_id: string
  thread_id: string
  agent_name: string
  agent_role: string
  parent_thread_id?: string
  status: string
  summary?: string
  worktree?: string
}

export interface RunArtifact {
  thread_id: string
  agent_name: string
  agent_role: string
  status: string
  diff_stat?: string
  diff_files?: string[]
  diff_count: number
  test_output?: string
  error_message?: string
  summary?: string
  files_modified?: string[]
  files_created?: string[]
  files_deleted?: string[]
  duration_ms: number
  tool_calls: number
  worktree?: string
  worktree_retained?: boolean
  review_status?: string
  review_action?: string
  review_reason?: string
  review_resolved_at?: string
  review_removed_worktree?: string
  review_resolution?: ReviewResolution
}

export interface ReviewResolution {
  status?: string
  action?: string
  reason?: string
  resolved_at?: string
  removed_worktree?: string
  file_count?: number
}

export interface ReviewState {
  artifact: RunArtifact
  selectedFile: string
  original: string
  modified: string
  loading: boolean
  previewable?: boolean
  blockedReason?: string
}
