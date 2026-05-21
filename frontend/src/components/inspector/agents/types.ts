export interface AgentThread {
  thread_id: string
  agent_name: string
  agent_role: string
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
}

export interface ReviewState {
  artifact: RunArtifact
  selectedFile: string
  original: string
  modified: string
  loading: boolean
}
