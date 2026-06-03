import { memo, useMemo, useState } from 'react'
import {
  diffLineColor,
  diffLinePrefix,
  evidenceTabOptions,
  fileKindLabel,
  remainingText,
  timelineItemTitle,
  timelineKindLabel,
  computeDurationSteps,
  formatDuration,
} from './runDetailsHelpers'
import type {
  EvidenceTabId,
  RunDiffSummaryFile,
  RunTimelineItem,
  RunUnifiedDiffFile,
  Translate,
} from './runDetailsTypes'

export const RunEvidenceTabs = memo(function RunEvidenceTabs({ timeline, files, diff, t }: { timeline: RunTimelineItem[]; files: RunDiffSummaryFile[]; diff: RunUnifiedDiffFile[]; t: Translate }) {
  const [evidenceTab, setEvidenceTab] = useState<EvidenceTabId>('timeline')
  const evidenceTabs = useMemo(() => evidenceTabOptions(timeline, files, diff, t), [timeline, files, diff, t])
  const activeEvidenceTab = useMemo(() => (
    evidenceTabs.some((tab) => tab.id === evidenceTab) ? evidenceTab : evidenceTabs[0]?.id
  ), [evidenceTab, evidenceTabs])
  const visibleTimeline = useMemo(() => timeline.slice(0, 6), [timeline])
  const visibleFiles = useMemo(() => files.slice(0, 6), [files])
  const visibleDiff = useMemo(() => diff.slice(0, 3), [diff])
  if (evidenceTabs.length === 0) return null

  return (
    <div className="space-y-1.5">
      <div className="flex items-center justify-between gap-2">
        <span style={{ color: 'var(--text)' }}>{t('events.evidenceDetails')}</span>
        <div className="flex gap-1 rounded p-0.5" style={{ background: 'var(--bg)' }}>
          {evidenceTabs.map((tab) => (
            <EvidenceTabButton
              key={tab.id}
              id={tab.id}
              label={tab.label}
              active={activeEvidenceTab === tab.id}
              onSelect={setEvidenceTab}
            />
          ))}
        </div>
      </div>

      {activeEvidenceTab === 'timeline' && timeline.length > 0 && (
        <div className="space-y-1">
          {visibleTimeline.map((item, index) => (
            <TimelineRow key={`${item.kind || 'event'}-${item.call_id || index}`} item={item} t={t} />
          ))}
          {timeline.length > 6 && (
            <div style={{ color: 'var(--text2)' }}>{remainingText(timeline.length - 6, 'events.moreTimeline', t)}</div>
          )}
        </div>
      )}

      {activeEvidenceTab === 'duration' && timeline.length > 1 && (
        <DurationChart timeline={timeline} t={t} />
      )}

      {activeEvidenceTab === 'files' && files.length > 0 && (
        <div className="space-y-1">
          {visibleFiles.map((file) => (
            <FileEvidenceRow key={file.path} file={file} t={t} />
          ))}
          {files.length > 6 && (
            <div style={{ color: 'var(--text2)' }}>{remainingText(files.length - 6, 'events.moreFiles', t)}</div>
          )}
        </div>
      )}

      {activeEvidenceTab === 'diff' && diff.length > 0 && (
        <div className="space-y-1">
          {visibleDiff.map((file) => <DiffEvidenceFile key={file.path} file={file} t={t} />)}
          {diff.length > 3 && (
            <div style={{ color: 'var(--text2)' }}>{remainingText(diff.length - 3, 'events.moreDiffFiles', t)}</div>
          )}
        </div>
      )}
    </div>
  )
})

const EvidenceTabButton = memo(function EvidenceTabButton({ id, label, active, onSelect }: { id: EvidenceTabId; label: string; active: boolean; onSelect: (id: EvidenceTabId) => void }) {
  return (
    <button
      type="button"
      onClick={() => onSelect(id)}
      className="rounded px-1.5 py-0.5 transition-opacity hover:opacity-80"
      style={{
        background: active ? 'var(--bg2)' : 'transparent',
        color: active ? 'var(--text)' : 'var(--text2)',
        fontSize: '10px',
      }}
    >
      {label}
    </button>
  )
})

const TimelineRow = memo(function TimelineRow({ item, t }: { item: RunTimelineItem; t: Translate }) {
  const status = item.status || item.test_status || ''
  return (
    <div className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg)' }}>
      <div className="flex items-start gap-2">
        <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: statusColor(status), fontSize: '10px' }}>
          {timelineKindLabel(item.kind, t)}
        </span>
        <span className="flex-1 min-w-0 break-words" style={{ color: 'var(--text)' }}>
          {timelineItemTitle(item)}
        </span>
      </div>
      {(item.target || item.summary || item.test_command) && (
        <div className="font-mono break-words" style={{ color: 'var(--text2)', fontSize: '10px' }}>
          {item.target || item.summary || item.test_command}
        </div>
      )}
    </div>
  )
})

