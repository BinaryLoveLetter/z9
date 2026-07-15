import type { TranslationKey } from '../../i18n'

export interface TaskRunData {
  run_id?: string
  status?: string
  message?: string
  timestamp_ms?: number
  retry_policy?: RetryPolicyData
}

export interface FinalReportData {
  run_id?: string
  status?: string
  summary?: string
  retry_count?: number
  capability_status?: Record<string, string>
  policy_snapshot?: PolicySnapshotData
  runner_environment?: RunnerEnvironmentData
  runner_plan?: RunnerPlanData
  cloud_runner?: CloudRunnerAuditData
  evidence_gate?: {
    status?: string
    missing?: string[]
  }
  plan_review?: PlanReviewData
  research_assessment?: ResearchAssessmentData
  validation?: {
    status?: string
    message?: string
    counts?: Record<string, number>
    results?: Array<{ id?: string; title?: string; status?: string; command?: string; summary?: string }>
  }
  changed_files?: RunDiffSummaryFile[]
  remaining_risks?: string[]
  next_steps?: string[]
}

export interface PlanReviewData {
  status?: string
  planned_validation_count?: number
  retry_policy?: RetryPolicyData
  items?: PlanReviewItemData[]
}

export interface PlanReviewItemData {
  id?: string
  status?: string
  summary?: string
  cause?: string
  next_action?: string
}

export interface RetryPolicyData {
  decision?: string
  cause?: string
  source_item?: string
  reason?: string
  next_action?: string
  auto_retry_allowed?: boolean
}

export interface DeliverySummaryData {
  overall_status?: string
  validation_status?: string
  evidence_status?: string
  diff_files?: number
  runner_mode?: string
  cloud_status?: string
  cloud_readiness_gate?: string
  cloud_manifest_status?: string
  cloud_review_status?: string
  cloud_adapter_readiness_status?: string
  cloud_approval_preview_status?: string
  cloud_request_envelope_status?: string
  handshake_status?: string
  handshake_reason?: string
  missing_evidence?: string[]
  blocked_reason_groups?: BlockedReasonGroup[]
  recommended_next_action?: string
}

export interface ResearchCriterionData {
  passed?: boolean
  summary?: string
  gaps?: string[]
}

export interface ResearchAssessmentData {
  status?: string
  profile?: string
  passed?: boolean
  submission_found?: boolean
  target_sample_count?: number
  observed_sample_count?: number
  unique_sample_count?: number
  sample_count?: number
  source_count?: number
  evidence_count?: number
  required_dimension_count?: number
  completed_dimension_count?: number
  criteria?: Partial<Record<'coverage' | 'evidence' | 'synthesis' | 'recommendations', ResearchCriterionData>>
  required_deliverables?: string[]
  completed_deliverables?: string[]
  missing_deliverables?: string[]
  missing_evidence?: string[]
  gaps?: string[]
  blockers?: string[]
  next_action?: string
}

export interface EditLoopSummaryData {
  status: string
  checkpoint_id: string
  changed_file_count: number
  changed_file_preview: string[]
  validation_status?: string
  validation_label?: string
  validation_command?: string
  rerun_validation_command?: string
  next_action?: string
  rollback_command?: string
  rollback_note?: string
  rollback_files?: string[]
}

export interface RunRecoveryPlanData {
  status: string
  source_label: string
  failed_count: number
  rerun_command?: string
  next_action?: string
  rollback_command?: string
  rollback_files?: string[]
}

export interface BlockedReasonGroup {
  id: string
  label: string
  items: string[]
}

export type EvidenceTabId = 'timeline' | 'files' | 'diff' | 'duration'

export interface CloudRunnerAuditData {
  status?: string
  readiness_gate?: string
  missing?: string[]
  blocked_reasons?: string[]
  next_action?: string
  required_env?: string[]
  required_env_present?: Record<string, boolean>
  package_manifest_status?: string
  package_manifest_no_upload?: boolean
  review_decision?: CloudRunnerReviewDecisionData
  adapter_readiness?: CloudRunnerAdapterReadinessData
  approval_preview?: CloudRunnerApprovalPreviewData
  provider_request_envelope?: CloudRunnerProviderRequestEnvelopeData
  manifest?: CloudRunnerManifestData
  handshake_status?: string
  handshake_reason?: string
  handshake_message?: string
  handshake_next_action?: string
  handshake_health?: CloudRunnerHandshakeHealthData
}

export interface CloudRunnerHandshakeHealthData {
  status?: string
  category?: string
  severity?: string
  reason?: string
  next_action?: string
}

