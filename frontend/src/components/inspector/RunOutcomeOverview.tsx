import { memo, useMemo } from 'react'
import type { ReactNode } from 'react'
import { AlertCircle, CheckSquare, FileText, ListChecks, ShieldAlert } from 'lucide-react'
import {
  fileKindLabel,
  remainingText,
  statusColor,
  validationLabel,
} from './runDetailsHelpers'
import type {
  RunDiffSummaryFile,
  CloudRunnerAuditData,
  FinalReportData,
  RunTimelineItem,
  RunValidationEvidenceData,
  RunValidationEvidenceItem,
  Translate,
} from './runDetailsTypes'

const EMPTY_STRINGS: string[] = []
const EMPTY_VALIDATION_ITEMS: RunValidationEvidenceItem[] = []

export const RunOutcomeOverview = memo(function RunOutcomeOverview({
  changedFiles,
  risks,
  nextSteps,
  validationEvidence,
  validationStatus,
  validationResults,
  timeline,
  cloudRunner,
  t,
}: {
  changedFiles: RunDiffSummaryFile[]
  risks: string[]
  nextSteps: string[]
  validationEvidence?: RunValidationEvidenceData
  validationStatus?: string
  validationResults?: NonNullable<FinalReportData['validation']>['results']
  timeline: RunTimelineItem[]
  cloudRunner?: CloudRunnerAuditData
  t: Translate
}) {
  const recommended = validationEvidence?.recommended || EMPTY_VALIDATION_ITEMS
  const executed = validationEvidence?.executed || EMPTY_VALIDATION_ITEMS
  const nextAction = validationEvidence?.next_action
  const evidenceStatus = validationEvidence?.status || ''
  const validationStatusValue = validationStatus || evidenceStatus
  const cloudMissing = cloudRunner?.missing || EMPTY_STRINGS
  const cloudBlockedReasons = cloudRunner?.blocked_reasons || EMPTY_STRINGS
  const cloudRequiredEnv = cloudRunner?.required_env || EMPTY_STRINGS
  const cloudRequiredEnvPresent = cloudRunner?.required_env_present
  const cloudStatus = cloudRunner?.status
  const cloudReadinessGate = cloudRunner?.readiness_gate
  const cloudNextAction = cloudRunner?.next_action
  const validationStatusMeta = useMemo(() => {
    if (!validationStatusValue) return null
    return {
      color: statusColor(validationStatusValue),
      label: validationLabel(validationStatusValue, t),
    }
  }, [validationStatusValue, t])
  const issueCards = useMemo(() => buildIssueCards({
    risks,
    nextSteps,
    validationStatus,
    validationResults,
    evidenceStatus,
    nextAction,
    recommended,
    executed,
    timeline,
    cloudMissing,
    cloudBlockedReasons,
    cloudRequiredEnv,
    cloudRequiredEnvPresent,
    cloudStatus,
    cloudReadinessGate,
    cloudNextAction,
    t,
  }), [
    risks,
    nextSteps,
    validationStatus,
    validationResults,
    evidenceStatus,
    nextAction,
    recommended,
    executed,
    timeline,
    cloudMissing,
    cloudBlockedReasons,
    cloudRequiredEnv,
    cloudRequiredEnvPresent,
    cloudStatus,
    cloudReadinessGate,
    cloudNextAction,
    t,
  ])
  const visibleNextActions = useMemo(() => (nextAction ? [nextAction, ...nextSteps] : nextSteps).slice(0, 3), [nextAction, nextSteps])
  const visibleRisks = useMemo(() => risks.slice(0, 3), [risks])
  const visibleChangedFiles = useMemo(() => changedFiles.slice(0, 4), [changedFiles])
  const visibleRecommended = useMemo(() => recommended.slice(0, 3), [recommended])
  const hasOverview =
    changedFiles.length > 0 ||
    risks.length > 0 ||
    nextSteps.length > 0 ||
    recommended.length > 0 ||
    issueCards.length > 0 ||
    Boolean(nextAction) ||
    Boolean(validationStatusValue)
  if (!hasOverview) return null

  return (
    <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
          <ListChecks size={12} />{t('events.outcomeOverview')}
        </span>
        {validationStatusMeta && (
          <span
            className="shrink-0 rounded px-1.5 py-0.5"
            style={{ background: 'var(--bg2)', color: validationStatusMeta.color }}
          >
            {t('events.validation')}: {validationStatusMeta.label}
          </span>
        )}
      </div>

      {issueCards.length > 0 && (
        <OverviewSection icon={<ShieldAlert size={11} />} title={t('events.issueTriage')}>
          {issueCards.map((issue) => (
            <IssueCardView key={issue.kind} issue={issue} />
          ))}
        </OverviewSection>
      )}

      {(nextSteps.length > 0 || nextAction) && (
        <OverviewSection icon={<CheckSquare size={11} />} title={t('events.nextAction')}>
          {visibleNextActions.map((step, index) => (
            <div key={`${step}-${index}`} className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text)' }}>
              {step}
            </div>
          ))}
        </OverviewSection>
      )}

      {risks.length > 0 && (
        <OverviewSection icon={<AlertCircle size={11} />} title={t('events.riskFirst')}>
          {visibleRisks.map((risk, index) => (
            <RiskRow key={`${risk}-${index}`} risk={risk} />
          ))}
        </OverviewSection>
      )}

      {changedFiles.length > 0 && (
        <OverviewSection icon={<FileText size={11} />} title={t('events.changedFiles')}>
          {visibleChangedFiles.map((file) => (
            <ChangedFileRow key={file.path || file.summary} file={file} t={t} />
          ))}
          {changedFiles.length > 4 && (
            <div style={{ color: 'var(--text2)' }}>{remainingText(changedFiles.length - 4, 'events.moreFiles', t)}</div>
          )}
        </OverviewSection>
      )}

      {recommended.length > 0 && (
        <OverviewSection icon={<ListChecks size={11} />} title={t('events.recommendedValidation')}>
          {visibleRecommended.map((item, index) => (
            <ValidationSuggestion key={`${item.id || item.title || 'recommended'}-${index}`} item={item} t={t} />
          ))}
          {recommended.length > 3 && (
            <div style={{ color: 'var(--text2)' }}>{remainingText(recommended.length - 3, 'events.moreValidation', t)}</div>
          )}
        </OverviewSection>
      )}
    </div>
  )
})

