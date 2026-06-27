import { useCallback, useState } from 'react'
import { api } from '../../../services/api'
import { useTranslation } from '../../../i18n'
import { appConfirm } from '../../common/AppDialog'
import { template } from '../../../utils/template'
import { allArtifactFiles, reviewDiffPath } from './helpers'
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

function toast(message: string) {
  try { document.dispatchEvent(new CustomEvent('alaric-toast', { detail: message })) } catch { /* ignore */ }
}

export function useAgentReview({ sessionId, onChanged }: UseAgentReviewOptions) {
  const { t } = useTranslation()
  const [review, setReview] = useState<ReviewState | null>(null)

  const openReview = useCallback(async (art: RunArtifact) => {
    setReview({ artifact: art, selectedFile: '', original: '', modified: '', loading: true })
    const firstFile = allArtifactFiles(art)[0]
    if (!firstFile) {
      setReview((prev) => prev ? { ...prev, loading: false } : null)
      return
    }
    try {
      const data = await api.get<ReviewDiffResponse>(reviewDiffPath(sessionId, art.thread_id, firstFile))
      setReview((prev) => prev ? {
        ...prev,
        selectedFile: firstFile,
        original: data.original || '',
        modified: data.modified || '',
        loading: false,
        previewable: data.previewable !== false,
        blockedReason: data.blocked_reason || '',
      } : null)
    } catch (err) {
      console.warn('[useAgentReview] 加载 diff 预览失败', err)
      setReview((prev) => prev ? { ...prev, loading: false, previewable: false, blockedReason: t('agents.diffPreviewLoadFailed') } : null)
    }
  }, [sessionId, t])

  const selectFile = useCallback(async (file: string) => {
    if (!review) return
    setReview({ ...review, selectedFile: file, loading: true })
    try {
      const data = await api.get<ReviewDiffResponse>(reviewDiffPath(sessionId, review.artifact.thread_id, file))
      setReview((prev) => prev ? {
        ...prev,
        selectedFile: file,
        original: data.original || '',
        modified: data.modified || '',
        loading: false,
        previewable: data.previewable !== false,
        blockedReason: data.blocked_reason || '',
      } : null)
    } catch (err) {
      console.warn('[useAgentReview] 切换文件 diff 预览失败', err)
      setReview((prev) => prev ? { ...prev, loading: false, previewable: false, blockedReason: t('agents.diffPreviewLoadFailed') } : null)
    }
  }, [review, sessionId, t])

  const applyAll = useCallback(async () => {
    if (!review) return
    if (!(await appConfirm(template(t('agents.applyConfirm'), { count: String(review.artifact.diff_count) }), t('agents.applyAll')))) return
    try {
      const resp = await api.post<{ applied?: number }>('/review/apply', { session_id: sessionId, thread_id: review.artifact.thread_id })
      const applied = resp.applied ?? review.artifact.diff_count
      toast(t('agents.applyDoneLocal', { count: applied }))
      setReview(null)
      onChanged()
    } catch (err) {
      console.warn('[useAgentReview] apply 失败', err)
      toast(t('agents.applyFailed'))
    }
  }, [onChanged, review, sessionId, t])

  const discardAll = useCallback(async () => {
    if (!review) return
    if (!(await appConfirm(t('agents.discardConfirm'), t('agents.discardAll')))) return
    try {
      await api.post('/review/discard', { session_id: sessionId, thread_id: review.artifact.thread_id })
      toast(t('agents.discardDoneLocal'))
      setReview(null)
      onChanged()
    } catch (err) {
      console.warn('[useAgentReview] discard 失败', err)
      toast(t('agents.discardFailed'))
    }
  }, [onChanged, review, sessionId, t])

  const markMerged = useCallback(async () => {
    if (!review) return
    if (!(await appConfirm(t('agents.markMergedConfirm'), t('agents.markMerged')))) return
    try {
      await api.post('/review/resolve', { session_id: sessionId, thread_id: review.artifact.thread_id, status: 'manual_merged' })
      toast(t('agents.markMergedDone'))
      setReview(null)
      onChanged()
    } catch (err) {
      console.warn('[useAgentReview] mark merged 失败', err)
      toast(t('agents.markMergedFailed'))
    }
  }, [onChanged, review, sessionId, t])

  const closeReview = useCallback(() => {
    setReview(null)
  }, [])

  return {
    review,
    openReview,
    selectFile,
    applyAll,
    discardAll,
    markMerged,
    closeReview,
  }
}
