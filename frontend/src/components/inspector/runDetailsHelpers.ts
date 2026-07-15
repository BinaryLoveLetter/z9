import type { TranslationKey } from '../../i18n'
import { asRecord, type SessionEvent } from './runDetailsData'
import type {
  BlockedReasonGroup,
  DeliverySummaryData,
  EditLoopSummaryData,
  EvidenceTabId,
  FinalReportData,
  RunDiffSummaryFile,
  RunRecoveryPlanData,
  RunTimelineItem,
  RunUnifiedDiffFile,
  Translate,
} from './runDetailsTypes'

export function validationCountsSummary(counts: Record<string, number> | undefined, t: Translate) {
  if (!counts) return ''
  const parts = [
    ['passed', t('status.passed')],
    ['failed', t('status.failed')],
    ['running', t('status.running')],
    ['pending', t('status.pending')],
    ['skipped', t('status.skipped')],
  ]
    .map(([key, label]) => {
      const value = counts[key]
      return typeof value === 'number' && value > 0 ? `${label} ${value}` : ''
    })
    .filter(Boolean)
  return parts.join(' / ')
}

export function retrySummaryText(retryCount: number, reportStatus: string | undefined, validationStatus: string | undefined, t: Translate) {
  const report = (reportStatus || '').trim().toLowerCase()
  const validation = (validationStatus || '').trim().toLowerCase()
  if (report === 'done' && (!validation || validation === 'passed')) {
    return t('events.retrySummaryResolved').replace('{count}', String(retryCount))
  }
  if (report === 'failed' || validation === 'failed') {
    return t('events.retrySummaryFailed').replace('{count}', String(retryCount))
  }
  return t('events.retrySummaryReview').replace('{count}', String(retryCount))
}

export function retryDecisionLabel(decision: string | undefined, t: Translate) {
  switch (decision) {
    case 'retry_validation':
      return t('events.retryDecisionValidation')
    case 'manual_review':
      return t('events.retryDecisionManualReview')
    case 'replan':
      return t('events.retryDecisionReplan')
    default:
      return decision || t('status.unknown')
  }
}

export function booleanText(value: boolean, t: Translate) {
  return value ? t('common.yes') : t('common.no')
}

export function evidenceTabOptions(timeline: RunTimelineItem[], files: RunDiffSummaryFile[], diff: RunUnifiedDiffFile[], t: Translate) {
  const options: Array<{ id: EvidenceTabId; label: string }> = []
  if (timeline.length > 0) options.push({ id: 'timeline', label: t('events.timeline') })
  if (timeline.length > 1) options.push({ id: 'duration', label: t('events.duration') })
  if (files.length > 0) options.push({ id: 'files', label: t('events.files') })
  if (diff.length > 0) options.push({ id: 'diff', label: t('events.unifiedDiff') })
  return options
}

export function fileKindLabel(kind: string | undefined, t: Translate) {
  switch (kind) {
    case 'create':
    case 'created':
    case 'added':
      return t('file.kind.create')
    case 'delete':
    case 'deleted':
    case 'removed':
      return t('file.kind.delete')
    case 'rename':
    case 'renamed':
      return t('file.kind.rename')
    case 'modify':
    case 'modified':
    case 'update':
    case 'updated':
      return t('file.kind.modify')
    default:
      return kind || t('file.kind.change')
  }
}

export function timelineKindLabel(kind: string | undefined, t: Translate) {
  switch (kind) {
    case 'tool': return t('events.timeline.tool')
    case 'tool_result': return t('events.timeline.result')
    case 'validation_start': return t('events.timeline.validationStart')
    case 'validation_summary': return t('events.timeline.validation')
    case 'execution_retry': return t('events.timeline.retry')
    case 'error': return t('events.timeline.error')
    case 'abort': return t('events.timeline.abort')
    default: return kind || t('events.timeline.event')
  }
}

export function timelineItemTitle(item: RunTimelineItem) {
  return item.name || item.summary || item.status || item.test_status || item.kind || ''
}