const OverviewSection = memo(function OverviewSection({ icon, title, children }: { icon: ReactNode; title: string; children: ReactNode }) {
  return (
    <div className="space-y-1">
      <div className="flex items-center gap-1.5" style={{ color: 'var(--text)', fontSize: '10px' }}>
        {icon}
        <span>{title}</span>
      </div>
      <div className="space-y-1">{children}</div>
    </div>
  )
})

const IssueCardView = memo(function IssueCardView({ issue }: { issue: IssueCard }) {
  return (
    <div className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg2)' }}>
      <div className="flex items-start gap-2">
        <span className="flex-1 min-w-0" style={{ color: issue.color }}>{issue.title}</span>
        <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg3)', color: issue.color, fontSize: '10px' }}>
          {issue.label}
        </span>
      </div>
      <div className="leading-relaxed break-words" style={{ color: 'var(--text2)' }}>{issue.detail}</div>
      <div className="rounded px-1.5 py-1 leading-relaxed break-words" style={{ background: 'var(--bg3)', color: 'var(--text)' }}>
        {issue.nextAction}
      </div>
    </div>
  )
})

const RiskRow = memo(function RiskRow({ risk }: { risk: string }) {
  return (
    <div className="flex items-start gap-1.5 leading-relaxed" style={{ color: 'var(--orange)' }}>
      <AlertCircle size={11} className="shrink-0 mt-0.5" />
      <span>{risk}</span>
    </div>
  )
})

const ChangedFileRow = memo(function ChangedFileRow({ file, t }: { file: RunDiffSummaryFile; t: Translate }) {
  return (
    <div className="rounded px-1.5 py-1 space-y-0.5" style={{ background: 'var(--bg2)' }}>
      <div className="flex items-start gap-2">
        <span className="flex-1 min-w-0 font-mono break-words" style={{ color: 'var(--text)', fontSize: '10px' }}>
          {file.path || file.summary}
        </span>
        {(file.kind || file.truncated) && (
          <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg3)', color: 'var(--text2)', fontSize: '10px' }}>
            {fileKindLabel(file.kind, t)}{file.truncated ? ` / ${t('events.truncated')}` : ''}
          </span>
        )}
      </div>
      {file.summary && (
        <div className="leading-relaxed break-words" style={{ color: 'var(--text2)' }}>
          {file.summary}
        </div>
      )}
    </div>
  )
})

const ValidationSuggestion = memo(function ValidationSuggestion({ item, t }: { item: RunValidationEvidenceItem; t: Translate }) {
  if (typeof item === 'string') {
    return (
      <div className="rounded px-1.5 py-1" style={{ background: 'var(--bg2)', color: 'var(--text)' }}>
        {item}
      </div>
    )
  }
  return (
    <div className="rounded px-1.5 py-1 space-y-0.5" style={{ background: 'var(--bg2)' }}>
      <div className="flex items-start gap-2">
        <span className="flex-1 min-w-0 break-words" style={{ color: 'var(--text)' }}>
          {item.title || item.id}
        </span>
        {item.status && (
          <span className="shrink-0" style={{ color: statusColor(item.status) }}>
            {validationLabel(item.status, t)}
          </span>
        )}
      </div>
      {item.command && (
        <div className="font-mono break-words" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          {item.command}
        </div>
      )}
    </div>
  )
})

