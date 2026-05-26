import { GitPullRequest, Loader2, Play, RefreshCw } from 'lucide-react'
import { useTranslation } from '../../../i18n'
import type { GitHubReviewTask } from './useGitHubReviewTasks'

interface GitHubReviewTasksProps {
  state?: string
  message?: string
  prNumber?: number
  prUrl?: string
  tasks: GitHubReviewTask[]
  loading: boolean
  error: string
  startingId: string
  running: boolean
  onRefresh: () => void
  onStart: (task: GitHubReviewTask) => void
}

export default function GitHubReviewTasks({
  state,
  message,
  prNumber,
  prUrl,
  tasks,
  loading,
  error,
  startingId,
  running,
  onRefresh,
  onStart,
}: GitHubReviewTasksProps) {
  const { t } = useTranslation()
  const available = state === 'available' && tasks.length > 0

  return (
    <div className="mb-3 rounded p-2 space-y-2" style={{ background: 'var(--bg3)', border: '1px solid var(--border)' }}>
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2 min-w-0">
          <GitPullRequest size={13} style={{ color: 'var(--text2)' }} />
          <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>{t('agents.reviewCommentTask')}</span>
          {prNumber ? (
            prUrl ? (
              <a className="text-[10px] truncate" href={prUrl} target="_blank" rel="noreferrer" style={{ color: 'var(--accent)' }}>
                #{prNumber}
              </a>
            ) : (
              <span className="text-[10px]" style={{ color: 'var(--text2)' }}>#{prNumber}</span>
            )
          ) : null}
        </div>
        <button
          type="button"
          onClick={onRefresh}
          disabled={loading}
          title={t('agents.refreshComments')}
          className="p-1 rounded transition-opacity disabled:opacity-40 hover:opacity-80"
          style={{ color: 'var(--text2)' }}
        >
          <RefreshCw size={12} className={loading ? 'animate-spin' : ''} />
        </button>
      </div>

      {error && (
        <div className="rounded px-2 py-1.5 text-xs" style={{ color: 'var(--red)', background: 'var(--bg)' }}>
          {error}
        </div>
      )}

      {!error && !loading && !available && (
        <div className="rounded px-2 py-1.5 text-xs" style={{ color: 'var(--text2)', background: 'var(--bg)' }}>
          {message || t('agents.noComments')}
        </div>
      )}

      {available && (
        <div className="space-y-1.5">
          {tasks.slice(0, 6).map((task) => {
            const busy = startingId === task.id
            const location = task.path ? `${task.path}${task.line ? `:${task.line}` : ''}` : 'PR review'
            return (
              <button
                key={task.id || `${task.source}-${location}`}
                type="button"
                onClick={() => onStart(task)}
                disabled={running || !!startingId}
                className="w-full text-left rounded px-2 py-1.5 transition-opacity disabled:opacity-50 hover:opacity-80"
                style={{ background: 'var(--bg)', border: '1px solid var(--border)' }}
              >
                <div className="flex items-center gap-2">
                  <span className="min-w-0 flex-1 truncate text-xs" style={{ color: 'var(--text)' }}>
                    {task.title || location}
                  </span>
                  {busy ? (
                    <Loader2 size={12} className="animate-spin" style={{ color: 'var(--accent)' }} />
                  ) : (
                    <Play size={12} style={{ color: 'var(--text2)' }} />
                  )}
                </div>
                <div className="mt-0.5 truncate text-[10px]" style={{ color: 'var(--text2)' }}>
                  {task.author ? `@${task.author} · ` : ''}{location}
                </div>
                <div className="mt-0.5 line-clamp-2 text-[10px]" style={{ color: 'var(--text2)' }}>
                  {task.comment}
                </div>
              </button>
            )
          })}
          {tasks.length > 6 && (
            <div className="text-[10px]" style={{ color: 'var(--text2)' }}>
              {template(t('agents.moreComments'), { count: String(tasks.length - 6) })}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

function template(value: string, replacements: Record<string, string>) {
  return Object.entries(replacements).reduce((text, [key, replacement]) => text.replace(`{${key}}`, replacement), value)
}