export function diffLineColor(type: string | undefined) {
  switch (type) {
    case 'add':
      return 'var(--green)'
    case 'remove':
      return 'var(--red)'
    case 'meta':
      return 'var(--accent)'
    default:
      return 'var(--text2)'
  }
}

export function diffLinePrefix(type: string | undefined) {
  switch (type) {
    case 'add':
      return '+ '
    case 'remove':
      return '- '
    default:
      return ''
  }
}

export function runContextGroups(report: FinalReportData | undefined, t: Translate) {
  if (!report) return []
  const groups: Array<{ label: string; items: string[] }> = []

  const capabilityItems = Object.entries(report.capability_status || {})
    .filter(([capability, status]) => capability && status)
    .slice(0, 4)
    .map(([capability, status]) => `${capability}: ${status}`)
  if (capabilityItems.length > 0) groups.push({ label: t('events.capability'), items: capabilityItems })

  const policy = report.policy_snapshot
  const policyItems = compactStrings([
    labelValue(t('events.permissionMode'), policy?.permission_mode),
    labelValue(t('events.sandbox'), policy?.sandbox?.level || policy?.sandbox?.driver),
    typeof policy?.sandbox?.network_allowed === 'boolean' ? labelValue(t('events.network'), booleanLabel(policy.sandbox.network_allowed, t)) : '',
    typeof policy?.sandbox?.protect_sensitive === 'boolean' ? labelValue(t('events.protected'), booleanLabel(policy.sandbox.protect_sensitive, t)) : '',
  ])
  if (policyItems.length > 0) groups.push({ label: t('events.policy'), items: policyItems })

  const environment = report.runner_environment
  const dirtyFiles = environment?.repository?.dirty_files
  const environmentItems = compactStrings([
    labelValue(t('events.branch'), environment?.repository?.branch),
    typeof dirtyFiles === 'number' ? labelValue(t('events.dirtyFiles'), String(dirtyFiles)) : '',
    labelValue(t('events.profile'), environment?.profile?.name || environment?.profile?.id),
    Array.isArray(environment?.validation) ? labelValue(t('events.validationCommands'), String(environment.validation.length)) : '',
  ])
  if (environmentItems.length > 0) groups.push({ label: t('events.environment'), items: environmentItems })

  const runnerPlan = report.runner_plan
  const runnerItems = compactStrings([
    labelValue(t('events.runnerMode'), runnerPlan?.execution_mode),
    labelValue(t('events.runnerKind'), runnerPlan?.target_kind),
    typeof runnerPlan?.environment_package_version === 'number' ? labelValue(t('events.environmentVersion'), String(runnerPlan.environment_package_version)) : '',
    labelValue(t('events.fallback'), runnerPlan?.fallback_to),
    labelValue(t('events.fallbackReason'), runnerPlan?.fallback_reason),
  ])
  if (runnerItems.length > 0) groups.push({ label: t('events.runner'), items: runnerItems })

  const review = report.plan_review
  const retryPolicy = review?.retry_policy
  const reviewItems = compactStrings([
    labelValue(t('events.planReview'), review?.status),
    typeof review?.planned_validation_count === 'number' ? labelValue(t('events.plannedValidation'), String(review.planned_validation_count)) : '',
    retryPolicy?.decision ? labelValue(t('events.retryPolicy'), retryDecisionLabel(retryPolicy.decision, t)) : '',
  ])
  if (reviewItems.length > 0) groups.push({ label: t('events.planReview'), items: reviewItems })

  return groups
}