const FileEvidenceRow = memo(function FileEvidenceRow({ file, t }: { file: RunDiffSummaryFile; t: Translate }) {
  return (
    <div className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg)' }}>
      <div className="flex items-start gap-2">
        <span className="flex-1 min-w-0 font-mono break-words" style={{ color: 'var(--text)', fontSize: '10px' }}>
          {file.path}
        </span>
        {(file.kind || file.source || file.truncated) && (
          <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)', fontSize: '10px' }}>
            {fileKindLabel(file.kind, t)}{file.source ? ` / ${file.source}` : ''}{file.truncated ? ` / ${t('events.truncated')}` : ''}
          </span>
        )}
      </div>
      {file.summary && (
        <div className="leading-relaxed break-words" style={{ color: 'var(--text2)' }}>
          {file.summary}
        </div>
      )}
      {file.blocked_reason && (
        <div className="leading-relaxed break-words" style={{ color: 'var(--orange)' }}>
          {file.blocked_reason}
        </div>
      )}
    </div>
  )
})

const DiffEvidenceFile = memo(function DiffEvidenceFile({ file, t }: { file: RunUnifiedDiffFile; t: Translate }) {
  const lines = useMemo(() => file.lines || [], [file.lines])
  const visibleLines = useMemo(() => lines.slice(0, 8), [lines])
  return (
    <div className="rounded px-1.5 py-1.5 space-y-1" style={{ background: 'var(--bg)' }}>
      <div className="flex items-start gap-2">
        <span className="flex-1 min-w-0 font-mono break-words" style={{ color: 'var(--text)', fontSize: '10px' }}>
          {file.path}
        </span>
        <span className="shrink-0 rounded px-1 py-0.5" style={{ background: 'var(--bg2)', color: 'var(--text2)', fontSize: '10px' }}>
          +{file.added || 0} / -{file.removed || 0}{file.source ? ` / ${file.source}` : ''}{file.truncated ? ` / ${t('events.truncated')}` : ''}
        </span>
      </div>
      {file.blocked_reason && (
        <div className="leading-relaxed break-words" style={{ color: 'var(--orange)' }}>
          {file.blocked_reason}
        </div>
      )}
      {lines.length > 0 && (
        <div className="rounded overflow-hidden font-mono" style={{ background: 'var(--bg2)', fontSize: '10px' }}>
          {visibleLines.map((line, index) => (
            <div
              key={`${file.path}-${index}`}
              className="px-1 py-0.5 whitespace-pre-wrap break-words"
              style={{ color: diffLineColor(line.type) }}
            >
              {diffLinePrefix(line.type)}{line.text || ''}
            </div>
          ))}
          {lines.length > 8 && (
            <div className="px-1 py-0.5" style={{ color: 'var(--text2)' }}>
              {remainingText(lines.length - 8, 'events.moreDiffLines', t)}
            </div>
          )}
        </div>
      )}
    </div>
  )
})

const DurationChart = memo(function DurationChart({ timeline, t }: { timeline: RunTimelineItem[]; t: Translate }) {
  const steps = useMemo(() => computeDurationSteps(timeline), [timeline])
  const totalMs = useMemo(() => steps.reduce((sum, s) => sum + s.durationMs, 0), [steps])

  return (
    <div className="space-y-1">
      <div className="flex items-center justify-between px-1.5 py-1 rounded" style={{ background: 'var(--bg)' }}>
        <span style={{ color: 'var(--text2)', fontSize: '10px' }}>{t('events.duration.total')}</span>
        <span className="font-mono" style={{ color: 'var(--text)', fontSize: '10px' }}>{formatDuration(totalMs)}</span>
      </div>
      {steps.map((step, i) => (
        <div key={`${step.kind}-${i}`} className="rounded px-1.5 py-1 space-y-0.5" style={{ background: 'var(--bg)' }}>
          <div className="flex items-center justify-between gap-2">
            <span className="truncate flex-1" style={{ color: 'var(--text)', fontSize: '10px' }}>{step.label}</span>
            <span className="shrink-0 font-mono" style={{ color: 'var(--text2)', fontSize: '10px' }}>{formatDuration(step.durationMs)}</span>
            <span className="shrink-0" style={{ color: 'var(--text2)', fontSize: '9px', opacity: 0.6 }}>{step.percent}%</span>
          </div>
          <div className="h-1 rounded-full overflow-hidden" style={{ background: 'var(--bg2)' }}>
            <div
              className="h-full rounded-full transition-all"
              style={{
                width: `${Math.max(step.percent, 2)}%`,
                background: statusColor(step.status),
                minWidth: '2px',
              }}
            />
          </div>
        </div>
      ))}
    </div>
  )
})

function statusColor(status: string) {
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
      return 'var(--accent)'
    case 'skipped':
    case 'pending':
      return 'var(--orange)'
    default:
      return 'var(--text2)'
  }
}
