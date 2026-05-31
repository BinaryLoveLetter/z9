import { AlertCircle, CheckSquare, FileText, ListChecks } from 'lucide-react'
import {
  fileKindLabel,
  remainingText,
  statusColor,
  validationLabel,
} from './runDetailsHelpers'
import type {
  RunDiffSummaryFile,
  RunValidationEvidenceData,
  RunValidationEvidenceItem,
  Translate,
} from './runDetailsTypes'

export function RunOutcomeOverview({
  changedFiles,
  risks,
  nextSteps,
  validationEvidence,
  validationStatus,
  t,
}: {
  changedFiles: RunDiffSummaryFile[]
  risks: string[]
  nextSteps: string[]
  validationEvidence?: RunValidationEvidenceData
  validationStatus?: string
  t: Translate
}) {
  const recommended = validationEvidence?.recommended || []
  const nextAction = validationEvidence?.next_action
  const hasOverview =
    changedFiles.length > 0 ||
    risks.length > 0 ||
    nextSteps.length > 0 ||
    recommended.length > 0 ||
    Boolean(nextAction) ||
    Boolean(validationStatus || validationEvidence?.status)
  if (!hasOverview) return null

  return (
    <div className="rounded p-2 space-y-2" style={{ background: 'var(--bg)' }}>
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
          <ListChecks size={12} />{t('events.outcomeOverview')}
        </span>
        {(validationStatus || validationEvidence?.status) && (
          <span
            className="shrink-0 rounded px-1.5 py-0.5"
            style={{ background: 'var(--bg2)', color: statusColor(validationStatus || validationEvidence?.status) }}
          >
            {t('events.validation')}: {validationLabel(validationStatus || validationEvidence?.status, t)}
          </span>
        )}
      </div>

      {(nextSteps.length > 0 || nextAction) && (
        <OverviewSection icon={<CheckSquare size={11} />} title={t('events.nextAction')}>
          {(nextAction ? [nextAction, ...nextSteps] : nextSteps).slice(0, 3).map((step, index) => (
            <div key={`${step}-${index}`} className="rounded px-1.5 py-1 leading-relaxed" style={{ background: 'var(--bg2)', color: 'var(--text)' }}>
              {step}
            </div>
          ))}
        </OverviewSection>
      )}

      {risks.length > 0 && (
        <OverviewSection icon={<AlertCircle size={11} />} title={t('events.riskFirst')}>
          {risks.slice(0, 3).map((risk, index) => (
            <div key={`${risk}-${index}`} className="flex items-start gap-1.5 leading-relaxed" style={{ color: 'var(--orange)' }}>
              <AlertCircle size={11} className="shrink-0 mt-0.5" />
              <span>{risk}</span>
            </div>
          ))}
        </OverviewSection>
      )}

      {changedFiles.length > 0 && (
        <OverviewSection icon={<FileText size={11} />} title={t('events.changedFiles')}>
          {changedFiles.slice(0, 4).map((file) => (
            <div key={file.path || file.summary} className="rounded px-1.5 py-1 space-y-0.5" style={{ background: 'var(--bg2)' }}>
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
          ))}
          {changedFiles.length > 4 && (
            <div style={{ color: 'var(--text2)' }}>{remainingText(changedFiles.length - 4, 'events.moreFiles', t)}</div>
          )}
        </OverviewSection>
      )}

      {recommended.length > 0 && (
        <OverviewSection icon={<ListChecks size={11} />} title={t('events.recommendedValidation')}>
          {recommended.slice(0, 3).map((item, index) => (
            <ValidationSuggestion key={`${item.id || item.title || 'recommended'}-${index}`} item={item} t={t} />
          ))}
          {recommended.length > 3 && (
            <div style={{ color: 'var(--text2)' }}>{remainingText(recommended.length - 3, 'events.moreValidation', t)}</div>
          )}
        </OverviewSection>
      )}
    </div>
  )
}

function OverviewSection({ icon, title, children }: { icon: React.ReactNode; title: string; children: React.ReactNode }) {
  return (
    <div className="space-y-1">
      <div className="flex items-center gap-1.5" style={{ color: 'var(--text)', fontSize: '10px' }}>
        {icon}
        <span>{title}</span>
      </div>
      <div className="space-y-1">{children}</div>
    </div>
  )
}

function ValidationSuggestion({ item, t }: { item: RunValidationEvidenceItem; t: Translate }) {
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
}