export function buildDeliverySummary(report: FinalReportData | undefined, diffSummary: RunDiffSummaryFile[] | undefined, t: Translate): DeliverySummaryData | null {
  if (!report) return null
  const validationStatus = report.validation?.status
  const evidenceStatus = report.evidence_gate?.status
  const missingEvidence = evidenceGateMissing(report)
  const runnerMode = report.runner_plan?.execution_mode
  const cloudRunner = report.cloud_runner
  const summary: DeliverySummaryData = {
    overall_status: deliveryOverallStatus(report.status, validationStatus, missingEvidence),
    validation_status: validationStatus,
    evidence_status: evidenceStatus,
    diff_files: diffSummary?.length || report.changed_files?.length || 0,
    runner_mode: runnerMode,
    cloud_status: cloudRunner?.status,
    cloud_readiness_gate: cloudRunner?.readiness_gate,
    cloud_manifest_status: cloudRunner?.package_manifest_status || cloudRunner?.manifest?.summary?.status,
    cloud_review_status: cloudRunner?.review_decision?.status,
    cloud_adapter_readiness_status: cloudRunner?.adapter_readiness?.status,
    cloud_approval_preview_status: cloudRunner?.approval_preview?.status,
    cloud_request_envelope_status: cloudRunner?.provider_request_envelope?.status,
    handshake_status: cloudRunner?.handshake_status,
    handshake_reason: cloudRunner?.handshake_reason,
    missing_evidence: missingEvidence,
    blocked_reason_groups: buildBlockedReasonGroups(report, t),
    recommended_next_action: deliveryNextAction(report.status, validationStatus, missingEvidence, t),
  }
  return summary
}

export function buildEditLoopSummary(
  report: FinalReportData | undefined,
  diffSummary: RunDiffSummaryFile[] | undefined,
  validationEvidence: { status?: string; next_action?: string; recommended?: Array<{ command?: string; status?: string }>; executed?: Array<{ command?: string; status?: string }> } | undefined,
  t: Translate,
): EditLoopSummaryData | null {
  if (!report && (!diffSummary || diffSummary.length === 0) && !validationEvidence) return null

  const changedFiles = diffSummary && diffSummary.length > 0 ? diffSummary : (report?.changed_files || [])
  const validationStatus = report?.validation?.status || validationEvidence?.status || ''
  const nextAction = validationEvidence?.next_action || report?.next_steps?.[0] || editLoopFallbackNextAction(report?.status, validationStatus, changedFiles.length, t)
  const validationCommand = pickValidationCommand(report, validationEvidence)
  const rollbackCommand = changedFiles.length > 0 ? rollbackCommandForFiles(changedFiles) : ''
  const status = editLoopStatus(report?.status, validationStatus, changedFiles.length)
  const checkpointId = buildEditLoopCheckpointId(report, changedFiles, validationStatus, validationCommand)

  return {
    status,
    checkpoint_id: checkpointId,
    changed_file_count: changedFiles.length,
    changed_file_preview: changedFiles.map((file) => file.path || file.summary || '').filter(Boolean).slice(0, 3),
    validation_status: validationStatus,
    validation_label: validationStatus ? validationLabel(validationStatus, t) : '',
    validation_command: validationCommand,
    rerun_validation_command: validationCommand,
    next_action: nextAction,
    rollback_command: rollbackCommand,
    rollback_files: changedFiles.map((file) => file.path || '').filter(Boolean),
    rollback_note: rollbackCommand ? t('events.editLoopRollbackNote') : '',
  }
}

export function buildRunRecoveryPlan(
  report: FinalReportData | undefined,
  diffSummary: RunDiffSummaryFile[] | undefined,
  validationEvidence: { status?: string; next_action?: string; recommended?: Array<{ command?: string; status?: string }>; executed?: Array<{ command?: string; status?: string }> } | undefined,
  t: Translate,
): RunRecoveryPlanData | null {
  if (!report && !validationEvidence) return null
  const changedFiles = diffSummary && diffSummary.length > 0 ? diffSummary : (report?.changed_files || [])
  const validationStatus = (report?.validation?.status || validationEvidence?.status || '').trim().toLowerCase()
  const reportStatus = (report?.status || '').trim().toLowerCase()
  const failedCount = failedValidationCount(report, validationEvidence)
  const blocked = reportStatus === 'failed' || reportStatus === 'aborted' || validationStatus === 'failed' || failedCount > 0
  const needsValidation = validationStatus === 'not_run' || validationStatus === 'skipped'
  if (!blocked && !needsValidation) return null

  const rerunCommand = pickValidationCommand(report, validationEvidence)
  const rollbackCommand = changedFiles.length > 0 ? rollbackCommandForFiles(changedFiles) : ''
  return {
    status: blocked ? 'blocked' : 'review',
    source_label: recoverySourceLabel(reportStatus, validationStatus, failedCount, t),
    failed_count: failedCount,
    rerun_command: rerunCommand,
    next_action: validationEvidence?.next_action || report?.next_steps?.[0] || recoveryFallbackNextAction(blocked, needsValidation, t),
    rollback_command: rollbackCommand,
    rollback_files: changedFiles.map((file) => file.path || '').filter(Boolean),
  }
}

