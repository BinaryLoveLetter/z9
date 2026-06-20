import { Check, ChevronDown, ChevronRight, Eye, GitPullRequest, Loader2 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from '../../../i18n'
import type { GitHubReviewTask } from './useGitHubReviewTasks'
import { useGitHubPRWriteApproval } from './useGitHubPRWriteApproval'

interface GitHubPRWritePanelProps {
  tasks: GitHubReviewTask[]
}

export default function GitHubPRWritePanel({ tasks }: GitHubPRWritePanelProps) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const approval = useGitHubPRWriteApproval(tasks)
  const isUpdate = approval.mode === 'update'

  return (
    <div className="mb-3 rounded p-2 space-y-2" style={{ background: 'var(--bg3)', border: '1px solid var(--border)' }}>
      <button
        type="button"
        onClick={() => setOpen((next) => !next)}
        aria-expanded={open}
        className="w-full flex items-center justify-between gap-2 text-left"
      >
        <div className="flex items-center gap-2 min-w-0">
          <GitPullRequest size={13} style={{ color: 'var(--text2)' }} />
          <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>{t('agents.confirmGitHubWrite')}</span>
          <span className="text-[10px] truncate" style={{ color: 'var(--text2)' }}>{t('agents.preview')}</span>
        </div>
        {open ? <ChevronDown size={13} style={{ color: 'var(--text2)' }} /> : <ChevronRight size={13} style={{ color: 'var(--text2)' }} />}
      </button>

      {open && (
        <div className="space-y-2">
          <div className="grid grid-cols-2 gap-1">
            <button
              type="button"
              onClick={() => approval.setMode('update')}
              aria-pressed={isUpdate}
              className="text-xs px-2 py-1 rounded"
              style={{
                background: isUpdate ? 'var(--bg)' : 'transparent',
                color: isUpdate ? 'var(--text)' : 'var(--text2)',
                border: '1px solid var(--border)',
              }}
            >
              {t('agents.writeTargetCurrentPR')}
            </button>
            <button
              type="button"
              onClick={() => approval.setMode('comment')}
              aria-pressed={!isUpdate}
              className="text-xs px-2 py-1 rounded"
              style={{
                background: !isUpdate ? 'var(--bg)' : 'transparent',
                color: !isUpdate ? 'var(--text)' : 'var(--text2)',
                border: '1px solid var(--border)',
              }}
            >
              {t('agents.prComment')}
            </button>
          </div>

          {isUpdate ? (
            <div className="space-y-1.5">
              <input
                value={approval.title}
                onChange={(e) => approval.setTitle(e.target.value)}
                className="w-full text-xs px-2 py-1 rounded border outline-none"
                style={{ background: 'var(--bg)', color: 'var(--text)', borderColor: 'var(--border)' }}
                placeholder={t('agents.prTitlePlaceholder')}
                aria-label={t('agents.prTitlePlaceholder')}
              />
              <textarea
                value={approval.body}
                onChange={(e) => approval.setBody(e.target.value)}
                rows={4}
                className="w-full text-xs px-2 py-1 rounded border outline-none resize-none"
                style={{ background: 'var(--bg)', color: 'var(--text)', borderColor: 'var(--border)' }}
                placeholder={t('agents.prBodyPlaceholder')}
                aria-label={t('agents.prBodyPlaceholder')}
              />
            </div>
          ) : (
            <div className="space-y-1.5">
              <select
                value={approval.commentID}
                onChange={(e) => approval.setCommentID(e.target.value)}
                className="w-full text-xs px-2 py-1 rounded border outline-none"
                style={{ background: 'var(--bg)', color: 'var(--text)', borderColor: 'var(--border)' }}
                aria-label={t('agents.prComment')}
              >
                <option value="">{t('agents.prNormalComment')}</option>
                {approval.reviewReplyTargets.map((target) => (
                  <option key={target.id} value={target.id}>{target.label}</option>
                ))}
              </select>
              <textarea
                value={approval.commentBody}
                onChange={(e) => approval.setCommentBody(e.target.value)}
                rows={4}
                className="w-full text-xs px-2 py-1 rounded border outline-none resize-none"
                style={{ background: 'var(--bg)', color: 'var(--text)', borderColor: 'var(--border)' }}
                placeholder={t('agents.commentBodyPlaceholder')}
                aria-label={t('agents.commentBodyPlaceholder')}
              />
            </div>
          )}

          {approval.error && (
            <div className="rounded px-2 py-1.5 text-xs" style={{ color: 'var(--red)', background: 'var(--bg)' }}>
              {approval.error}
            </div>
          )}

          {approval.preview && (
            <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg)', border: '1px solid var(--border)' }}>
              <div className="flex items-center justify-between gap-2">
                <span className="text-[10px] truncate" style={{ color: 'var(--text2)' }}>
                  {approval.preview.target || `PR #${approval.preview.pr_number || ''}`}
                </span>
                {approval.previewStale && <span className="text-[10px]" style={{ color: 'var(--orange)' }}>{t('agents.previewStale')}</span>}
              </div>
              {approval.preview.title && (
                <div className="text-xs truncate" style={{ color: 'var(--text)' }}>{approval.preview.title}</div>
              )}
              <pre className="text-[10px] leading-4 max-h-32 overflow-auto whitespace-pre-wrap break-words" style={{ color: 'var(--text2)' }}>
                {approval.preview.body}
              </pre>
            </div>
          )}

          {approval.resultURL && (
            <a className="block text-[10px] truncate" href={approval.resultURL} target="_blank" rel="noreferrer" style={{ color: 'var(--accent)' }}>
              {approval.resultURL}
            </a>
          )}

          <div className="flex items-center justify-end gap-1.5">
            <button
              type="button"
              onClick={approval.previewWrite}
              disabled={approval.loading}
              aria-busy={approval.loading}
              className="flex items-center gap-1 text-xs px-2 py-1 rounded disabled:opacity-50"
              style={{ background: 'var(--bg)', color: 'var(--text2)', border: '1px solid var(--border)' }}
            >
              {approval.loading ? <Loader2 size={11} className="animate-spin" /> : <Eye size={11} />}
              {t('agents.preview')}
            </button>
            <button
              type="button"
              onClick={approval.confirmWrite}
              disabled={approval.loading}
              aria-busy={approval.loading}
              className="flex items-center gap-1 text-xs px-2 py-1 rounded disabled:opacity-50"
              style={{ background: 'var(--bg)', color: 'var(--red)', border: '1px solid var(--border)' }}
            >
              {approval.loading ? <Loader2 size={11} className="animate-spin" /> : <Check size={11} />}
              {t('agents.confirmWrite')}
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
