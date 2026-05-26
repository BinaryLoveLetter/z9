import { useCallback, useMemo, useState } from 'react'
import { api } from '../../../services/api'
import { useTranslation } from '../../../i18n'
import { appConfirm } from '../../common/AppDialog'
import type { GitHubReviewTask } from './useGitHubReviewTasks'

export type GitHubPRWriteMode = 'update' | 'comment'

export interface GitHubPRWritePreview {
  kind: string
  owner_repo?: string
  pr_number?: number
  pr_url?: string
  title?: string
  body: string
  comment_id?: string
  source?: string
  target?: string
  confirm_hint?: string
}

interface GitHubPRWriteResponse {
  ok?: boolean
  dry_run?: boolean
  remote_write?: boolean
  preview?: GitHubPRWritePreview
  result?: {
    ok?: boolean
    kind?: string
    url?: string
    preview?: GitHubPRWritePreview
  }
}

function isNumericID(id: string) {
  return /^[0-9]+$/.test(id)
}

function toast(message: string) {
  try {
    document.dispatchEvent(new CustomEvent('alaric-toast', { detail: message }))
  } catch {
    // ignore
  }
}

export function useGitHubPRWriteApproval(tasks: GitHubReviewTask[]) {
  const { t } = useTranslation()
  const [mode, setMode] = useState<GitHubPRWriteMode>('update')
  const [title, setTitle] = useState('')
  const [body, setBody] = useState('')
  const [commentBody, setCommentBody] = useState('')
  const [commentID, setCommentID] = useState('')
  const [preview, setPreview] = useState<GitHubPRWritePreview | null>(null)
  const [previewKey, setPreviewKey] = useState('')
  const [resultURL, setResultURL] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const reviewReplyTargets = useMemo(() => {
    return tasks
      .filter((task) => task.source === 'review_comment' && isNumericID(task.id || ''))
      .map((task) => {
        const location = task.path ? `${task.path}${task.line ? `:${task.line}` : ''}` : t('agents.inlineComment')
        return {
          id: task.id,
          label: `${location}${task.author ? ` @${task.author}` : ''}`,
        }
      })
  }, [tasks, t])

  const currentKey = useMemo(() => {
    if (mode === 'update') {
      return JSON.stringify({ mode, title: title.trim(), body: body.trim() })
    }
    return JSON.stringify({ mode, body: commentBody.trim(), comment_id: commentID })
  }, [body, commentBody, commentID, mode, title])

  const clearPreview = useCallback(() => {
    setPreview(null)
    setPreviewKey('')
    setResultURL('')
  }, [])

  const updateMode = useCallback((next: GitHubPRWriteMode) => {
    setMode(next)
    clearPreview()
    setError('')
  }, [clearPreview])

  const updateTitle = useCallback((value: string) => {
    setTitle(value)
    clearPreview()
  }, [clearPreview])

  const updateBody = useCallback((value: string) => {
    setBody(value)
    clearPreview()
  }, [clearPreview])

  const updateCommentBody = useCallback((value: string) => {
    setCommentBody(value)
    clearPreview()
  }, [clearPreview])

  const updateCommentID = useCallback((value: string) => {
    setCommentID(value)
    clearPreview()
  }, [clearPreview])

  const previewWrite = useCallback(async () => {
    setError('')
    setResultURL('')
    if (mode === 'update' && !title.trim()) {
      setError(t('agents.fillPrTitle'))
      return null
    }
    if (mode === 'update' && !body.trim()) {
      setError(t('agents.fillPrBody'))
      return null
    }
    if (mode === 'comment' && !commentBody.trim()) {
      setError(t('agents.fillCommentBody'))
      return null
    }
    setLoading(true)
    try {
      const resp = mode === 'update'
        ? await api.post<GitHubPRWriteResponse>('/github/pr/update', {
            title,
            body,
            dry_run: true,
          })
        : await api.post<GitHubPRWriteResponse>('/github/pr/comment', {
            body: commentBody,
            comment_id: commentID,
            source: commentID ? 'review_comment' : '',
            dry_run: true,
          })
      const next = resp.preview || null
      setPreview(next)
      setPreviewKey(currentKey)
      return next
    } catch (err) {
      setError(err instanceof Error ? err.message : t('agents.previewFailed'))
      return null
    } finally {
      setLoading(false)
    }
  }, [body, commentBody, commentID, currentKey, mode, title, t])

  const confirmWrite = useCallback(async () => {
    setError('')
    let approvedPreview = preview
    if (!approvedPreview || previewKey !== currentKey) {
      approvedPreview = await previewWrite()
      if (!approvedPreview) return
    }
    const target = approvedPreview.target || (mode === 'update' ? t('agents.writeTargetCurrentPR') : t('agents.writeTargetComment'))
    const action = mode === 'update' ? t('agents.writeActionUpdate') : t('agents.writeActionComment')
    const confirmed = await appConfirm(template(t('agents.writeConfirmMessage'), { target, action }), t('agents.confirmGitHubWrite'))
    if (!confirmed) return
    setLoading(true)
    try {
      const resp = mode === 'update'
        ? await api.post<GitHubPRWriteResponse>('/github/pr/update', {
            title,
            body,
            confirm: true,
          })
        : await api.post<GitHubPRWriteResponse>('/github/pr/comment', {
            body: commentBody,
            comment_id: commentID,
            source: commentID ? 'review_comment' : '',
            confirm: true,
          })
      const writtenPreview = resp.result?.preview || approvedPreview
      setPreview(writtenPreview)
      setPreviewKey(currentKey)
      setResultURL(resp.result?.url || writtenPreview.pr_url || '')
      toast(t('agents.writeDone'))
    } catch (err) {
      setError(err instanceof Error ? err.message : t('agents.writeFailed'))
    } finally {
      setLoading(false)
    }
  }, [body, commentBody, commentID, currentKey, mode, preview, previewKey, previewWrite, title, t])

  return {
    mode,
    title,
    body,
    commentBody,
    commentID,
    preview,
    resultURL,
    loading,
    error,
    reviewReplyTargets,
    previewStale: !!preview && previewKey !== currentKey,
    setMode: updateMode,
    setTitle: updateTitle,
    setBody: updateBody,
    setCommentBody: updateCommentBody,
    setCommentID: updateCommentID,
    previewWrite,
    confirmWrite,
  }
}

function template(value: string, replacements: Record<string, string>) {
  return Object.entries(replacements).reduce((text, [key, replacement]) => text.replace(`{${key}}`, replacement), value)
}