export function deliveryStatusLabel(status: string | undefined, t: Translate) {
  switch (status) {
    case 'ready': return t('events.deliveryReady')
    case 'blocked': return t('events.deliveryBlocked')
    case 'review': return t('events.deliveryReview')
    default: return status || t('status.unknown')
  }
}

export function deliveryStatusColor(status: string) {
  switch (status) {
    case 'ready': return 'var(--green)'
    case 'blocked': return 'var(--red)'
    default: return 'var(--orange)'
  }
}

export function validationLabel(status: string | undefined, t: Translate) {
  switch (status) {
    case 'passed':
      return t('status.passed')
    case 'failed':
      return t('status.failed')
    case 'running':
      return t('status.running')
    case 'pending':
      return t('status.pending')
    case 'skipped':
      return t('status.skipped')
    case 'not_run':
      return t('status.notRun')
    case 'review':
      return t('events.deliveryReview')
    case 'incomplete':
      return t('status.incomplete')
    case 'continuing':
      return t('status.continuing')
    case 'blocked':
      return t('status.blocked')
    default:
      return status || t('status.unknown')
  }
}

export function statusColor(status: string | undefined) {
  switch (status) {
    case 'passed':
    case 'done':
    case 'ready':
      return 'var(--green)'
    case 'failed':
    case 'error':
    case 'blocked':
      return 'var(--red)'
    case 'running':
    case 'continuing':
      return 'var(--accent)'
    case 'skipped':
    case 'pending':
    case 'review':
    case 'incomplete':
      return 'var(--orange)'
    default:
      return 'var(--text2)'
  }
}

export function remainingText(count: number, key: TranslationKey, t: Translate) {
  const template = t(key)
  return template.includes('{count}') ? template.replace('{count}', String(count)) : `${count} ${template}`
}

export function eventIconKind(type: string): 'tool' | 'message' | 'error' | 'report' | 'task' | 'transaction' | 'default' {
  if (type === 'transaction') return 'transaction'
  if (type.includes('tool')) return 'tool'
  if (type.includes('message')) return 'message'
  if (type.includes('error')) return 'error'
  if (type === 'run.report') return 'report'
  if (type === 'task.run') return 'task'
  return 'default'
}

export type EventIconKind = ReturnType<typeof eventIconKind>

export type EventRowModel = {
  id: string
  position: number
  summary: string
  iconKind: EventIconKind
}

export function buildEventRowModels(events: SessionEvent[], t: Translate, limit = 30): EventRowModel[] {
  const count = Math.max(0, Math.min(limit, events.length))
  const rows: EventRowModel[] = []
  for (let index = 0; index < count; index += 1) {
    const event = events[index]
    rows.push({
      id: event.id,
      position: event.position,
      summary: eventSummary(event, t),
      iconKind: eventIconKind(event.type),
    })
  }
  return rows
}

export function eventStatusLabel(status: string, t: Translate) {
  switch (status) {
    case 'planning': return t('status.planning')
    case 'executing': return t('status.executing')
    case 'validating': return t('status.validating')
    case 'retrying': return t('status.retrying')
    case 'done': return t('status.done')
    case 'failed': return t('status.failed')
    case 'aborted': return t('status.aborted')
    case 'passed': return t('status.passed')
    case 'skipped': return t('status.skipped')
    case 'not_run': return t('status.notRun')
    case 'pending': return t('status.pending')
    case 'incomplete': return t('status.incomplete')
    case 'continuing': return t('status.continuing')
    case 'blocked': return t('status.blocked')
    default: return status || t('status.unknown')
  }
}

