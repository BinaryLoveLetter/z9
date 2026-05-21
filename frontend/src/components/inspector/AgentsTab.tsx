import { Play } from 'lucide-react'
import Skeleton from '../common/Skeleton'
import AgentReviewModal from './agents/AgentReviewModal'
import AgentThreadList from './agents/AgentThreadList'
import { useAgentsTab } from './agents/useAgentsTab'

export default function AgentsTab() {
  const {
    threads,
    loading,
    expanded,
    artifacts,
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

      <div className="flex items-center justify-between mb-2">
        <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>Agent 绾跨▼</span>
        <button onClick={runAgent} className="flex items-center gap-1 text-xs px-2 py-0.5 rounded"
          style={{ background: 'var(--accent)', color: '#fff' }}>
          <Play size={10} />杩愯
        </button>
      </div>
      {loading && <Skeleton lines={2} />}
      {!loading && threads.length === 0 && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>鏆傛棤 Agent 绾跨▼</div>
      )}
      <AgentThreadList
        threads={threads}
        artifacts={artifacts}
        expanded={expanded}
        onToggle={toggle}
        onAbort={abortAgent}
        onOpenReview={openReview}
      />
    </div>
  )
}
