import { memo } from 'react'
import { AlertCircle, CheckCircle2, Search } from 'lucide-react'
import { statusColor, validationLabel } from './runDetailsHelpers'
import type { ResearchAssessmentData, Translate } from './runDetailsTypes'

const DIMENSIONS = [
  ['coverage', 'events.researchCoverage'],
  ['evidence', 'events.researchEvidence'],
  ['synthesis', 'events.researchSynthesis'],
  ['recommendations', 'events.researchRecommendations'],
] as const

const EMPTY_STRINGS: string[] = []

export const RunResearchAssessment = memo(function RunResearchAssessment({ assessment, t }: {
  assessment?: ResearchAssessmentData
  t: Translate
}) {
  if (!assessment) return null

  const status = assessment.status || (assessment.passed ? 'passed' : 'incomplete')
  const observedSamples = assessment.unique_sample_count ?? assessment.observed_sample_count ?? assessment.sample_count
  const targetSamples = assessment.target_sample_count
  const requiredDimensions = assessment.required_dimension_count ?? DIMENSIONS.length
  const completedDimensions = assessment.completed_dimension_count ?? DIMENSIONS.filter(([id]) => assessment.criteria?.[id]?.passed).length
  const requiredDeliverables = assessment.required_deliverables || EMPTY_STRINGS
  const completedDeliverables = assessment.completed_deliverables || EMPTY_STRINGS
  const gaps = [...(assessment.gaps || EMPTY_STRINGS), ...(assessment.blockers || EMPTY_STRINGS)]

  return (
    <section className="rounded p-2 space-y-2" style={{ background: 'var(--bg)' }} aria-label={t('events.researchAssessment')}>
      <div className="flex items-center justify-between gap-2">
        <span className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
          <Search size={12} />{t('events.researchAssessment')}
        </span>
        <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(status) }}>
          {validationLabel(status, t)}
        </span>
      </div>

      <div className="flex flex-wrap gap-1">
        {typeof observedSamples === 'number' && typeof targetSamples === 'number' && (
          <ResearchMetric label={t('events.researchSamples')} value={`${observedSamples} / ${targetSamples}`} />
        )}
        {typeof assessment.source_count === 'number' && (
          <ResearchMetric label={t('events.researchSources')} value={String(assessment.source_count)} />
        )}
        <ResearchMetric label={t('events.researchDimensions')} value={`${completedDimensions} / ${requiredDimensions}`} />
        {requiredDeliverables.length > 0 && (
          <ResearchMetric label={t('events.researchDeliverables')} value={`${completedDeliverables.length} / ${requiredDeliverables.length}`} />
        )}
      </div>

      <div className="grid grid-cols-2 gap-1">
        {DIMENSIONS.map(([id, labelKey]) => {
          const criterion = assessment.criteria?.[id]
          const passed = criterion?.passed === true
          return (
            <div key={id} className="rounded px-1.5 py-1 flex items-center gap-1" style={{ background: 'var(--bg2)', color: passed ? 'var(--green)' : 'var(--orange)' }}>
              {passed ? <CheckCircle2 size={10} /> : <AlertCircle size={10} />}
              <span className="truncate">{t(labelKey)}</span>
            </div>
          )
        })}
      </div>

      {gaps.length > 0 && (
        <div className="rounded px-1.5 py-1 space-y-0.5" style={{ background: 'var(--bg2)' }}>
          <div style={{ color: 'var(--text)' }}>{t('events.researchGaps')}</div>
          {gaps.slice(0, 4).map((gap) => <div key={gap} className="break-words" style={{ color: 'var(--orange)' }}>• {gap}</div>)}
        </div>
      )}

      {assessment.next_action && (
        <div className="rounded px-1.5 py-1 leading-relaxed break-words" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
          <span style={{ color: 'var(--text)' }}>{t('events.researchNextAction')}：</span>{assessment.next_action}
        </div>
      )}
    </section>
  )
})

const ResearchMetric = memo(function ResearchMetric({ label, value }: { label: string; value: string }) {
  return (
    <span className="rounded px-1.5 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)' }}>
      {label} {value}
    </span>
  )
})