export function eventSummary(evt: SessionEvent, t: Translate) {
  const data = asRecord(evt.data)
  if (evt.type === 'task.run') {
    return `${eventStatusLabel(stringValue(data.status), t)}${data.message ? `: ${stringValue(data.message)}` : ''}`
  }
  if (evt.type === 'run.report') return stringValue(data.summary) || t('events.finalReport')
  if (evt.type === 'run.artifact') return stringValue(data.summary) || t('events.timeline')
  if (evt.type === 'transaction') {
    const op = stringValue(data.operation)
    if (op === 'start') return t('events.transactionStart')
    if (op === 'commit') return t('events.transactionCommit')
    if (op === 'rollback') return t('events.transactionRollback')
    return t('events.transactionStart')
  }
  if (data.summary) return stringValue(data.summary)
  if (data.message) return stringValue(data.message)
  if (data.status) return `${evt.type}: ${stringValue(data.status)}`
  return evt.type
}

function buildBlockedReasonGroups(report: FinalReportData, t: Translate): BlockedReasonGroup[] {
  const groups: BlockedReasonGroup[] = []
  const validationItems = validationBlockedReasons(report)
  if (validationItems.length > 0) groups.push({ id: 'validation', label: t('events.validation'), items: validationItems })
  const evidenceItems = evidenceGateMissing(report)
  if (evidenceItems.length > 0) groups.push({ id: 'evidence', label: t('events.evidence'), items: evidenceItems })
  const runnerItems = compactStrings([report.runner_plan?.fallback_reason || ''])
  if (runnerItems.length > 0) groups.push({ id: 'runner', label: t('events.runner'), items: runnerItems })
  const cloud = report.cloud_runner
  const cloudItems = uniqueDisplayStrings([
    ...stringArray(cloud?.blocked_reasons),
    ...stringArray(cloud?.missing),
    ...stringArray(cloud?.review_decision?.reasons),
    ...stringArray(cloud?.adapter_readiness?.blocked_reasons),
    ...stringArray(cloud?.approval_preview?.blocked_reasons),
    ...stringArray(cloud?.provider_request_envelope?.blocked_reasons),
    cloud?.readiness_gate === 'blocked' ? cloud?.next_action || '' : '',
  ])
  if (cloudItems.length > 0) groups.push({ id: 'cloud', label: t('events.cloud'), items: cloudItems })
  const handshakeItems = compactStrings([cloud?.handshake_reason || '', cloud?.handshake_message || '', cloud?.handshake_next_action || ''])
  if (handshakeItems.length > 0) groups.push({ id: 'handshake', label: t('events.handshake'), items: uniqueDisplayStrings(handshakeItems) })
  return groups
}

function validationBlockedReasons(report: FinalReportData): string[] {
  const validation = report.validation
  if (!validation) return []
  const status = (validation.status || '').trim().toLowerCase()
  const items = compactStrings([status === 'failed' || status === 'not_run' || status === 'skipped' ? validation.message || '' : ''])
  for (const result of validation.results || []) {
    const resultStatus = (result.status || '').trim().toLowerCase()
    if (resultStatus !== 'failed' && resultStatus !== 'skipped') continue
    items.push(compactStrings([result.title || result.id || '', result.summary || '']).join(': '))
  }
  return uniqueDisplayStrings(items)
}

function evidenceGateMissing(report: FinalReportData): string[] {
  const missing = report.evidence_gate?.missing
  if (Array.isArray(missing)) {
    return missing.map((item) => stringValue(item)).filter(Boolean).slice(0, 20)
  }
  return []
}

function stringArray(raw: unknown): string[] {
  if (!Array.isArray(raw)) return []
  return raw.map((item) => stringValue(item)).filter(Boolean).slice(0, 20)
}

