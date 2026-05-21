import AgentThreadCard from './AgentThreadCard'
import type { AgentThread, RunArtifact } from './types'

interface AgentThreadListProps {
  threads: AgentThread[]
  artifacts: Map<string, RunArtifact>
  expanded: Set<string>
  onToggle: (thread: AgentThread) => void
  onAbort: (thread: AgentThread) => void
  onOpenReview: (artifact: RunArtifact) => void
}

export default function AgentThreadList({
  threads,
  artifacts,
  expanded,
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
          artifact={artifacts.get(thread.thread_id)}
          isOpen={expanded.has(thread.thread_id)}
          onToggle={onToggle}
          onAbort={onAbort}
          onOpenReview={onOpenReview}
        />
      ))}
    </>
  )
}
