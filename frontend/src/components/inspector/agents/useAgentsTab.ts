import { useCallback, useEffect, useRef, useState } from 'react'
import { api } from '../../../services/api'
import { useSessionStore } from '../../../store/sessionStore'
import { appConfirm, appPrompt } from '../../common/AppDialog'
import type { AgentThread, ReviewState, RunArtifact } from './types'

export function useAgentsTab() {
  const [threads, setThreads] = useState<AgentThread[]>([])
  const [loading, setLoading] = useState(false)
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [artifacts, setArtifacts] = useState<Map<string, RunArtifact>>(new Map())
  const [review, setReview] = useState<ReviewState | null>(null)
  const [prMode, setPrMode] = useState(false)
  const [prTitle, setPrTitle] = useState('')
  const [prBody, setPrBody] = useState('')
  const [prUrl, setPrUrl] = useState('')
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const mountedRef = useRef(true)

  useEffect(() => () => { mountedRef.current = false }, [])

  const load = useCallback(() => {
    if (!sid) return
    setLoading(true)
    api.get<{ threads?: AgentThread[] }>(`/agent/threads?session_id=${sid}`).then((data) => {
      if (data.threads) setThreads(data.threads)
    }).catch(() => {}).finally(() => setLoading(false))
  }, [sid])

  useEffect(() => {
    const timer = setTimeout(load, 0)
    return () => clearTimeout(timer)
  }, [load])

  const runAgent = useCallback(async () => {
    const task = await appPrompt('输入 Agent 任务描述:')
    if (!task) return
    try {
      const resp = await api.post<{ ok: boolean; session_id?: string }>('/agent/run', { session_id: sid || '', task, role: 'worker' })
      if (resp.session_id && !sid) {
        useSessionStore.setState({ currentSessionId: resp.session_id })
      }
      setTimeout(() => { if (mountedRef.current) load() }, 500)
    } catch {
      // ignore
    }
  }, [load, sid])

  const abortAgent = useCallback(async (threadId: string) => {
    try {
      await api.post('/agent/abort', { thread_id: threadId })
      load()
    } catch {
      // ignore
    }
  }, [load])

  const toggle = useCallback(async (thread: AgentThread) => {
    const id = thread.thread_id
    const isOpen = expanded.has(id)
    const next = new Set(expanded)
    if (isOpen) {
      next.delete(id)
      setExpanded(next)
      return
    }
    next.add(id)
    setExpanded(next)
    if (!artifacts.has(id)) {
      try {
        const data = await api.get<{ artifacts?: RunArtifact[] }>(`/agent/artifact?session_id=${sid}&thread_id=${id}`)
        if (data.artifacts && data.artifacts.length > 0) {
          setArtifacts((prev) => {
            const m = new Map(prev)
            m.set(id, data.artifacts![0])
            return m
          })
        }
      } catch {
        // ignore
      }
    }
  }, [artifacts, expanded, sid])

  const openReview = useCallback(async (art: RunArtifact) => {
    setReview({ artifact: art, selectedFile: '', original: '', modified: '', loading: true })
    const firstFile = art.files_modified?.[0] || art.diff_files?.[0]
    if (firstFile) {
      try {
        const data = await api.get<{ original: string; modified: string }>(
          `/review/diff?session_id=${sid}&thread_id=${art.thread_id}&file=${encodeURIComponent(firstFile)}`,
        )
        setReview((prev) => prev ? { ...prev, selectedFile: firstFile, original: data.original || '', modified: data.modified || '', loading: false } : null)
      } catch {
        setReview((prev) => prev ? { ...prev, loading: false } : null)
      }
    } else {
      setReview((prev) => prev ? { ...prev, loading: false } : null)
    }
  }, [sid])

  const selectFile = useCallback(async (file: string) => {
    if (!review) return
    setReview({ ...review, selectedFile: file, loading: true })
    try {
      const data = await api.get<{ original: string; modified: string }>(
        `/review/diff?session_id=${sid}&thread_id=${review.artifact.thread_id}&file=${encodeURIComponent(file)}`,
      )
      setReview((prev) => prev ? { ...prev, selectedFile: file, original: data.original || '', modified: data.modified || '', loading: false } : null)
    } catch {
      setReview((prev) => prev ? { ...prev, loading: false } : null)
    }
  }, [review, sid])

  const applyAll = useCallback(async () => {
    if (!review) return
    if (!(await appConfirm(`确认将 ${review.artifact.diff_count} 个文件的变更应用到工作区吗?`, '采纳全部'))) return
    try {
      await api.post('/review/apply', { session_id: sid, thread_id: review.artifact.thread_id })
      setPrTitle(review.artifact.agent_name + ': ' + (review.artifact.summary || '代码变更').slice(0, 80))
      setPrBody('## Summary\n' + (review.artifact.summary || '') + '\n\n## Changed Files\n' + (review.artifact.files_modified || review.artifact.diff_files || []).map((f: string) => '- ' + f).join('\n'))
      setPrMode(true)
      load()
    } catch {
      // ignore
    }
  }, [load, review, sid])

  const discardAll = useCallback(async () => {
    if (!review) return
    if (!(await appConfirm('确认放弃所有更改吗? 此操作不可撤销。', '放弃全部'))) return
    try {
      await api.post('/review/discard', { session_id: sid, thread_id: review.artifact.thread_id })
      setReview(null)
      load()
    } catch {
      // ignore
    }
  }, [load, review, sid])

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
    threads,
    loading,
    expanded,
    artifacts,
    review,
    prMode,
    prTitle,
    prBody,
    prUrl,
    load,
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
  }
}
