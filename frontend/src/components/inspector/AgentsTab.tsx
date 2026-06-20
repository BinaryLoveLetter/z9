import { Play } from 'lucide-react'
import { useTranslation } from '../../i18n'
import Skeleton from '../common/Skeleton'
import AgentReviewModal from './agents/AgentReviewModal'
import AgentThreadList from './agents/AgentThreadList'
import GitHubPRWritePanel from './agents/GitHubPRWritePanel'
import GitHubReviewTasks from './agents/GitHubReviewTasks'
import { useAgentsTab } from './agents/useAgentsTab'
import { useGitHubReviewTasks } from './agents/useGitHubReviewTasks'

export default function AgentsTab() {
  const { t } = useTranslation()
  const githubReview = useGitHubReviewTasks()
  const {
    threads,
    loading,
    expanded,
    artifacts,
    cacheKey,
    review,
    prMode,
    prTitle,
    prBody,
    prUrl,
    runAgent,
    abortAgent,
    toggle,
    openReview,
    selectFile,
    applyAll,
    discardAll,
    createPR,
    closeReview,
    setPrTitle,
    setPrBody,
  } = useAgentsTab()

  return (
    <div className="p-2">
      {review && (
        <AgentReviewModal
          review={review}
          prMode={prMode}
          prTitle={prTitle}
          prBody={prBody}
          prUrl={prUrl}
          onClose={closeReview}
          onApplyAll={applyAll}
          onDiscardAll={discardAll}
          onCreatePR={createPR}
          onSelectFile={selectFile}
          onChangePrTitle={setPrTitle}
          onChangePrBody={setPrBody}
        />
      )}

      <GitHubReviewTasks
        state={githubReview.comments?.state}
        message={githubReview.comments?.message}
        prNumber={githubReview.comments?.pr_number}
        prUrl={githubReview.comments?.pr_url}
        tasks={githubReview.comments?.tasks || []}
        loading={githubReview.loading}
        error={githubReview.error}
        startingId={githubReview.startingId}
        running={githubReview.running}
        onRefresh={githubReview.load}
        onStart={githubReview.startTask}
      />

      <GitHubPRWritePanel tasks={githubReview.comments?.tasks || []} />

      <div className="flex items-center justify-between mb-2">
        <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>{t('agents.title')}</span>
        <button type="button" onClick={runAgent} className="flex items-center gap-1 text-xs px-2 py-0.5 rounded"
          style={{ background: 'var(--accent)', color: '#fff' }}>
          <Play size={10} />{t('agents.run')}
        </button>
      </div>
      {loading && <Skeleton lines={2} />}
      {!loading && threads.length === 0 && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>{t('agents.empty')}</div>
      )}
      <AgentThreadList
        threads={threads}
        artifacts={artifacts}
        expanded={expanded}
        cacheKey={cacheKey}
        onToggle={toggle}
        onAbort={abortAgent}
        onOpenReview={openReview}
      />
    </div>
  )
}
