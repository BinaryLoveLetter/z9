import { useState, useEffect, useCallback } from 'react'
import { GitBranch, GitCommit, GitFork, History, RefreshCw, Plus, Trash2, Upload, Download, ExternalLink, CheckCircle, XCircle, Clock, MessageSquare } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation } from '../../i18n'
import Skeleton from '../common/Skeleton'

interface GitStatus {
  branch: string
  ahead: number
  behind: number
  dirty: boolean
}

interface GitBranchInfo {
  name: string
  current: boolean
  remote?: string
}

interface GitCommitInfo {
  hash: string
  message: string
  author: string
  date: string
}

interface CICheck {
  name: string
  status: string
  conclusion: string
  details_url?: string
}

interface CIStatus {
  state: string
  message: string
  pr_url?: string
  pr_number?: number
  total: number
  successful: number
  pending: number
  failed: number
  checks: CICheck[]
}

interface ReviewComment {
  id: number
  body: string
  author: string
  path: string
  line?: number
  created_at: string
}

export default function GitTab() {
  const { t } = useTranslation()
  const [status, setStatus] = useState<GitStatus | null>(null)
  const [branches, setBranches] = useState<GitBranchInfo[]>([])
  const [log, setLog] = useState<GitCommitInfo[]>([])
  const [loading, setLoading] = useState(false)
  const [activeSection, setActiveSection] = useState<'status' | 'branches' | 'log' | 'ci' | 'reviews'>('status')
  const [newBranchName, setNewBranchName] = useState('')
  const [showNewBranch, setShowNewBranch] = useState(false)
  const [commitMessage, setCommitMessage] = useState('')
  const [committing, setCommitting] = useState(false)
  const [pushing, setPushing] = useState(false)
  const [pulling, setPulling] = useState(false)
  const [showPRModal, setShowPRModal] = useState(false)
  const [prTitle, setPrTitle] = useState('')
  const [prBody, setPrBody] = useState('')
  const [prURL, setPrURL] = useState('')
  const [creatingPR, setCreatingPR] = useState(false)
  const [ciStatus, setCIStatus] = useState<CIStatus | null>(null)
  const [ciLoading, setCILoading] = useState(false)
  const [reviews, setReviews] = useState<ReviewComment[]>([])
  const [reviewsLoading, setReviewsLoading] = useState(false)

  const loadGitData = useCallback(async () => {
    setLoading(true)
    try {
      // Load status
      const statusData = await api.get<{ branch?: string; ahead?: number; behind?: number; dirty?: boolean }>('/git/status')
      if (statusData.branch) {
        setStatus({
          branch: statusData.branch,
          ahead: statusData.ahead || 0,
          behind: statusData.behind || 0,
          dirty: statusData.dirty || false,
        })
      }

      // Load branches
      const branchesData = await api.get<{ branches?: GitBranchInfo[] }>('/git/branches')
      setBranches(branchesData.branches || [])

      // Load recent commits
      const logData = await api.get<{ commits?: GitCommitInfo[] }>('/git/log?limit=20')
      setLog(logData.commits || [])
    } catch (err) {
      console.error('Failed to load git data:', err)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    const timer = setTimeout(() => loadGitData(), 0)
    return () => clearTimeout(timer)
  }, [loadGitData])

  const handleCommit = async () => {
    if (!commitMessage.trim()) return
    setCommitting(true)
    try {
      // Auto-stage all changes before commit
      await api.post('/git/commit', { message: commitMessage, auto_stage: true })
      setCommitMessage('')
      loadGitData()
    } catch (err) {
      console.error('Commit failed:', err)
    } finally {
      setCommitting(false)
    }
  }

  const handleCreateBranch = async () => {
    if (!newBranchName.trim()) return
    try {
      await api.post('/git/branch', { name: newBranchName, action: 'create' })
      setNewBranchName('')
      setShowNewBranch(false)
      loadGitData()
    } catch (err) {
      console.error('Create branch failed:', err)
    }
  }

  const handleSwitchBranch = async (branchName: string) => {
    try {
      await api.post('/git/branch', { name: branchName, action: 'switch' })
      loadGitData()
    } catch (err) {
      console.error('Switch branch failed:', err)
    }
  }

  const handleDeleteBranch = async (branchName: string) => {
    if (!confirm(t('git.confirmDeleteBranch', `Delete branch "${branchName}"?`))) return
    try {
      await api.post('/git/branch', { name: branchName, action: 'delete' })
      loadGitData()
    } catch (err) {
      console.error('Delete branch failed:', err)
    }
  }

  const handlePush = async () => {
    if (!confirm(t('git.confirmPush', 'Push current branch to remote?'))) return
    setPushing(true)
    try {
      await api.post('/git/push', {})
      loadGitData()
    } catch (err) {
      console.error('Push failed:', err)
    } finally {
      setPushing(false)
    }
  }

  const handlePull = async () => {
    if (!confirm(t('git.confirmPull', 'Pull latest changes from remote?'))) return
    setPulling(true)
    try {
      await api.post('/git/pull', {})
      loadGitData()
    } catch (err) {
      console.error('Pull failed:', err)
    } finally {
      setPulling(false)
    }
  }

  const handleCreatePR = async () => {
    if (!prTitle.trim()) return
    setCreatingPR(true)
    try {
      const data = await api.post<{ url?: string }>('/git/pr', { title: prTitle, body: prBody })
      if (data.url) {
        setPrURL(data.url)
        setShowPRModal(false)
        setPrTitle('')
        setPrBody('')
      }
    } catch (err) {
      console.error('Create PR failed:', err)
    } finally {
      setCreatingPR(false)
    }
  }

  const loadCIStatus = useCallback(async () => {
    setCILoading(true)
    try {
      const data = await api.get<{ ci?: CIStatus }>('/github/checks')
      if (data.ci) setCIStatus(data.ci)
    } catch (err) {
      console.error('Failed to load CI status:', err)
    } finally {
      setCILoading(false)
    }
  }, [])

  const loadReviews = useCallback(async () => {
    setReviewsLoading(true)
    try {
      const data = await api.get<{ review_comments?: { comments?: ReviewComment[] } }>('/github/comments')
      // Backend returns {ok: true, review_comments: {comments: [...]}}
      const comments = data.review_comments?.comments || []
      setReviews(comments)
    } catch (err) {
      console.error('Failed to load reviews:', err)
    } finally {
      setReviewsLoading(false)
    }
  }, [])

  return (
    <div className="flex flex-col h-full">
      {/* Header */}
      <div className="flex items-center justify-between px-2 pt-2 pb-1">
        <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
          <GitBranch size={13} style={{ color: 'var(--accent)' }} />
          {t('git.title', 'Git')}
        </div>
        <div className="flex items-center gap-1">
          <button
            type="button"
            aria-label={t('git.pull', 'Pull')}
            onClick={handlePull}
            disabled={pulling || loading}
            className="p-0.5 rounded transition-colors hover:opacity-80"
            style={{ color: 'var(--text2)' }}
            title={t('git.pull', 'Pull')}
          >
            <Download size={12} className={pulling ? 'animate-spin' : ''} />
          </button>
          <button
            type="button"
            aria-label={t('git.push', 'Push')}
            onClick={handlePush}
            disabled={pushing || loading}
            className="p-0.5 rounded transition-colors hover:opacity-80"
            style={{ color: 'var(--text2)' }}
            title={t('git.push', 'Push')}
          >
            <Upload size={12} className={pushing ? 'animate-spin' : ''} />
          </button>
          <button
            type="button"
            aria-label={t('git.refresh', 'Refresh')}
            onClick={loadGitData}
            disabled={loading}
            className="p-0.5 rounded transition-colors"
            style={{ color: 'var(--text2)' }}
            title={t('git.refresh', 'Refresh')}
          >
            <RefreshCw size={12} className={loading ? 'animate-spin' : ''} />
          </button>
        </div>
      </div>

      {/* Section tabs */}
      <div className="flex border-b px-2 overflow-x-auto" style={{ borderColor: 'var(--border)' }}>
        {[
          { id: 'status' as const, icon: GitCommit, label: t('git.status', 'Status') },
          { id: 'branches' as const, icon: GitFork, label: t('git.branches', 'Branches') },
          { id: 'log' as const, icon: History, label: t('git.log', 'Log') },
          { id: 'ci' as const, icon: CheckCircle, label: t('git.ci', 'CI') },
          { id: 'reviews' as const, icon: MessageSquare, label: t('git.reviews', 'Reviews') },
        ].map(({ id, icon: Icon, label }) => (
          <button
            type="button"
            aria-pressed={activeSection === id}
            key={id}
            onClick={() => {
              setActiveSection(id)
              if (id === 'ci' && !ciStatus) loadCIStatus()
              if (id === 'reviews' && reviews.length === 0) loadReviews()
            }}
            className="flex items-center gap-1 px-2 py-1.5 text-xs transition-colors border-b-2 whitespace-nowrap"
            style={{
              color: activeSection === id ? 'var(--accent)' : 'var(--text2)',
              borderBottomColor: activeSection === id ? 'var(--accent)' : 'transparent',
            }}
          >
            <Icon size={11} />
            {label}
          </button>
        ))}
      </div>

      {/* Content */}
      <div className="flex-1 overflow-y-auto px-2 py-2">
        {loading && <Skeleton lines={3} />}

        {/* Status section */}
        {!loading && activeSection === 'status' && status && (
          <div className="space-y-3">
            {/* Current branch */}
            <div className="rounded-lg p-2.5" style={{ background: 'var(--bg3)' }}>
              <div className="flex items-center gap-2 mb-2">
                <GitBranch size={14} style={{ color: 'var(--accent)' }} />
                <span className="font-medium text-sm" style={{ color: 'var(--text)' }}>
                  {status.branch}
                </span>
                {status.dirty && (
                  <span className="text-xs px-1.5 py-0.5 rounded" style={{ background: 'var(--orange)', color: '#fff' }}>
                    {t('git.uncommitted', 'Uncommitted')}
                  </span>
                )}
              </div>
              {(status.ahead > 0 || status.behind > 0) && (
                <div className="flex gap-3 text-xs" style={{ color: 'var(--text2)' }}>
                  {status.ahead > 0 && <span>↑ {status.ahead} {t('git.ahead', 'ahead')}</span>}
                  {status.behind > 0 && <span>↓ {status.behind} {t('git.behind', 'behind')}</span>}
                </div>
              )}
            </div>

            {/* Quick commit */}
            {status.dirty && (
              <div className="rounded-lg p-2.5" style={{ background: 'var(--bg3)' }}>
                <div className="text-xs font-medium mb-2" style={{ color: 'var(--text)' }}>
                  {t('git.quickCommit', 'Quick Commit')}
                </div>
                <div className="flex gap-2">
                  <input
                    type="text"
                    value={commitMessage}
                    onChange={(e) => setCommitMessage(e.target.value)}
                    placeholder={t('git.commitPlaceholder', 'Commit message...')}
                    aria-label={t('git.commitPlaceholder', 'Commit message...')}
                    className="flex-1 px-2 py-1.5 rounded text-xs"
                    style={{ background: 'var(--bg)', color: 'var(--text)', border: '1px solid var(--border)' }}
                    onKeyDown={(e) => e.key === 'Enter' && handleCommit()}
                  />
                  <button
                    type="button"
                    onClick={handleCommit}
                    disabled={committing || !commitMessage.trim()}
                    className="px-3 py-1.5 rounded text-xs transition-opacity hover:opacity-80 disabled:opacity-40"
                    style={{ background: 'var(--accent)', color: '#fff' }}
                  >
                    {committing ? '...' : t('git.commit', 'Commit')}
                  </button>
                </div>
              </div>
            )}

            {/* Create PR */}
            {!status.dirty && (
              <div className="rounded-lg p-2.5" style={{ background: 'var(--bg3)' }}>
                <button
                  type="button"
                  onClick={() => setShowPRModal(true)}
                  className="w-full flex items-center justify-center gap-1.5 py-2 rounded text-xs transition-opacity hover:opacity-80"
                  style={{ background: 'var(--accent)', color: '#fff' }}
                >
                  <ExternalLink size={12} />
                  {t('git.createPR', 'Create Pull Request')}
                </button>
              </div>
            )}

            {/* PR URL display */}
            {prURL && (
              <div className="rounded-lg p-2.5" style={{ background: 'var(--bg3)' }}>
                <div className="text-xs font-medium mb-1" style={{ color: 'var(--text)' }}>
                  {t('git.prCreated', 'PR Created')}
                </div>
                <a
                  href={prURL}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-xs break-all hover:underline"
                  style={{ color: 'var(--accent)' }}
                >
                  {prURL}
                </a>
              </div>
            )}
          </div>
        )}

        {/* Branches section */}
        {!loading && activeSection === 'branches' && (
          <div className="space-y-2">
            {/* New branch */}
            {!showNewBranch ? (
              <button
                type="button"
                onClick={() => setShowNewBranch(true)}
                className="w-full flex items-center justify-center gap-1 py-2 rounded-lg text-xs border-dashed transition-colors hover:opacity-80"
                style={{ color: 'var(--text2)', border: '1px dashed var(--border)' }}
              >
                <Plus size={12} />
                {t('git.newBranch', 'New Branch')}
              </button>
            ) : (
              <div className="rounded-lg p-2.5" style={{ background: 'var(--bg3)' }}>
                <div className="flex gap-2">
                  <input
                    type="text"
                    value={newBranchName}
                    onChange={(e) => setNewBranchName(e.target.value)}
                    placeholder={t('git.branchName', 'Branch name...')}
                    aria-label={t('git.branchName', 'Branch name...')}
                    className="flex-1 px-2 py-1.5 rounded text-xs"
                    style={{ background: 'var(--bg)', color: 'var(--text)', border: '1px solid var(--border)' }}
                    onKeyDown={(e) => e.key === 'Enter' && handleCreateBranch()}
                  />
                  <button
                    type="button"
                    onClick={handleCreateBranch}
                    disabled={!newBranchName.trim()}
                    className="px-3 py-1.5 rounded text-xs transition-opacity hover:opacity-80 disabled:opacity-40"
                    style={{ background: 'var(--accent)', color: '#fff' }}
                  >
                    {t('git.create', 'Create')}
                  </button>
                  <button
                    type="button"
                    onClick={() => { setShowNewBranch(false); setNewBranchName('') }}
                    className="px-2 py-1.5 rounded text-xs transition-opacity hover:opacity-80"
                    style={{ background: 'var(--bg)', color: 'var(--text2)' }}
                  >
                    {t('git.cancel', 'Cancel')}
                  </button>
                </div>
              </div>
            )}

            {/* Branch list */}
            {branches.map((branch) => (
              <div
                key={branch.name}
                className="flex items-center gap-2 px-2.5 py-2 rounded-lg transition-colors"
                style={{ background: branch.current ? 'var(--bg4)' : 'var(--bg3)' }}
              >
                <GitBranch size={12} style={{ color: branch.current ? 'var(--accent)' : 'var(--text2)' }} />
                <span className="flex-1 text-xs font-mono truncate" style={{ color: 'var(--text)' }}>
                  {branch.name}
                </span>
                {branch.current && (
                  <span className="text-xs px-1.5 py-0.5 rounded" style={{ background: 'var(--accent)', color: '#fff', fontSize: '10px' }}>
                    {t('git.current', 'current')}
                  </span>
                )}
                {!branch.current && (
                  <div className="flex gap-1">
                    <button
                      type="button"
                      aria-label={t('git.switch', 'Switch') + `: ${branch.name}`}
                      onClick={() => handleSwitchBranch(branch.name)}
                      className="px-1.5 py-0.5 rounded text-xs transition-opacity hover:opacity-80"
                      style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: '10px' }}
                    >
                      {t('git.switch', 'Switch')}
                    </button>
                    <button
                      type="button"
                      aria-label={t('git.confirmDeleteBranch', `Delete branch "${branch.name}"?`)}
                      onClick={() => handleDeleteBranch(branch.name)}
                      className="px-1.5 py-0.5 rounded text-xs transition-opacity hover:opacity-80"
                      style={{ background: 'var(--bg)', color: 'var(--red)', fontSize: '10px' }}
                    >
                      <Trash2 size={10} />
                    </button>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}

        {/* Log section */}
        {!loading && activeSection === 'log' && (
          <div className="space-y-1.5">
            {log.length === 0 && (
              <div className="text-xs text-center py-6" style={{ color: 'var(--text2)' }}>
                <History size={24} className="mx-auto mb-2 opacity-30" />
                <p>{t('git.noCommits', 'No commits yet')}</p>
              </div>
            )}
            {log.map((commit) => (
              <div
                key={commit.hash}
                className="rounded-lg px-2.5 py-2 transition-colors hover:opacity-90"
                style={{ background: 'var(--bg3)' }}
              >
                <div className="flex items-start gap-2">
                  <GitCommit size={12} className="shrink-0 mt-0.5" style={{ color: 'var(--text2)' }} />
                  <div className="flex-1 min-w-0">
                    <div className="text-xs font-medium truncate" style={{ color: 'var(--text)' }}>
                      {commit.message}
                    </div>
                    <div className="flex items-center gap-2 mt-1" style={{ color: 'var(--text2)', fontSize: '10px' }}>
                      <span className="font-mono">{commit.hash.slice(0, 7)}</span>
                      <span>•</span>
                      <span>{commit.author}</span>
                      <span>•</span>
                      <span>{formatDate(commit.date)}</span>
                    </div>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}

        {/* CI section */}
        {!loading && activeSection === 'ci' && (
          <div className="space-y-2">
            {ciLoading && <Skeleton lines={2} />}
            {!ciLoading && !ciStatus && (
              <div className="text-xs text-center py-6" style={{ color: 'var(--text2)' }}>
                <CheckCircle size={24} className="mx-auto mb-2 opacity-30" />
                <p>{t('git.noCI', 'No CI status available')}</p>
                <p className="opacity-50 mt-1">{t('git.noCIHint', 'Create a PR first to see CI checks')}</p>
              </div>
            )}
            {!ciLoading && ciStatus && (
              <>
                {/* CI Summary */}
                <div className="rounded-lg p-2.5" style={{ background: 'var(--bg3)' }}>
                  <div className="flex items-center gap-2 mb-2">
                    {ciStatus.state === 'passed' ? (
                      <CheckCircle size={14} style={{ color: 'var(--green)' }} />
                    ) : ciStatus.state === 'failed' ? (
                      <XCircle size={14} style={{ color: 'var(--red)' }} />
                    ) : (
                      <Clock size={14} style={{ color: 'var(--orange)' }} />
                    )}
                    <span className="font-medium text-xs" style={{ color: 'var(--text)' }}>
                      {ciStatus.message}
                    </span>
                  </div>
                  {ciStatus.pr_url && (
                    <a
                      href={ciStatus.pr_url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="text-xs hover:underline"
                      style={{ color: 'var(--accent)' }}
                    >
                      PR #{ciStatus.pr_number}
                    </a>
                  )}
                  <div className="flex gap-3 mt-2 text-xs" style={{ color: 'var(--text2)' }}>
                    <span style={{ color: 'var(--green)' }}>✓ {ciStatus.successful}</span>
                    <span style={{ color: 'var(--orange)' }}>⟳ {ciStatus.pending}</span>
                    <span style={{ color: 'var(--red)' }}>✗ {ciStatus.failed}</span>
                  </div>
                </div>

                {/* CI Checks list */}
                {ciStatus.checks.map((check, idx) => (
                  <div
                    key={idx}
                    className="flex items-center gap-2 px-2.5 py-2 rounded-lg"
                    style={{ background: 'var(--bg3)' }}
                  >
                    {check.conclusion === 'SUCCESS' ? (
                      <CheckCircle size={12} style={{ color: 'var(--green)' }} />
                    ) : check.conclusion === 'FAILURE' || check.conclusion === 'FAILED' ? (
                      <XCircle size={12} style={{ color: 'var(--red)' }} />
                    ) : (
                      <Clock size={12} style={{ color: 'var(--orange)' }} />
                    )}
                    <span className="flex-1 text-xs truncate" style={{ color: 'var(--text)' }}>
                      {check.name}
                    </span>
                    {check.details_url && (
                      <a
                        href={check.details_url}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="text-xs hover:underline"
                        style={{ color: 'var(--accent)', fontSize: '10px' }}
                      >
                        {t('git.details', 'Details')}
                      </a>
                    )}
                  </div>
                ))}

                {/* Refresh button */}
                <button
                  type="button"
                  aria-label={t('git.refreshCI', 'Refresh CI Status')}
                  onClick={loadCIStatus}
                  className="w-full flex items-center justify-center gap-1 py-2 rounded-lg text-xs transition-colors hover:opacity-80"
                  style={{ color: 'var(--text2)', border: '1px dashed var(--border)' }}
                >
                  <RefreshCw size={12} />
                  {t('git.refreshCI', 'Refresh CI Status')}
                </button>
              </>
            )}
          </div>
        )}

        {/* Reviews section */}
        {!loading && activeSection === 'reviews' && (
          <div className="space-y-2">
            {reviewsLoading && <Skeleton lines={2} />}
            {!reviewsLoading && reviews.length === 0 && (
              <div className="text-xs text-center py-6" style={{ color: 'var(--text2)' }}>
                <MessageSquare size={24} className="mx-auto mb-2 opacity-30" />
                <p>{t('git.noReviews', 'No review comments')}</p>
              </div>
            )}
            {!reviewsLoading && reviews.map((review) => (
              <div
                key={review.id}
                className="rounded-lg px-2.5 py-2"
                style={{ background: 'var(--bg3)' }}
              >
                <div className="flex items-start gap-2">
                  <MessageSquare size={12} className="shrink-0 mt-0.5" style={{ color: 'var(--text2)' }} />
                  <div className="flex-1 min-w-0">
                    <div className="flex items-center gap-2 mb-1">
                      <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>
                        {review.author}
                      </span>
                      {review.path && (
                        <span className="text-xs font-mono truncate" style={{ color: 'var(--text2)', fontSize: '10px' }}>
                          {review.path}{review.line ? `:${review.line}` : ''}
                        </span>
                      )}
                    </div>
                    <div className="text-xs" style={{ color: 'var(--text)' }}>
                      {review.body}
                    </div>
                    <div className="text-xs mt-1" style={{ color: 'var(--text2)', fontSize: '10px' }}>
                      {formatDate(review.created_at)}
                    </div>
                  </div>
                </div>
              </div>
            ))}

            {/* Refresh button */}
            {!reviewsLoading && (
              <button
                type="button"
                aria-label={t('git.refreshReviews', 'Refresh Reviews')}
                onClick={loadReviews}
                className="w-full flex items-center justify-center gap-1 py-2 rounded-lg text-xs transition-colors hover:opacity-80"
                style={{ color: 'var(--text2)', border: '1px dashed var(--border)' }}
              >
                <RefreshCw size={12} />
                {t('git.refreshReviews', 'Refresh Reviews')}
              </button>
            )}
          </div>
        )}
      </div>

      {/* PR Modal */}
      {showPRModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center" style={{ background: 'rgba(0,0,0,0.5)' }}>
          <div
            role="dialog"
            aria-modal="true"
            aria-labelledby="git-pr-title"
            className="rounded-lg p-4 w-96 max-w-[90vw]"
            style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }}
          >
            <div id="git-pr-title" className="text-sm font-medium mb-3" style={{ color: 'var(--text)' }}>
              {t('git.createPR', 'Create Pull Request')}
            </div>
            <div className="space-y-3">
              <div>
                <label className="text-xs mb-1 block" style={{ color: 'var(--text2)' }}>
                  {t('git.prTitle', 'Title')}
                </label>
                <input
                  type="text"
                  value={prTitle}
                  onChange={(e) => setPrTitle(e.target.value)}
                  placeholder={t('git.prTitlePlaceholder', 'PR title...')}
                  aria-label={t('git.prTitle', 'Title')}
                  className="w-full px-2 py-1.5 rounded text-xs"
                  style={{ background: 'var(--bg)', color: 'var(--text)', border: '1px solid var(--border)' }}
                />
              </div>
              <div>
                <label className="text-xs mb-1 block" style={{ color: 'var(--text2)' }}>
                  {t('git.prDescription', 'Description')}
                </label>
                <textarea
                  value={prBody}
                  onChange={(e) => setPrBody(e.target.value)}
                  placeholder={t('git.prDescriptionPlaceholder', 'Describe your changes...')}
                  aria-label={t('git.prDescription', 'Description')}
                  rows={4}
                  className="w-full px-2 py-1.5 rounded text-xs resize-none"
                  style={{ background: 'var(--bg)', color: 'var(--text)', border: '1px solid var(--border)' }}
                />
              </div>
            </div>
            <div className="flex justify-end gap-2 mt-4">
              <button
                type="button"
                onClick={() => { setShowPRModal(false); setPrTitle(''); setPrBody('') }}
                className="px-3 py-1.5 rounded text-xs transition-opacity hover:opacity-80"
                style={{ background: 'var(--bg)', color: 'var(--text2)' }}
              >
                {t('git.cancel', 'Cancel')}
              </button>
              <button
                type="button"
                onClick={handleCreatePR}
                disabled={creatingPR || !prTitle.trim()}
                className="px-3 py-1.5 rounded text-xs transition-opacity hover:opacity-80 disabled:opacity-40"
                style={{ background: 'var(--accent)', color: '#fff' }}
              >
                {creatingPR ? '...' : t('git.create', 'Create')}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

function formatDate(dateStr: string): string {
  try {
    const date = new Date(dateStr)
    const now = new Date()
    const diffMs = now.getTime() - date.getTime()
    const diffMins = Math.floor(diffMs / 60000)
    const diffHours = Math.floor(diffMs / 3600000)
    const diffDays = Math.floor(diffMs / 86400000)

    if (diffMins < 1) return 'just now'
    if (diffMins < 60) return `${diffMins}m ago`
    if (diffHours < 24) return `${diffHours}h ago`
    if (diffDays < 7) return `${diffDays}d ago`
    return date.toLocaleDateString()
  } catch {
    return dateStr
  }
}
