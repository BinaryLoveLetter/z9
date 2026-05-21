import { Bot, Clock, CheckCircle, XCircle } from 'lucide-react'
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
  return art.files_modified || art.diff_files || []
}
