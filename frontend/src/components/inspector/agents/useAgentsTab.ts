import { useEffect } from 'react'
import { useAgentReview } from './useAgentReview'
import { useAgentsThreads } from './useAgentsThreads'

export function useAgentsTab() {
  const threads = useAgentsThreads()
  const { load, sid } = threads
  const review = useAgentReview({ sessionId: sid, onChanged: load })

  useEffect(() => {
    if (!sid) return
    load()
  }, [load, sid])

  return {
    threads: threads.threads,
    loading: threads.loading,
    expanded: threads.expanded,
    artifacts: threads.artifacts,
    cacheKey: threads.cacheKey,
    review: review.review,
    prMode: review.prMode,
    prTitle: review.prTitle,
    prBody: review.prBody,
    prUrl: review.prUrl,
    runAgent: threads.runAgent,
    abortAgent: threads.abortAgent,
    toggle: threads.toggle,
    openReview: review.openReview,
    selectFile: review.selectFile,
    applyAll: review.applyAll,
    discardAll: review.discardAll,
    createPR: review.createPR,
    closeReview: review.closeReview,
    setPrTitle: review.setPrTitle,
    setPrBody: review.setPrBody,
  }
}