function uniqueDisplayStrings(values: string[]) {
  const seen = new Set<string>()
  const out: string[] = []
  for (const raw of values) {
    const value = raw.trim()
    if (!value || seen.has(value)) continue
    seen.add(value)
    out.push(value)
  }
  return out
}

function deliveryOverallStatus(reportStatus: string | undefined, validationStatus: string | undefined, missingEvidence: string[]) {
  const report = (reportStatus || '').trim().toLowerCase()
  const validation = (validationStatus || '').trim().toLowerCase()
  if (missingEvidence.length > 0 || validation === 'failed' || report === 'failed' || report === 'aborted' || report === 'error') return 'blocked'
  if (report === 'done' && (!validation || validation === 'passed')) return 'ready'
  return 'review'
}

function deliveryNextAction(reportStatus: string | undefined, validationStatus: string | undefined, missingEvidence: string[], t: Translate) {
  const report = (reportStatus || '').trim().toLowerCase()
  const validation = (validationStatus || '').trim().toLowerCase()
  if (missingEvidence.length > 0) return t('events.deliveryNextEvidence')
  if (validation === 'failed') return t('events.deliveryNextValidationFailed')
  if (validation === 'not_run' || validation === 'skipped') return t('events.deliveryNextValidationMissing')
  if (report && report !== 'done') return t('events.deliveryNextRerun')
  return t('events.deliveryNextReview')
}

function editLoopStatus(reportStatus: string | undefined, validationStatus: string | undefined, changedFileCount: number) {
  const report = (reportStatus || '').trim().toLowerCase()
  const validation = (validationStatus || '').trim().toLowerCase()
  if (report === 'failed' || report === 'aborted' || validation === 'failed') return 'blocked'
  if (changedFileCount > 0 && validation === 'passed') return 'ready'
  return 'review'
}

function editLoopFallbackNextAction(reportStatus: string | undefined, validationStatus: string | undefined, changedFileCount: number, t: Translate) {
  const report = (reportStatus || '').trim().toLowerCase()
  const validation = (validationStatus || '').trim().toLowerCase()
  if (validation === 'failed') return t('events.deliveryNextValidationFailed')
  if (validation === 'not_run' || validation === 'skipped') return t('events.deliveryNextValidationMissing')
  if (report && report !== 'done') return t('events.deliveryNextRerun')
  if (changedFileCount > 0) return t('events.editLoopNextReviewChanges')
  return t('events.deliveryNextReview')
}

function pickValidationCommand(
  report: FinalReportData | undefined,
  validationEvidence: { recommended?: Array<{ command?: string; status?: string }>; executed?: Array<{ command?: string; status?: string }> } | undefined,
) {
  const reportResults = report?.validation?.results || []
  const failedReportCommand = reportResults.find((item) => item.status === 'failed' && item.command)?.command
  if (failedReportCommand) return failedReportCommand
  const failedExecutedCommand = validationEvidence?.executed?.find((item) => item.status === 'failed' && item.command)?.command
  if (failedExecutedCommand) return failedExecutedCommand
  const executedCommand = validationEvidence?.executed?.find((item) => item.command)?.command
  if (executedCommand) return executedCommand
  const reportCommand = reportResults.find((item) => item.command)?.command
  if (reportCommand) return reportCommand
  return validationEvidence?.recommended?.find((item) => item.command)?.command || ''
}

function failedValidationCount(
  report: FinalReportData | undefined,
  validationEvidence: { recommended?: Array<{ status?: string }>; executed?: Array<{ status?: string }> } | undefined,
) {
  const reportFailed = (report?.validation?.results || []).filter((item) => item.status === 'failed').length
  const executedFailed = (validationEvidence?.executed || []).filter((item) => item.status === 'failed').length
  const recommendedFailed = (validationEvidence?.recommended || []).filter((item) => item.status === 'failed').length
  return Math.max(reportFailed, executedFailed, recommendedFailed)
}

