import { GitBranch, FileText, Check, Trash2, AlertTriangle } from 'lucide-react'
import { useTranslation } from '../../../i18n'
import { template } from '../../../utils/template'
import { allArtifactFiles, artifactReviewPresentation } from './helpers'
import type { ReviewState } from './types'

interface AgentReviewModalProps {
  review: ReviewState
  onClose: () => void
  onApplyAll: () => void
  onDiscardAll: () => void
  onMarkMerged: () => void
  onSelectFile: (file: string) => void
}

export default function AgentReviewModal({
  review,
  onClose,
  onApplyAll,
  onDiscardAll,
  onMarkMerged,
  onSelectFile,
}: AgentReviewModalProps) {
  const { t } = useTranslation()
  const worktree = review.artifact.worktree
  const reviewMeta = artifactReviewPresentation(review.artifact)
  const files = allArtifactFiles(review.artifact)

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center"
      style={{ background: 'rgba(0,0,0,0.5)' }}
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose()
      }}
    >
      <div
        className="rounded-lg shadow-2xl flex flex-col"
        role="dialog"
        aria-modal="true"
        aria-labelledby="agent-review-title"
        style={{ width: '90vw', maxWidth: '900px', height: '80vh', background: 'var(--bg2)', border: '1px solid var(--border)' }}
      >
        <div className="flex items-center justify-between p-3 border-b" style={{ borderColor: 'var(--border)' }}>
          <div className="flex items-center gap-2">
            <GitBranch size={14} style={{ color: 'var(--purple)' }} />
            <span id="agent-review-title" className="text-sm font-medium" style={{ color: 'var(--text)' }}>
              {template(t('agents.reviewTitle'), { name: review.artifact.agent_name })}
            </span>
            <span className="text-xs" style={{ color: 'var(--text2)' }}>
              {review.artifact.diff_count} {t('agents.files')}
            </span>
          </div>
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={onApplyAll}
              disabled={!reviewMeta.canApply}
              title={reviewMeta.canApply ? '' : t('agents.applyUnavailable')}
              className="flex items-center gap-1 text-xs px-3 py-1.5 rounded transition-colors disabled:opacity-50 hover:opacity-80"
              style={{
                background: reviewMeta.canApply ? 'var(--green)' : 'var(--bg3)',
                color: reviewMeta.canApply ? '#fff' : 'var(--text2)',
                border: reviewMeta.canApply ? '1px solid var(--green)' : '1px solid var(--border)',
              }}
            >
              <Check size={12} />
              {t('agents.applyAll')}
            </button>
            {reviewMeta.canMarkMerged && (
              <button
                type="button"
                onClick={onMarkMerged}
                className="flex items-center gap-1 text-xs px-3 py-1.5 rounded transition-colors hover:opacity-80"
                style={{ background: 'var(--green)', color: '#fff', border: '1px solid var(--green)' }}
              >
                <Check size={12} />
                {t('agents.markMerged')}
              </button>
            )}
            <button
              type="button"
              onClick={onDiscardAll}
              disabled={!reviewMeta.canDiscard}
              className="flex items-center gap-1 text-xs px-3 py-1.5 rounded transition-colors disabled:opacity-50 hover:opacity-80"
              style={{
                background: reviewMeta.canDiscard ? 'var(--red)' : 'var(--bg3)',
                color: reviewMeta.canDiscard ? '#fff' : 'var(--text2)',
                border: reviewMeta.canDiscard ? '1px solid var(--red)' : '1px solid var(--border)',
              }}
            >
              <Trash2 size={12} />
              {t('agents.discardAll')}
            </button>
            <button type="button" onClick={onClose} className="text-xs px-2 py-1.5 rounded" style={{ color: 'var(--text2)' }}>
              {t('agents.close')}
            </button>
          </div>
        </div>

        <div className="px-3 py-2 border-b text-xs" style={{ borderColor: 'var(--border)', color: 'var(--text2)' }}>
          <div>
            <span style={{ color: 'var(--text)' }}>{t('agents.worktreeLabel')}</span>
            <code className="ml-1 px-1 rounded" style={{ background: 'var(--bg)' }}>
              {worktree || t('agents.unprovided')}
            </code>
          </div>
          <div className="mt-1 flex items-center gap-1.5" style={{ color: reviewMeta.color }}>
            <AlertTriangle size={12} />
            <span>{t(reviewMeta.statusKey)}</span>
          </div>
        </div>

        <div className="flex-1 flex overflow-hidden">
          <div className="w-[200px] shrink-0 border-r overflow-y-auto" style={{ borderColor: 'var(--border)' }}>
            {files.length > 0 ? (
              files.map((f) => (
                <button
                  key={f}
                  type="button"
                  onClick={() => onSelectFile(f)}
                  aria-pressed={review.selectedFile === f}
                  className="w-full text-left px-3 py-1.5 text-xs truncate transition-colors block"
                  style={{
                    color: review.selectedFile === f ? 'var(--accent)' : 'var(--text2)',
                    background: review.selectedFile === f ? 'var(--bg3)' : 'transparent',
                  }}
                >
                  <FileText size={10} className="inline mr-1" />
                  {f}
                </button>
              ))
            ) : (
              <div className="px-3 py-2 text-xs" style={{ color: 'var(--text2)' }}>
                {t('agents.noReviewFiles')}
              </div>
            )}
          </div>

          <div className="flex-1 overflow-auto p-3">
            {review.loading ? (
              <div className="text-xs" style={{ color: 'var(--text2)' }}>
                {t('agents.loading')}
              </div>
            ) : review.selectedFile ? (
              <div className="space-y-3">
                <div className="text-xs font-medium" style={{ color: 'var(--text)' }}>
                  {review.selectedFile}
                </div>
                {review.previewable === false ? (
                  <div
                    className="flex items-start gap-2 rounded p-3 text-xs"
                    style={{ background: 'var(--bg)', color: 'var(--text2)', border: '1px solid var(--border)' }}
                  >
                    <AlertTriangle size={14} style={{ color: 'var(--orange)' }} />
                    <div>
                      <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>
                        {t('agents.fileBlockedTitle')}
                      </div>
                      <div>{review.blockedReason || t('agents.fileBlockedReason')}</div>
                    </div>
                  </div>
                ) : (
                  <div className="grid grid-cols-2 gap-2 text-xs" style={{ fontFamily: 'monospace' }}>
                    <div>
                      <div className="mb-1" style={{ color: 'var(--text2)' }}>
                        {t('agents.original')}
                      </div>
                      <pre className="p-2 rounded overflow-x-auto" style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: '50vh', overflowY: 'auto', whiteSpace: 'pre-wrap', wordBreak: 'break-all' }}>
                        {review.original || t('agents.emptyFile')}
                      </pre>
                    </div>
                    <div>
                      <div className="mb-1" style={{ color: 'var(--text2)' }}>
                        {t('agents.modified')}
                      </div>
                      <pre className="p-2 rounded overflow-x-auto" style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: '50vh', overflowY: 'auto', whiteSpace: 'pre-wrap', wordBreak: 'break-all' }}>
                        {review.modified || t('agents.emptyFile')}
                      </pre>
                    </div>
                  </div>
                )}
              </div>
            ) : (
              <div className="flex items-center justify-center h-full text-xs" style={{ color: 'var(--text2)' }}>
                {files.length > 0 ? t('agents.selectFile') : t('agents.noReviewFiles')}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
