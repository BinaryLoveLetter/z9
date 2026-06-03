import { useCallback, useEffect, useRef, useState } from 'react'
import { api } from '../../../services/api'
import { useSessionStore } from '../../../store/sessionStore'
import { useTranslation } from '../../../i18n'
import { appPrompt } from '../../common/AppDialog'
import type { AgentThread, RunArtifact } from './types'

export function useAgentsThreads() {
  const { t } = useTranslation()
  const [threads, setThreads] = useState<AgentThread[]>([])
  const [loading, setLoading] = useState(false)
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [artifacts, setArtifacts] = useState<Map<string, RunArtifact>>(new Map())
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const mountedRef = useRef(true)
  const cacheKey = useCallback((threadId: string, sessionId?: string) => `${sessionId || sid}::${threadId}`, [sid])

  useEffect(() => () => { mountedRef.current = false }, [])

  const load = useCallback(() => {
    if (!sid) return
    setLoading(true)
    api.get<{ threads?: AgentThread[] }>(`/agent/threads?session_id=${sid}`).then((data) => {
      if (data.threads) setThreads(data.threads)
    }).catch((err) => { console.warn('[useAgentsThreads] 加载线程列表失败', err) }).finally(() => setLoading(false))
  }, [sid])

  useEffect(() => {
    const timer = setTimeout(load, 0)
    return () => clearTimeout(timer)
  }, [load])

  const runAgent = useCallback(async () => {
    const task = await appPrompt(t('agents.inputTask'))
    if (!task) return
    try {
      const resp = await api.post<{ ok: boolean; session_id?: string }>('/agent/run', {
        session_id: sid || '',
        task,
        roles: ['worker'],
      })
      if (resp.session_id && !sid) {
        useSessionStore.getState().rememberCurrentSession(resp.session_id)
      }
      setTimeout(() => { if (mountedRef.current) load() }, 500)
    } catch (err) {
      console.warn('[useAgentsThreads] 发送 agent 消息失败', err)
    }
  }, [load, sid, t])

  const abortAgent = useCallback(async (thread: AgentThread) => {
    try {
      await api.post('/agent/abort', {
        thread_id: thread.id,
        session_id: thread.session_id || sid,
        agent_thread_id: thread.thread_id,
      })
      load()
    } catch (err) {
      console.warn('[useAgentsThreads] 中断 agent 失败', err)
    }
  }, [load, sid])

  const toggle = useCallback(async (thread: AgentThread) => {
    const id = thread.thread_id
    const key = cacheKey(id, thread.session_id)
    const isOpen = expanded.has(key)
    const next = new Set(expanded)
    if (isOpen) {
      next.delete(key)
      setExpanded(next)
      return
    }
    next.add(key)
    setExpanded(next)
    if (!artifacts.has(key)) {
      try {
        const data = await api.get<{ artifacts?: RunArtifact[] }>(`/agent/artifact?session_id=${sid}&thread_id=${id}`)
        if (data.artifacts && data.artifacts.length > 0) {
          setArtifacts((prev) => {
            const m = new Map(prev)
            m.set(key, data.artifacts![0])
            return m
          })
        }
      } catch {
        // ignore
      }
    }
  }, [artifacts, cacheKey, expanded, sid])

  return {
    threads,
    loading,
    expanded,
    artifacts,
    cacheKey,
    load,
    runAgent,
    abortAgent,
    toggle,
    sid,
  }
}
