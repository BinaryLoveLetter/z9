import { useCallback, useState } from 'react'
import { api } from '../../../services/api'
import { appConfirm } from '../../common/AppDialog'
import type { ReviewState, RunArtifact } from './types'

interface UseAgentReviewOptions {
  sessionId: string
  onChanged: () => void
}

interface ReviewDiffResponse {
  original?: string
  modified?: string
  previewable?: boolean
  blocked_reason?: string
}

export function useAgentReview({ sessionId, onChanged }: UseAgentReviewOptions) {
  const [review, setReview] = useState<ReviewState | null>(null)
  const [prMode, setPrMode] = useState(false)
  const [prTitle, setPrTitle] = useState('')
  const [prBody, setPrBody] = useState('')
  const [prUrl, setPrUrl] = useState('')

  const openReview = useCallback(async (art: RunArtifact) => {
    setReview({ artifact: art, selectedFile: '', original: '', modified: '', loading: true })
    const firstFile = art.files_modified?.[0] || art.diff_files?.[0]
    if (!firstFile) {
      setReview((prev) => prev ? { ...prev, loading: false } : null)
      return
    }
    try {
      const data = await api.get<ReviewDiffResponse>(
        `/review/diff?session_id=${sessionId}&thread_id=${art.thread_id}&file=${encodeURIComponent(firstFile)}`,
      )
      setReview((prev) => prev ? {
        ...prev,
        selectedFile: firstFile,
        original: data.original || '',
        modified: data.modified || '',
        loading: false,
        previewable: data.previewable !== false,
        blockedReason: data.blocked_reason || '',
      } : null)
    } catch {
      setReview((prev) => prev ? { ...prev, loading: false, previewable: false, blockedReason: '变更预览加载失败' } : null)
    }
  }, [sessionId])

  const selectFile = useCallback(async (file: string) => {
    if (!review) return
    setReview({ ...review, selectedFile: file, loading: true })
    try {
      const data = await api.get<ReviewDiffResponse>(
        `/review/diff?session_id=${sessionId}&thread_id=${review.artifact.thread_id}&file=${encodeURIComponent(file)}`,
      )
      setReview((prev) => prev ? {
        ...prev,
        selectedFile: file,
        original: data.original || '',
        modified: data.modified || '',
        loading: false,
        previewable: data.previewable !== false,
        blockedReason: data.blocked_reason || '',
      } : null)
    } catch {
      setReview((prev) => prev ? { ...prev, loading: false, previewable: false, blockedReason: '变更预览加载失败' } : null)
    }
  }, [review, sessionId])

  const applyAll = useCallback(async () => {
    if (!review) return
    if (!(await appConfirm(`确认将 ${review.artifact.diff_count} 个文件的变更应用到工作区吗？二进制、大文件或敏感文件会被拒绝，需要本地处理。`, '采纳全部'))) return
    try {
      await api.post('/review/apply', { session_id: sessionId, thread_id: review.artifact.thread_id })
      setPrTitle(review.artifact.agent_name + ': ' + (review.artifact.summary || '代码变更').slice(0, 80))
      setPrBody('## Summary\n' + (review.artifact.summary || '') + '\n\n## Changed Files\n' + (review.artifact.files_modified || review.artifact.diff_files || []).map((f: string) => '- ' + f).join('\n'))
      setPrMode(true)
      onChanged()
    } catch {
      // ignore
    }
  }, [onChanged, review, sessionId])

  const discardAll = useCallback(async () => {
    if (!review) return
    if (!(await appConfirm('确认放弃所有更改吗? 此操作不可撤销。', '放弃全部'))) return
    try {
      await api.post('/review/discard', { session_id: sessionId, thread_id: review.artifact.thread_id })
      setReview(null)
      onChanged()
    } catch {
      // ignore
    }
  }, [onChanged, review, sessionId])

  const createPR = useCallback(async () => {
    if (!prTitle) return
    try {
      const resp = await api.post<{ ok: boolean; url: string; automated: boolean; error?: string; warn?: string }>('/git/pr', { title: prTitle, body: prBody, commit: true, push: true })
      if (resp.ok) {
        setPrUrl(resp.url)
        if (resp.warn) {
          try { document.dispatchEvent(new CustomEvent('alaric-toast', { detail: resp.warn })) } catch { /* ignore */ }
        }
        if (!resp.automated) {
          window.open(resp.url, '_blank')
        }
      }
    } catch (e) {
      setPrBody('## PR 创建失败\n' + ((e as Error).message || '未知错误') + '\n\n---\n' + prBody)
    }
  }, [prBody, prTitle])

  const closeReview = useCallback(() => {
    setReview(null)
    setPrMode(false)
    setPrUrl('')
  }, [])

  return {
    review,
    prMode,
    prTitle,
    prBody,
    prUrl,
    openReview,
    selectFile,
    applyAll,
    discardAll,
    createPR,
    closeReview,
    setPrTitle,
    setPrBody,
  }
}
