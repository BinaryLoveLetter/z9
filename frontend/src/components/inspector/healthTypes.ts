import type { ReleasePreflightSummary, ReleaseRun } from '../../types/release'

export interface HealthData {
  lsp?: { error_count: number; warning_count: number; active_servers: number }
  git?: { branch: string; dirty?: number; staged?: number; untracked?: number; dirty_files?: number; staged_files?: number; untracked_files?: number }
  session_stats?: { message_count: number; turn_count: number; tokens_used: number }
  model_runtime?: ModelRuntimeStatus
  vision?: VisionStatus
  desktop?: DesktopStatus
  diagnostics?: Array<{ file: string; line: number; column: number; severity: string; message: string }>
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
}
