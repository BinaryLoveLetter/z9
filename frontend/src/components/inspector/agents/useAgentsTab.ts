import { useCallback, useEffect, useRef, useState } from 'react'
import { api } from '../../../services/api'
import { useSessionStore } from '../../../store/sessionStore'
import { appPrompt } from '../../common/AppDialog'
import type { AgentThread, RunArtifact } from './types'
import { useAgentReview } from './useAgentReview'

export function useAgentsTab() {
  const [threads, setThreads] = useState<AgentThread[]>([])
  const [loading, setLoading] = useState(false)
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [artifacts, setArtifacts] = useState<Map<string, RunArtifact>>(new Map())
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const mountedRef = useRef(true)
  const {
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
  } = useAgentReview({ sessionId: sid, onChanged: () => load() })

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