interface IssueCard {
  kind: string
  label: string
  title: string
  detail: string
  nextAction: string
  color: string
}

function buildIssueCards({
  risks,
  nextSteps,
  validationStatus,
  validationResults,
  evidenceStatus,
  nextAction,
  recommended,
  executed,
  timeline,
  cloudMissing,
  cloudBlockedReasons,
  cloudRequiredEnv,
  cloudRequiredEnvPresent,
  cloudStatus,
  cloudReadinessGate,
  cloudNextAction,
  t,
}: {
  risks: string[]
  nextSteps: string[]
  validationStatus?: string
  validationResults?: NonNullable<FinalReportData['validation']>['results']
  evidenceStatus: string
  nextAction?: string
  recommended: RunValidationEvidenceItem[]
  executed: RunValidationEvidenceItem[]
  timeline: RunTimelineItem[]
  cloudMissing: string[]
  cloudBlockedReasons: string[]
  cloudRequiredEnv: string[]
  cloudRequiredEnvPresent?: Record<string, boolean>
  cloudStatus?: string
  cloudReadinessGate?: string
  cloudNextAction?: string
  t: Translate
}): IssueCard[] {
  const cards: IssueCard[] = []
  const textPool = [
    ...risks,
    ...nextSteps,
    ...cloudBlockedReasons,
    ...cloudMissing,
    cloudStatus,
    cloudReadinessGate,
  ].filter(Boolean).join(' ').toLowerCase()

  if (textPool.includes('missing_provider') || cloudMissing.includes('provider')) {
    const requiredEnv = Object.entries(cloudRequiredEnvPresent || {})
      .filter(([, present]) => !present)
      .map(([name]) => name)
    const envNames = requiredEnv.length > 0 ? requiredEnv : cloudRequiredEnv
    cards.push({
      kind: 'provider',
      label: t('events.issueProviderLabel'),
      title: t('events.issueProviderTitle'),
      detail: envNames.length > 0
        ? t('events.issueProviderEnv').replace('{env}', envNames.slice(0, 4).join(', '))
        : t('events.issueProviderDetail'),
      nextAction: cloudNextAction || t('events.issueProviderNext'),
      color: 'var(--orange)',
    })
  }

  const failedValidation = [
    ...(validationResults || []),
    ...recommended,
    ...executed,
  ].find((item) => typeof item !== 'string' && item.status === 'failed')
  if (validationStatus === 'failed' || evidenceStatus === 'failed' || failedValidation) {
    const command = typeof failedValidation !== 'string' ? failedValidation?.command : ''
    cards.push({
      kind: 'validation',
      label: t('events.issueValidationLabel'),
      title: t('events.issueValidationTitle'),
      detail: typeof failedValidation !== 'string'
        ? failedValidation?.summary || failedValidation?.title || failedValidation?.id || t('events.issueValidationDetail')
        : t('events.issueValidationDetail'),
      nextAction: command || nextAction || t('events.issueValidationNext'),
      color: 'var(--red)',
    })
  }

  const failedCommand = timeline.find((item) => {
    const status = String(item.status || item.test_status || '').toLowerCase()
    const kind = String(item.kind || '').toLowerCase()
    return item.is_error || status === 'failed' || status === 'error' || kind.includes('error')
  })
  if (failedCommand && !cards.some((card) => card.kind === 'validation')) {
    cards.push({
      kind: 'command',
      label: t('events.issueCommandLabel'),
      title: t('events.issueCommandTitle'),
      detail: failedCommand.summary || failedCommand.target || failedCommand.name || t('events.issueCommandDetail'),
      nextAction: failedCommand.test_command || t('events.issueCommandNext'),
      color: 'var(--red)',
    })
  }

  if (textPool.includes('permission') || textPool.includes('denied') || textPool.includes('权限')) {
    cards.push({
      kind: 'permission',
      label: t('events.issuePermissionLabel'),
      title: t('events.issuePermissionTitle'),
      detail: t('events.issuePermissionDetail'),
      nextAction: nextSteps.find((step) => /permission|denied|权限/i.test(step)) || t('events.issuePermissionNext'),
      color: 'var(--orange)',
    })
  }

  return cards.slice(0, 4)
}
