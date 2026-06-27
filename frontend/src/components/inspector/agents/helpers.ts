import { Bot, Clock, CheckCircle, XCircle } from 'lucide-react'
import type { TranslationKey } from '../../../i18n'
import type { RunArtifact } from './types'

export function statusStyle(status: string) {
  switch (status) {
    case 'completed': return { bg: 'var(--green)', icon: CheckCircle }
    case 'running': return { bg: 'var(--accent)', icon: Clock }
    case 'failed': return { bg: 'var(--red)', icon: XCircle }
    case 'stopped': return { bg: 'var(--orange)', icon: XCircle }
    default: return { bg: 'var(--text2)', icon: Bot }
  }
}

export function fmtDuration(ms: number): string {
  if (ms < 1000) return `${ms}ms`
  if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`
  return `${Math.floor(ms / 60000)}m ${Math.floor((ms % 60000) / 1000)}s`
}

export function allArtifactFiles(art: RunArtifact): string[] {
  return Array.from(new Set([
    ...(art.files_created || []),
    ...(art.files_modified || []),
    ...(art.files_deleted || []),
    ...(art.diff_files || []),
  ].filter(Boolean)))
}

export function reviewDiffPath(sessionId: string, threadId: string, file: string): string {
  const params = new URLSearchParams({
    session_id: sessionId,
    thread_id: threadId,
    file,
  })
  return `/review/diff?${params.toString()}`
}

export type ArtifactReviewAction = 'open_review' | 'discard' | 'manual_merge' | 'none'

export interface ArtifactReviewPresentation {
  action: ArtifactReviewAction
  statusKey: TranslationKey
  actionKey: TranslationKey
  color: string
  canOpenReview: boolean
  canApply: boolean
  canDiscard: boolean
  canMarkMerged: boolean
}

export function reviewResolutionLabelKey(action?: string): TranslationKey {
  switch (action) {
    case 'apply':
      return 'agents.reviewResolutionApplied'
    case 'discard':
      return 'agents.reviewResolutionDiscarded'
    case 'manual_merge':
      return 'agents.reviewResolutionManualMerged'
    default:
      return 'agents.reviewResolutionResolved'
  }
}

export function artifactReviewPresentation(art: RunArtifact): ArtifactReviewPresentation {
  switch (art.review_status) {
    case 'applied':
      return {
        action: 'none',
        statusKey: 'agents.reviewStatusApplied',
        actionKey: 'agents.openReview',
        color: 'var(--green)',
        canOpenReview: false,
        canApply: false,
        canDiscard: false,
        canMarkMerged: false,
      }
    case 'discarded':
      return {
        action: 'none',
        statusKey: 'agents.reviewStatusDiscarded',
        actionKey: 'agents.openReview',
        color: 'var(--text2)',
        canOpenReview: false,
        canApply: false,
        canDiscard: false,
        canMarkMerged: false,
      }
    case 'manual_merged':
      return {
        action: 'none',
        statusKey: 'agents.reviewStatusManualMerged',
        actionKey: 'agents.openReview',
        color: 'var(--green)',
        canOpenReview: false,
        canApply: false,
        canDiscard: false,
        canMarkMerged: false,
      }
  }
  const action = normalizeReviewAction(art)
  switch (action) {
    case 'open_review':
      return {
        action,
        statusKey: 'agents.reviewStatusReady',
        actionKey: 'agents.openReview',
        color: 'var(--accent)',
        canOpenReview: true,
        canApply: true,
        canDiscard: true,
        canMarkMerged: false,
      }
    case 'discard':
      return {
        action,
        statusKey: 'agents.reviewStatusDiscard',
        actionKey: 'agents.discardWorktree',
        color: 'var(--orange)',
        canOpenReview: true,
        canApply: false,
        canDiscard: true,
        canMarkMerged: false,
      }
    case 'manual_merge':
      return {
        action,
        statusKey: 'agents.reviewStatusManual',
        actionKey: 'agents.manualMerge',
        color: 'var(--orange)',
        canOpenReview: true,
        canApply: false,
        canDiscard: true,
        canMarkMerged: true,
      }
    default:
      return {
        action: 'none',
        statusKey: hasChangeSignal(art) ? 'agents.reviewStatusUnavailable' : 'agents.reviewStatusNone',
        actionKey: 'agents.openReview',
        color: 'var(--text2)',
        canOpenReview: false,
        canApply: false,
        canDiscard: false,
        canMarkMerged: false,
      }
  }
}

function normalizeReviewAction(art: RunArtifact): ArtifactReviewAction {
  const retained = hasRetainedWorktree(art)
  const reviewable = hasReviewableFiles(art)
  switch (art.review_action) {
    case 'open_review':
      if (retained && reviewable && art.status === 'completed') return 'open_review'
      if (retained && hasChangeSignal(art)) return 'manual_merge'
      if (retained) return 'discard'
      return 'none'
    case 'discard':
      return retained ? 'discard' : 'none'
    case 'manual_merge':
      if (retained && hasChangeSignal(art)) return 'manual_merge'
      if (retained) return 'discard'
      return 'none'
    case 'none':
      return 'none'
    default:
      if (retained && reviewable && art.status === 'completed') return 'open_review'
      if (retained && hasChangeSignal(art)) return 'manual_merge'
      if (retained) return 'discard'
      return 'none'
  }
}

function hasRetainedWorktree(art: RunArtifact): boolean {
  return !!art.worktree && art.worktree_retained !== false
}

function hasReviewableFiles(art: RunArtifact): boolean {
  return allArtifactFiles(art).length > 0
}

function hasChangeSignal(art: RunArtifact): boolean {
  return hasReviewableFiles(art) || art.diff_count > 0
}