function recoverySourceLabel(reportStatus: string, validationStatus: string, failedCount: number, t: Translate) {
  if (failedCount > 0 || validationStatus === 'failed') return t('events.recoverySourceValidation')
  if (reportStatus === 'aborted') return t('events.recoverySourceAborted')
  if (reportStatus === 'failed') return t('events.recoverySourceRun')
  return t('events.recoverySourceMissingValidation')
}

function recoveryFallbackNextAction(blocked: boolean, needsValidation: boolean, t: Translate) {
  if (blocked) return t('events.recoveryNextFixAndRerun')
  if (needsValidation) return t('events.recoveryNextRunValidation')
  return t('events.deliveryNextReview')
}

function rollbackCommandForFiles(files: RunDiffSummaryFile[]) {
  const paths = files.map((file) => file.path || '').filter(Boolean).slice(0, 4)
  if (paths.length === 0) return ''
  const suffix = files.length > paths.length ? ' ...' : ''
  return `git restore --worktree -- ${paths.map(quoteShellArg).join(' ')}${suffix}`
}

function buildEditLoopCheckpointId(
  report: FinalReportData | undefined,
  files: RunDiffSummaryFile[],
  validationStatus: string,
  validationCommand: string,
) {
  const runId = (report?.run_id || '').trim()
  if (runId) return `edit-${slugifyCheckpointPart(runId).slice(0, 32)}`

  const source = [
    report?.status || '',
    validationStatus || '',
    validationCommand || '',
    ...files.map((file) => file.path || file.summary || '').filter(Boolean).sort(),
  ].join('\n')
  return `edit-${hashCheckpointSource(source)}`
}

function hashCheckpointSource(source: string) {
  let hash = 2166136261
  for (let index = 0; index < source.length; index += 1) {
    hash ^= source.charCodeAt(index)
    hash = Math.imul(hash, 16777619) >>> 0
  }
  return hash.toString(36).padStart(7, '0')
}

function slugifyCheckpointPart(value: string) {
  return value.replace(/[^A-Za-z0-9._-]+/g, '-').replace(/^-+|-+$/g, '') || 'run'
}

function quoteShellArg(value: string) {
  if (/^[A-Za-z0-9._/\\:-]+$/.test(value)) return value
  return `'${value.replace(/'/g, "''")}'`
}

export interface DurationStep {
  label: string
  durationMs: number
  percent: number
  kind: string
  status: string
}

export function computeDurationSteps(timeline: RunTimelineItem[]): DurationStep[] {
  if (timeline.length < 2) return []
  const steps: DurationStep[] = []
  for (let i = 1; i < timeline.length; i++) {
    const prev = timeline[i - 1]
    const curr = timeline[i]
    const prevTs = prev.timestamp_ms || 0
    const currTs = curr.timestamp_ms || 0
    const durationMs = currTs > prevTs ? currTs - prevTs : 0
    steps.push({
      label: timelineItemTitle(prev) || prev.kind || `Step ${i}`,
      durationMs,
      percent: 0,
      kind: prev.kind || '',
      status: prev.status || prev.test_status || '',
    })
  }
  const totalMs = steps.reduce((sum, s) => sum + s.durationMs, 0)
  if (totalMs > 0) {
    for (const step of steps) {
      step.percent = Math.round((step.durationMs / totalMs) * 100)
    }
  }
  return steps
}

export function formatDuration(ms: number): string {
  if (ms < 1000) return `${ms}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`
  const min = Math.floor(ms / 60000)
  const sec = Math.round((ms % 60000) / 1000)
  return `${min}m ${sec}s`
}

function compactStrings(values: string[]) {
  return values.filter((value) => value.length > 0)
}

function labelValue(label: string, value: string | undefined) {
  return value ? `${label}: ${value}` : ''
}

function booleanLabel(value: boolean, t: Translate) {
  return value ? t('common.yes') : t('common.no')
}

function stringValue(value: unknown) {
  return typeof value === 'string' ? value : value == null ? '' : String(value)
}
