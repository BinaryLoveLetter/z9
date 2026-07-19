import type { ReleasePreflightSummary, ReleaseRun } from '../../types/release'

export interface HealthData {
  lsp?: { error_count: number; warning_count: number; active_servers: number }
  git?: { branch: string; dirty?: number; staged?: number; untracked?: number; dirty_files?: number; staged_files?: number; untracked_files?: number }
  session_stats?: { message_count: number; turn_count: number; tokens_used: number }
  model_runtime?: ModelRuntimeStatus
  vision?: VisionStatus
  desktop?: DesktopStatus
  recovery_summary?: RecoverySummary
  local_environment?: LocalEnvironmentSummary
  deepseek_long_session?: DeepSeekLongSessionSummary
  process_health?: ProcessHealthSummary
  maintenance?: MaintenanceSummary
  diagnostics?: Array<{ file: string; line: number; column: number; severity: string; message: string }>
}

export interface RecoverySummary {
  status: string
  summary: string
  next_action: string
  started_at?: number
  last_seen_at?: number
  last_clean_shutdown_at?: number
  last_abnormal_exit_at?: number
  latest_session?: { id: string; title: string; message_count: number; updated_at: number }
  interrupted_runs: Array<{
    session_id: string
    run_id: string
    status: string
    summary?: string
    updated_at?: number
    can_resume?: boolean
    confirm_required?: boolean
    resume_endpoint?: string
    reason?: string
    workspace_state?: {
      status?: string
      confirm_reason?: string
      fingerprint_known?: boolean
      branch?: string
      current_branch?: string
      dirty_files?: number
      current_dirty_files?: number
    }
  }>
  resumable_goals: Array<{ id: string; session_id?: string; description: string; status: string }>
  automation: { enabled: number; last_run_at?: string; last_run_error?: string }
}

export interface LocalEnvironmentSummary {
  status: string
  summary: string
  next_action: string
  tools: Array<{ name: string; required: boolean; found: boolean; message: string }>
  provider_envs: Array<{ provider: string; env_var: string; loaded: boolean; current?: boolean }>
  missing?: string[]
}

export interface DeepSeekLongSessionSummary {
  active: boolean
  status: string
  summary: string
  next_action: string
  provider?: string
  model?: string
  context_window?: number
  session_tokens?: number
  context_used_ratio?: number
  calls?: number
  input_tokens?: number
  cache_read_tokens?: number
  cache_hit_rate?: number
  recommendations: string[]
}

export interface ProcessHealthSummary {
  status: string
  summary: string
  next_action: string
  started_at?: number
  uptime_seconds: number
  goroutines: number
  alloc_bytes: number
  sys_bytes: number
  heap_alloc_bytes: number
  recent_error_count: number
  history_count?: number
  goroutine_delta?: number
  heap_alloc_delta?: number
  trend_summary?: string
}

export interface MaintenanceSummary {
  retention_days: number
  cutoff_unix: number
  low_value_event_types: string[]
  old_low_value_events: number
  old_low_importance_memory: number
  old_usage_logs: number
  deleted_events: number
  deleted_memory: number
  deleted_usage_logs: number
  vacuum_requested: boolean
  vacuumed: boolean
  size_before_bytes?: number
  size_after_bytes?: number
}

export interface MaintenanceResponse {
  ok: boolean
  mode: string
  requires_confirm?: boolean
  summary: MaintenanceSummary
}

export interface ModelRuntimeStatus {
  model_id?: string
  provider?: string
  supports_attachments?: boolean
}

export interface VisionStatus {
  enabled: boolean
  mode: string
  provider?: string
  model?: string
  native_vision: boolean
  adapter_vision: boolean
  local_fallback: boolean
  supports_images: boolean
  status: string
}

export interface DesktopStatus {
  available: boolean
  platform: string
  read_only: boolean
  can_input_actions: boolean
  requires_approval: boolean
  can_list_windows: boolean
  can_active_window: boolean
  can_screenshot: boolean
  can_analyze: boolean
  actions?: string[]
  denied_processes?: string[]
  status: string
  error?: string
}

export interface VisionAnalyzeResponse {
  ok: boolean
  content?: string
  vision?: {
    mode: string
    summary: string
    confidence?: string
    text_seen?: string[]
    ui_elements?: string[]
    layout_issues?: string[]
    risk_flags?: string[]
    suggested_actions?: string[]
  }
}

export interface HealthCost {
  session: number
  today: number
  month: number
}

export interface HealthSummary {
  score: number
  grade: string
  color: string
  label: string
  signals: Array<{ label: string; value: string; color: string }>
  nextStep: string
}

export interface ReleaseSummary {
  total: number
  pending: number
  running: number
  passed: number
  failed: number
  skipped: number
  overall: string
}

export interface UseHealthStatusResult {
  data: HealthData | null
  loading: boolean
  cost: HealthCost
  releaseRuns: ReleaseRun[]
  releasePreflight: ReleasePreflightSummary | null
  releaseRunning: string
  runReleaseChecks: (ids?: string[]) => Promise<void>
  runMaintenance: (vacuum?: boolean) => Promise<void>
}