export interface CloudRunnerReviewDecisionData {
  status?: string
  no_upload_confirmed?: boolean
  manifest_status?: string
  readiness_gate?: string
  reasons?: string[]
  required_actions?: string[]
  next_action?: string
}

export interface CloudRunnerAdapterReadinessData {
  status?: string
  contract_version?: number
  required_inputs?: string[]
  blocked_reasons?: string[]
  approval_required?: string[]
  next_action?: string
}

export interface CloudRunnerApprovalPreviewData {
  status?: string
  preview_only?: boolean
  items?: CloudRunnerApprovalPreviewItemData[]
  blocked_reasons?: string[]
  next_action?: string
}

export interface CloudRunnerApprovalPreviewItemData {
  id?: string
  required?: boolean
  status?: string
  reason?: string
  risk?: string
  next_action?: string
}

export interface CloudRunnerProviderRequestEnvelopeData {
  version?: number
  status?: string
  no_upload?: boolean
  remote_write?: boolean
  provider?: string
  endpoint_host?: string
  workspace_template?: string
  network_policy?: string
  required_env_present?: Record<string, boolean>
  manifest_status?: string
  handshake_health_status?: string
  approval_preview_status?: string
  blocked_reasons?: string[]
  next_action?: string
}

export interface CloudRunnerManifestData {
  summary?: CloudRunnerManifestSummaryData
  allowed_files?: CloudRunnerManifestFileData[]
  denied_files?: CloudRunnerManifestFileData[]
}

export interface CloudRunnerManifestSummaryData {
  status?: string
  allowed_files?: number
  denied_files?: number
  total_bytes?: number
  truncated?: boolean
  next_action?: string
}

export interface CloudRunnerManifestFileData {
  path?: string
  kind?: string
  size?: number
  reason?: string
}

export interface PolicySnapshotData {
  permission_mode?: string
  sandbox?: {
    enabled?: boolean
    level?: string
    driver?: string
    network_allowed?: boolean
    protect_sensitive?: boolean
  }
  execution_policy?: {
    allowed?: string[]
    ask?: string[]
    deny?: string[]
  }
  sensitive_rules?: {
    deny_paths?: string[]
    content_patterns?: string[]
    secret_scanning?: boolean
  }
}

export interface RunnerEnvironmentData {
  version?: number
  repository?: {
    working_dir?: string
    branch?: string
    dirty_files?: number
  }
  profile?: {
    id?: string
    name?: string
    sandbox_level?: string
    network_allowed?: boolean
    package_managers?: string[]
  }
  allowed_commands?: string[]
  denied_commands?: string[]
  validation?: Array<{ category?: string; label?: string; command?: string; working_dir?: string }>
}

export interface RunnerPlanData {
  target_kind?: string
  execution_mode?: string
  environment_package_version?: number
  fallback_to?: string
  fallback_reason?: string
}

export interface RunTimelineItem {
  kind?: string
  name?: string
  status?: string
  target?: string
  summary?: string
  call_id?: string
  test_status?: string
  test_command?: string
  timestamp_ms?: number
  is_error?: boolean
}

export interface RunArtifactData {
  run_id?: string
  artifact_type?: string
  summary?: string
  status?: string
  next_action?: string
  items?: RunTimelineItem[]
  recommended?: RunValidationEvidenceItem[]
  executed?: RunValidationEvidenceItem[]
  skipped?: RunValidationEvidenceItem[]
  files?: RunDiffSummaryFile[] | RunUnifiedDiffFile[]
}

export interface RunValidationEvidenceItem {
  id?: string
  title?: string
  status?: string
  command?: string
  summary?: string
  reason?: string
  source?: string
}

export interface RunValidationEvidenceData {
  status?: string
  summary?: string
  next_action?: string
  recommended?: RunValidationEvidenceItem[]
  executed?: RunValidationEvidenceItem[]
  skipped?: RunValidationEvidenceItem[]
}

export interface RunDiffSummaryFile {
  path?: string
  kind?: string
  summary?: string
  source?: string
  truncated?: boolean
  blocked_reason?: string
}

export interface RunUnifiedDiffLine {
  type?: 'context' | 'add' | 'remove' | 'meta' | string
  text?: string
}

export interface RunUnifiedDiffFile extends RunDiffSummaryFile {
  added?: number
  removed?: number
  lines?: RunUnifiedDiffLine[]
}

export interface RunDetails {
  runId: string
  latestStatus: string
  taskEvents: TaskRunData[]
  report?: FinalReportData
  timeline?: RunTimelineItem[]
  validationEvidence?: RunValidationEvidenceData
  diffSummary?: RunDiffSummaryFile[]
  unifiedDiff?: RunUnifiedDiffFile[]
}

export type Translate = (key: TranslationKey, fallback?: string) => string
