import { Square, GitBranch, FileText, TestTube, Hash, Timer, Eye, CheckCircle } from 'lucide-react'
import { useTranslation, type TranslationKey } from '../../../i18n'
import { template } from '../../../utils/template'
import { artifactReviewPresentation, fmtDuration, reviewResolutionLabelKey, statusStyle } from './helpers'
import type { AgentThread, RunArtifact } from './types'

interface AgentThreadCardProps {
  thread: AgentThread
  artifact?: RunArtifact
  isOpen: boolean
  onToggle: (thread: AgentThread) => void
  onAbort: (thread: AgentThread) => void
  onOpenReview: (artifact: RunArtifact) => void
}

export default function AgentThreadCard({
  thread,
  artifact,
  isOpen,
  onToggle,
  onAbort,
  onOpenReview,
}: AgentThreadCardProps) {
  const { t } = useTranslation()
  const status = statusStyle(thread.status)
  const Icon = status.icon
  const worktree = artifact ? artifact.worktree : thread.worktree
  const reviewMeta = artifact ? artifactReviewPresentation(artifact) : null
  const resolution = artifact?.review_resolution

  return (
    <div className="rounded-lg mb-1.5 overflow-hidden" style={{ background: 'var(--bg3)' }}>
      <div className="w-full flex items-center gap-2 p-2 transition-colors hover:opacity-80">
        <button
          type="button"
          onClick={() => onToggle(thread)}
          aria-expanded={isOpen}
          className="flex flex-1 min-w-0 items-center gap-2 text-left"
        >
          <Icon size={12} style={{ color: status.bg }} />
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-1.5">
              <span className="text-xs font-medium truncate" style={{ color: 'var(--text)' }}>
                {thread.agent_name}
              </span>
              {artifact && <GitBranch size={10} style={{ color: 'var(--purple)' }} />}
            </div>
            <div className="text-xs" style={{ color: 'var(--text2)' }}>
              {thread.agent_role} / {agentStatusLabel(thread.status, t)}
            </div>
          </div>
        </button>
        {thread.status === 'running' && (
          <button
            type="button"
            aria-label={t('agents.stop')}
            onClick={(e) => {
              e.stopPropagation()
              onAbort(thread)
            }}
            className="p-1 rounded"
            style={{ color: 'var(--red)' }}
          >
            <Square size={12} />
          </button>
        )}
      </div>

      {isOpen && (
        <div className="px-2 pb-2 space-y-1.5">
          {artifact ? (
            <>
              <div className="flex items-center gap-3 text-xs" style={{ color: 'var(--text2)' }}>
                <span className="flex items-center gap-1">
                  <Timer size={10} />
                  {fmtDuration(artifact.duration_ms)}
                </span>
                <span className="flex items-center gap-1">
                  <Hash size={10} />
                  {artifact.tool_calls} {t('agents.toolCalls')}
                </span>
                {artifact.diff_count > 0 && (
                  <span className="flex items-center gap-1" style={{ color: 'var(--accent)' }}>
                    <FileText size={10} />
                    {artifact.diff_count} {t('agents.files')}
                  </span>
                )}
                {artifact.test_output && (
                  <span className="flex items-center gap-1" style={{ color: 'var(--green)' }}>
                    <TestTube size={10} />
                    {t('agents.tests')}
                  </span>
                )}
              </div>

              {worktree && (
                <div className="text-xs" style={{ color: 'var(--text2)' }}>
                  <span style={{ color: 'var(--text)' }}>{t('agents.worktree')}</span>
                  <code className="ml-1 px-1 rounded" style={{ background: 'var(--bg)' }}>
                    {worktree}
                  </code>
                </div>
              )}

              {reviewMeta && reviewMeta.statusKey !== 'agents.reviewStatusNone' && (
                <div
                  className="flex items-center gap-1.5 text-xs px-2 py-1 rounded"
                  style={{ background: 'var(--bg)', color: reviewMeta.color, border: '1px solid var(--border)' }}
                  title={artifact.review_reason || ''}
                >
                  <Eye size={11} />
                  <span>{t(reviewMeta.statusKey)}</span>
                </div>
              )}

              {resolution && (
                <div
                  className="flex min-w-0 items-center gap-1.5 text-xs px-2 py-1 rounded"
                  style={{ background: 'var(--bg)', color: 'var(--green)', border: '1px solid var(--border)' }}
                  title={resolution.reason || artifact.review_reason || ''}
                >
                  <CheckCircle size={11} />
                  <span className="shrink-0">
                    {template(t(reviewResolutionLabelKey(resolution.action)), { count: String(resolution.file_count ?? artifact.diff_count ?? 0) })}
                  </span>
                  {resolution.removed_worktree && (
                    <code className="min-w-0 truncate px-1 rounded" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
                      {resolution.removed_worktree}
                    </code>
                  )}
                </div>
              )}

              {reviewMeta?.canOpenReview && (
                <button
                  type="button"
                  onClick={(e) => {
                    e.stopPropagation()
                    onOpenReview(artifact)
                  }}
                  className="flex items-center gap-1.5 text-xs px-2 py-1 rounded w-full transition-colors hover:opacity-80"
                  style={{
                    background: reviewMeta.canApply ? 'var(--accent)' : 'var(--bg)',
                    color: reviewMeta.canApply ? '#fff' : reviewMeta.color,
                    border: reviewMeta.canApply ? '1px solid var(--accent)' : '1px solid var(--border)',
                  }}
                >
                  <Eye size={11} />
                  {reviewMeta.action === 'open_review'
                    ? template(t('agents.reviewChanges'), { count: String(artifact.diff_count) })
                    : t(reviewMeta.actionKey)}
                </button>
              )}

              {artifact.files_modified && artifact.files_modified.length > 0 && (
                <div className="text-xs" style={{ color: 'var(--text2)' }}>
                  <span style={{ color: 'var(--text)' }}>{t('agents.modifyLabel')}</span>
                  {artifact.files_modified.map((file, index) => (
                    <code key={index} className="ml-1 px-1 rounded text-xs" style={{ background: 'var(--bg)' }}>
                      {file}
                    </code>
                  ))}
                </div>
              )}

              {artifact.diff_stat && (
                <pre
                  className="text-xs p-1.5 rounded overflow-x-auto"
                  style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: '120px', overflowY: 'auto' }}
                >
                  {artifact.diff_stat}
                </pre>
              )}

              {artifact.test_output && (
                <details>
                  <summary className="text-xs cursor-pointer" style={{ color: artifact.test_output.includes('FAIL') ? 'var(--red)' : 'var(--green)' }}>
                    <TestTube size={10} className="inline mr-1" />
                    {t('agents.testOutput')}
                  </summary>
                  <pre
                    className="text-xs mt-1 p-1.5 rounded overflow-x-auto"
                    style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: '150px', overflowY: 'auto' }}
                  >
                    {artifact.test_output}
                  </pre>
                </details>
              )}

              {artifact.error_message && (
                <div className="text-xs p-1.5 rounded" style={{ background: 'rgba(248,81,73,0.1)', color: 'var(--red)', border: '1px solid var(--red)' }}>
                  {artifact.error_message}
                </div>
              )}

              {artifact.summary && (
                <div className="text-xs" style={{ color: 'var(--text2)', maxHeight: '80px', overflowY: 'auto' }}>
                  {artifact.summary.slice(0, 300)}
                  {artifact.summary.length > 300 ? '...' : ''}
                </div>
              )}
            </>
          ) : (
            <div className="text-xs" style={{ color: 'var(--text2)' }}>
              {thread.summary ? thread.summary.slice(0, 150) + (thread.summary.length > 150 ? '...' : '') : t('agents.loading')}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

function agentStatusLabel(status: string, t: (key: TranslationKey, fallback?: string) => string) {
  switch (status) {
    case 'running': return t('agents.running')
    case 'completed': return t('agents.completed')
    case 'failed': return t('agents.failed')
    case 'stopped': return t('agents.stopped')
    default: return status || t('agents.unknown')
  }
}
