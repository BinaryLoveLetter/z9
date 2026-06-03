import { useCallback, useState } from 'react'
import { api } from '../../../services/api'
import { useTranslation } from '../../../i18n'
import { appConfirm } from '../../common/AppDialog'
import { template } from '../../../utils/template'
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
  const { t } = useTranslation()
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
    } catch (err) {
      console.warn('[useAgentReview] 加载 diff 预览失败', err)
      setReview((prev) => prev ? { ...prev, loading: false, previewable: false, blockedReason: t('agents.diffPreviewLoadFailed') } : null)
    }
  }, [sessionId, t])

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
    } catch (err) {
      console.warn('[useAgentReview] 切换文件 diff 预览失败', err)
      setReview((prev) => prev ? { ...prev, loading: false, previewable: false, blockedReason: t('agents.diffPreviewLoadFailed') } : null)
    }
  }, [review, sessionId, t])

  const applyAll = useCallback(async () => {
    if (!review) return
    if (!(await appConfirm(template(t('agents.applyConfirm'), { count: String(review.artifact.diff_count) }), t('agents.applyAll')))) return
    try {
      await api.post('/review/apply', { session_id: sessionId, thread_id: review.artifact.thread_id })
      setPrTitle(review.artifact.agent_name + ': ' + (review.artifact.summary || t('agents.defaultCodeChange')).slice(0, 80))
      setPrBody('## Summary\n' + (review.artifact.summary || '') + '\n\n## Changed Files\n' + (review.artifact.files_modified || review.artifact.diff_files || []).map((f: string) => '- ' + f).join('\n'))
      setPrMode(true)
      onChanged()
    } catch (err) {
      console.warn('[useAgentReview] apply 失败', err)
    }
  }, [onChanged, review, sessionId, t])

  const discardAll = useCallback(async () => {
    if (!review) return
    if (!(await appConfirm(t('agents.discardConfirm'), t('agents.discardAll')))) return
    try {
      await api.post('/review/discard', { session_id: sessionId, thread_id: review.artifact.thread_id })
      setReview(null)
      onChanged()
    } catch (err) {
      console.warn('[useAgentReview] discard 失败', err)
    }
  }, [onChanged, review, sessionId, t])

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
          window.open(resp.url, '_blank', 'noopener,noreferrer')
        }
      }
    } catch (e) {
      setPrBody(`## ${t('agents.prCreateFailed')}\n` + ((e as Error).message || t('agents.unknownError')) + '\n\n---\n' + prBody)
    }
  }, [prBody, prTitle, t])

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

