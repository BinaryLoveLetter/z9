import { useState, useEffect, useCallback, useRef } from 'react'
import { Bot, Clock, CheckCircle, XCircle, Play, Square, GitBranch, FileText, TestTube, Hash, Timer, Eye, Check, Trash2, GitPullRequest } from 'lucide-react'
import { api } from '../../services/api'
import { useSessionStore } from '../../store/sessionStore'
import { appPrompt, appConfirm } from '../common/AppDialog'
import Skeleton from '../common/Skeleton'

interface AgentThread {
  thread_id: string
  agent_name: string
  agent_role: string
  status: string
  summary?: string
  worktree?: string
}

interface RunArtifact {
  thread_id: string
  agent_name: string
  agent_role: string
  status: string
  diff_stat?: string
  diff_files?: string[]
  diff_count: number
  test_output?: string
  error_message?: string
  summary?: string
  files_modified?: string[]
  files_created?: string[]
  files_deleted?: string[]
  duration_ms: number
  tool_calls: number
  worktree?: string
}

interface ReviewState {
  artifact: RunArtifact
  selectedFile: string
  original: string
  modified: string
  loading: boolean
}

export default function AgentsTab() {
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

  const runAgent = async () => {
    const task = await appPrompt('输入 Agent 任务描述:')
    if (!task) return
    try {
      const resp = await api.post<{ ok: boolean; session_id?: string }>('/agent/run', { session_id: sid || '', task, role: 'worker' })
      if (resp.session_id && !sid) {
        useSessionStore.setState({ currentSessionId: resp.session_id })
      }
      setTimeout(() => { if (mountedRef.current) load() }, 500)
    } catch { /* ignore */ }
  }

  const abortAgent = async (threadId: string) => {
    try {
      await api.post('/agent/abort', { thread_id: threadId })
      load()
    } catch { /* ignore */ }
  }

  const toggle = async (thread: AgentThread) => {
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
      } catch { /* ignore */ }
    }
  }

  // Open review dialog for a worktree
  const openReview = async (art: RunArtifact) => {
    setReview({ artifact: art, selectedFile: '', original: '', modified: '', loading: true })
    // Load first file by default
    const firstFile = art.files_modified?.[0] || art.diff_files?.[0]
    if (firstFile) {
      try {
        const data = await api.get<{ original: string; modified: string }>(
          `/review/diff?session_id=${sid}&thread_id=${art.thread_id}&file=${encodeURIComponent(firstFile)}`)
        setReview((prev) => prev ? { ...prev, selectedFile: firstFile, original: data.original || '', modified: data.modified || '', loading: false } : null)
      } catch {
        setReview((prev) => prev ? { ...prev, loading: false } : null)
      }
    } else {
      setReview((prev) => prev ? { ...prev, loading: false } : null)
    }
  }

  const selectFile = async (file: string) => {
    if (!review) return
    setReview({ ...review, selectedFile: file, loading: true })
    try {
      const data = await api.get<{ original: string; modified: string }>(
        `/review/diff?session_id=${sid}&thread_id=${review.artifact.thread_id}&file=${encodeURIComponent(file)}`)
      setReview((prev) => prev ? { ...prev, selectedFile: file, original: data.original || '', modified: data.modified || '', loading: false } : null)
    } catch {
      setReview((prev) => prev ? { ...prev, loading: false } : null)
    }
  }

  const applyAll = async () => {
    if (!review) return
    if (!(await appConfirm(`确认将 ${review.artifact.diff_count} 个文件的变更应用到工作区？`, '采纳全部'))) return
    try {
      await api.post('/review/apply', { session_id: sid, thread_id: review.artifact.thread_id })
      // Auto-fill PR title from artifact
      setPrTitle(review.artifact.agent_name + ': ' + (review.artifact.summary || '代码变更').slice(0, 80))
      setPrBody('## Summary\n' + (review.artifact.summary || '') + '\n\n## Changed Files\n' + (review.artifact.files_modified || review.artifact.diff_files || []).map((f: string) => '- ' + f).join('\n'))
      setPrMode(true)
      load()
    } catch { /* ignore */ }
  }

  const discardAll = async () => {
    if (!review) return
    if (!(await appConfirm('确认放弃所有变更？此操作不可撤销。', '放弃全部'))) return
    try {
      await api.post('/review/discard', { session_id: sid, thread_id: review.artifact.thread_id })
      setReview(null)
      load()
    } catch { /* ignore */ }
  }

  const createPR = async () => {
    if (!prTitle) return
    try {
      const resp = await api.post<{ ok: boolean; url: string; automated: boolean; error?: string; warn?: string }>('/git/pr', { title: prTitle, body: prBody, commit: true, push: true })
      if (resp.ok) {
        setPrUrl(resp.url)
        if (resp.warn) {
          try { document.dispatchEvent(new CustomEvent("alaric-toast", { detail: resp.warn })) } catch { /* */ }
        }
        if (!resp.automated) {
          window.open(resp.url, '_blank')
        }
      }
    } catch (e) {
      setPrBody('## PR 创建失败\n' + ((e as Error).message || '未知错误') + '\n\n---\n' + prBody)
    }
  }

  const closeReview = () => {
    setReview(null)
    setPrMode(false)
    setPrUrl('')
  }

  const statusStyle = (status: string) => {
    switch (status) {
      case 'completed': return { bg: 'var(--green)', icon: CheckCircle }
      case 'running': return { bg: 'var(--accent)', icon: Clock }
      case 'failed': return { bg: 'var(--red)', icon: XCircle }
      case 'stopped': return { bg: 'var(--orange)', icon: XCircle }
      default: return { bg: 'var(--text2)', icon: Bot }
    }
  }

  const fmtDuration = (ms: number): string => {
    if (ms < 1000) return `${ms}ms`
    if (ms < 60000) return `${(ms / 1000).toFixed(1)}s`
    return `${Math.floor(ms / 60000)}m ${Math.floor((ms % 60000) / 1000)}s`
  }

  const allFiles = (art: RunArtifact): string[] => {
    return art.files_modified || art.diff_files || []
  }

  return (
    <div className="p-2">
      {/* Review modal */}
      {review && (
        <div className="fixed inset-0 z-50 flex items-center justify-center" style={{ background: 'rgba(0,0,0,0.5)' }}
          onClick={(e) => { if (e.target === e.currentTarget) closeReview() }}>
          <div className="rounded-lg shadow-2xl flex flex-col" style={{ width: '90vw', maxWidth: '900px', height: '80vh', background: 'var(--bg2)', border: '1px solid var(--border)' }}>
            {/* Header */}
            <div className="flex items-center justify-between p-3 border-b" style={{ borderColor: 'var(--border)' }}>
              <div className="flex items-center gap-2">
                <GitBranch size={14} style={{ color: 'var(--purple)' }} />
                <span className="text-sm font-medium" style={{ color: 'var(--text)' }}>
                  审查变更 — {review.artifact.agent_name}
                </span>
                <span className="text-xs" style={{ color: 'var(--text2)' }}>
                  {review.artifact.diff_count} 个文件
                </span>
              </div>
              <div className="flex items-center gap-2">
                <button onClick={applyAll} className="flex items-center gap-1 text-xs px-3 py-1.5 rounded transition-colors hover:opacity-80"
                  style={{ background: 'var(--green)', color: '#fff' }}>
                  <Check size={12} />采纳全部
                </button>
                <button onClick={discardAll} className="flex items-center gap-1 text-xs px-3 py-1.5 rounded transition-colors hover:opacity-80"
                  style={{ background: 'var(--red)', color: '#fff' }}>
                  <Trash2 size={12} />放弃全部
                </button>
                {prMode && !prUrl && (
                  <button onClick={createPR} className="flex items-center gap-1 text-xs px-3 py-1.5 rounded transition-colors hover:opacity-80"
                    style={{ background: 'var(--purple)', color: '#fff' }}>
                    <GitPullRequest size={12} />创建 PR
                  </button>
                )}
                {prUrl && (
                  <a href={prUrl} target="_blank" rel="noreferrer"
                    className="text-xs px-2 py-1.5 rounded" style={{ color: 'var(--accent)', textDecoration: 'underline' }}>
                    查看 PR →
                  </a>
                )}
                <button onClick={closeReview} className="text-xs px-2 py-1.5 rounded" style={{ color: 'var(--text2)' }}>✕</button>
              </div>
            </div>
            {/* PR creation form */}
            {prMode && !prUrl && (
              <div className="p-3 border-b space-y-2" style={{ borderColor: 'var(--border)', background: 'var(--bg)' }}>
                <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
                  <GitPullRequest size={12} style={{ color: 'var(--purple)' }} />创建 Pull Request
                </div>
                <input className="w-full text-xs px-2 py-1 rounded border" style={{ background: 'var(--bg2)', color: 'var(--text)', borderColor: 'var(--border)' }}
                  placeholder="PR 标题" value={prTitle} onChange={(e) => setPrTitle(e.target.value)} />
                <textarea className="w-full text-xs px-2 py-1 rounded border resize-none" rows={3}
                  style={{ background: 'var(--bg2)', color: 'var(--text)', borderColor: 'var(--border)' }}
                  placeholder="PR 描述" value={prBody} onChange={(e) => setPrBody(e.target.value)} />
              </div>
            )}
            {/* Body: file list + diff */}
            <div className="flex-1 flex overflow-hidden">
              {/* File list sidebar */}
              <div className="w-[200px] shrink-0 border-r overflow-y-auto" style={{ borderColor: 'var(--border)' }}>
                {allFiles(review.artifact).map((f) => (
                  <button key={f} onClick={() => selectFile(f)}
                    className="w-full text-left px-3 py-1.5 text-xs truncate transition-colors block"
                    style={{
                      color: review.selectedFile === f ? 'var(--accent)' : 'var(--text2)',
                      background: review.selectedFile === f ? 'var(--bg3)' : 'transparent',
                    }}>
                    <FileText size={10} className="inline mr-1" />{f}
                  </button>
                ))}
              </div>
              {/* Diff view */}
              <div className="flex-1 overflow-auto p-3">
                {review.loading ? (
                  <div className="text-xs" style={{ color: 'var(--text2)' }}>加载中...</div>
                ) : review.selectedFile ? (
                  <div className="space-y-3">
                    <div className="text-xs font-medium" style={{ color: 'var(--text)' }}>{review.selectedFile}</div>
                    {/* Side-by-side diff: original | modified */}
                    <div className="grid grid-cols-2 gap-2 text-xs" style={{ fontFamily: 'monospace' }}>
                      <div>
                        <div className="mb-1" style={{ color: 'var(--text2)' }}>原始</div>
                        <pre className="p-2 rounded overflow-x-auto" style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: '50vh', overflowY: 'auto', whiteSpace: 'pre-wrap', wordBreak: 'break-all' }}>
                          {review.original || '(空文件)'}
                        </pre>
                      </div>
                      <div>
                        <div className="mb-1" style={{ color: 'var(--text2)' }}>修改后</div>
                        <pre className="p-2 rounded overflow-x-auto" style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: '50vh', overflowY: 'auto', whiteSpace: 'pre-wrap', wordBreak: 'break-all' }}>
                          {review.modified || '(空文件)'}
                        </pre>
                      </div>
                    </div>
                  </div>
                ) : (
                  <div className="flex items-center justify-center h-full text-xs" style={{ color: 'var(--text2)' }}>
                    选择左侧文件查看变更
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Main content */}
      <div className="flex items-center justify-between mb-2">
        <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>Agent 线程</span>
        <button onClick={runAgent} className="flex items-center gap-1 text-xs px-2 py-0.5 rounded"
          style={{ background: 'var(--accent)', color: '#fff' }}>
          <Play size={10} />运行
        </button>
      </div>
      {loading && <Skeleton lines={2} />}
      {!loading && threads.length === 0 && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>暂无 Agent 线程</div>
      )}
      {threads.map((t) => {
        const s = statusStyle(t.status)
        const Icon = s.icon
        const isOpen = expanded.has(t.thread_id)
        const art = artifacts.get(t.thread_id)
        const hasChanges = art && (art.diff_count > 0)
        return (
          <div key={t.thread_id} className="rounded-lg mb-1.5 overflow-hidden" style={{ background: 'var(--bg3)' }}>
            <button onClick={() => toggle(t)}
              className="w-full flex items-center gap-2 p-2 text-left transition-colors hover:opacity-80">
              <Icon size={12} style={{ color: s.bg }} />
              <div className="flex-1 min-w-0">
                <div className="flex items-center gap-1.5">
                  <span className="text-xs font-medium truncate" style={{ color: 'var(--text)' }}>{t.agent_name}</span>
                  {art && <GitBranch size={10} style={{ color: 'var(--purple)' }} />}
                </div>
                <div className="text-xs" style={{ color: 'var(--text2)' }}>{t.agent_role} · {t.status}</div>
              </div>
              {t.status === 'running' && (
                <button onClick={(e) => { e.stopPropagation(); abortAgent(t.thread_id) }} className="p-1 rounded" style={{ color: 'var(--red)' }}>
                  <Square size={12} />
                </button>
              )}
            </button>
            {isOpen && (
              <div className="px-2 pb-2 space-y-1.5">
                {art ? (
                  <>
                    {/* Stats row */}
                    <div className="flex items-center gap-3 text-xs" style={{ color: 'var(--text2)' }}>
                      <span className="flex items-center gap-1"><Timer size={10} />{fmtDuration(art.duration_ms)}</span>
                      <span className="flex items-center gap-1"><Hash size={10} />{art.tool_calls} 次工具调用</span>
                      {art.diff_count > 0 && <span className="flex items-center gap-1" style={{ color: 'var(--accent)' }}><FileText size={10} />{art.diff_count} 文件</span>}
                      {art.test_output && <span className="flex items-center gap-1" style={{ color: 'var(--green)' }}><TestTube size={10} />测试</span>}
                    </div>

                    {/* Review button for worktree changes */}
                    {hasChanges && (
                      <button onClick={(e) => { e.stopPropagation(); openReview(art) }}
                        className="flex items-center gap-1.5 text-xs px-2 py-1 rounded w-full transition-colors hover:opacity-80"
                        style={{ background: 'var(--accent)', color: '#fff' }}>
                        <Eye size={11} />审查变更（{art.diff_count} 个文件）
                      </button>
                    )}

                    {/* Modified files */}
                    {art.files_modified && art.files_modified.length > 0 && (
                      <div className="text-xs" style={{ color: 'var(--text2)' }}>
                        <span style={{ color: 'var(--text)' }}>修改:</span>
                        {art.files_modified.map((f, i) => (
                          <code key={i} className="ml-1 px-1 rounded text-xs" style={{ background: 'var(--bg)' }}>{f}</code>
                        ))}
                      </div>
                    )}

                    {/* Diff stat */}
                    {art.diff_stat && (
                      <pre className="text-xs p-1.5 rounded overflow-x-auto" style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: '120px', overflowY: 'auto' }}>{art.diff_stat}</pre>
                    )}

                    {/* Test output */}
                    {art.test_output && (
                      <details>
                        <summary className="text-xs cursor-pointer" style={{ color: art.test_output.includes('FAIL') ? 'var(--red)' : 'var(--green)' }}>
                          <TestTube size={10} className="inline mr-1" />测试输出
                        </summary>
                        <pre className="text-xs mt-1 p-1.5 rounded overflow-x-auto" style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: '150px', overflowY: 'auto' }}>{art.test_output}</pre>
                      </details>
                    )}

                    {/* Error message */}
                    {art.error_message && (
                      <div className="text-xs p-1.5 rounded" style={{ background: 'rgba(248,81,73,0.1)', color: 'var(--red)', border: '1px solid var(--red)' }}>{art.error_message}</div>
                    )}

                    {/* Summary */}
                    {art.summary && (
                      <div className="text-xs" style={{ color: 'var(--text2)', maxHeight: '80px', overflowY: 'auto' }}>{art.summary.slice(0, 300)}{art.summary.length > 300 ? '...' : ''}</div>
                    )}
                  </>
                ) : (
                  <div className="text-xs" style={{ color: 'var(--text2)' }}>
                    {t.summary ? t.summary.slice(0, 150) + (t.summary.length > 150 ? '...' : '') : '加载中...'}
                  </div>
                )}
              </div>
            )}
          </div>
        )
      })}
    </div>
  )
}
