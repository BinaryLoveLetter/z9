import AgentThreadCard from './AgentThreadCard'
import type { AgentThread, RunArtifact } from './types'

interface AgentThreadListProps {
  threads: AgentThread[]
  artifacts: Map<string, RunArtifact>
  expanded: Set<string>
  cacheKey: (threadId: string, sessionId?: string) => string
  onToggle: (thread: AgentThread) => void
  onAbort: (thread: AgentThread) => void
  onOpenReview: (artifact: RunArtifact) => void
}

export default function AgentThreadList({
  threads,
  artifacts,
  expanded,
  cacheKey,
  onToggle,
  onAbort,
  onOpenReview,
}: AgentThreadListProps) {
  return (
    <>
      {threads.map((thread) => (
        <AgentThreadCard
          key={thread.thread_id}
          thread={thread}
          artifact={artifacts.get(cacheKey(thread.thread_id, thread.session_id))}
          isOpen={expanded.has(cacheKey(thread.thread_id, thread.session_id))}
          onToggle={onToggle}
          onAbort={onAbort}
          onOpenReview={onOpenReview}
        />
      ))}
    </>
  )
}
