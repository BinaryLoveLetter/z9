import { GitBranch, FileText, Check, Trash2, GitPullRequest, AlertTriangle } from 'lucide-react'
import { allArtifactFiles } from './helpers'
import type { ReviewState } from './types'

interface AgentReviewModalProps {
  review: ReviewState
  prMode: boolean
  prTitle: string
  prBody: string
  prUrl: string
  onClose: () => void
  onApplyAll: () => void
  onDiscardAll: () => void
  onCreatePR: () => void
  onSelectFile: (file: string) => void
  onChangePrTitle: (value: string) => void
  onChangePrBody: (value: string) => void
}

export default function AgentReviewModal({
  review,
  prMode,
  prTitle,
  prBody,
  prUrl,
  onClose,
  onApplyAll,
  onDiscardAll,
  onCreatePR,
  onSelectFile,
  onChangePrTitle,
  onChangePrBody,
}: AgentReviewModalProps) {
  const worktree = review.artifact.worktree

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center"
      style={{ background: 'rgba(0,0,0,0.5)' }}
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose()
      }}
    >
      <div
        className="rounded-lg shadow-2xl flex flex-col"
        style={{ width: '90vw', maxWidth: '900px', height: '80vh', background: 'var(--bg2)', border: '1px solid var(--border)' }}
      >
        <div className="flex items-center justify-between p-3 border-b" style={{ borderColor: 'var(--border)' }}>
          <div className="flex items-center gap-2">
            <GitBranch size={14} style={{ color: 'var(--purple)' }} />
            <span className="text-sm font-medium" style={{ color: 'var(--text)' }}>
              审查变更 - {review.artifact.agent_name}
            </span>
            <span className="text-xs" style={{ color: 'var(--text2)' }}>
              {review.artifact.diff_count} 个文件
            </span>
          </div>
          <div className="flex items-center gap-2">
            <button
              onClick={onApplyAll}
              className="flex items-center gap-1 text-xs px-3 py-1.5 rounded transition-colors hover:opacity-80"
              style={{ background: 'var(--green)', color: '#fff' }}
            >
              <Check size={12} />
              采纳全部
            </button>
            <button
              onClick={onDiscardAll}
              className="flex items-center gap-1 text-xs px-3 py-1.5 rounded transition-colors hover:opacity-80"
              style={{ background: 'var(--red)', color: '#fff' }}
            >
              <Trash2 size={12} />
              放弃全部
            </button>
            {prMode && !prUrl && (
              <button
                onClick={onCreatePR}
                className="flex items-center gap-1 text-xs px-3 py-1.5 rounded transition-colors hover:opacity-80"
                style={{ background: 'var(--purple)', color: '#fff' }}
              >
                <GitPullRequest size={12} />
                创建 PR
              </button>
            )}
            {prUrl && (
              <a
                href={prUrl}
                target="_blank"
                rel="noreferrer"
                className="text-xs px-2 py-1.5 rounded"
                style={{ color: 'var(--accent)', textDecoration: 'underline' }}
              >
                查看 PR
              </a>
            )}
            <button onClick={onClose} className="text-xs px-2 py-1.5 rounded" style={{ color: 'var(--text2)' }}>
              关闭
            </button>
          </div>
        </div>

        <div className="px-3 py-2 border-b text-xs" style={{ borderColor: 'var(--border)', color: 'var(--text2)' }}>
          <span style={{ color: 'var(--text)' }}>工作树</span>
          <code className="ml-1 px-1 rounded" style={{ background: 'var(--bg)' }}>
            {worktree || '未提供'}
          </code>
        </div>

        {prMode && !prUrl && (
          <div className="p-3 border-b space-y-2" style={{ borderColor: 'var(--border)', background: 'var(--bg)' }}>
            <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
              <GitPullRequest size={12} style={{ color: 'var(--purple)' }} />
              创建 Pull Request
            </div>
            <input
              className="w-full text-xs px-2 py-1 rounded border"
              style={{ background: 'var(--bg2)', color: 'var(--text)', borderColor: 'var(--border)' }}
              placeholder="PR 标题"
              value={prTitle}
              onChange={(e) => onChangePrTitle(e.target.value)}
            />
            <textarea
              className="w-full text-xs px-2 py-1 rounded border resize-none"
              rows={3}
              style={{ background: 'var(--bg2)', color: 'var(--text)', borderColor: 'var(--border)' }}
              placeholder="PR 描述"
              value={prBody}
              onChange={(e) => onChangePrBody(e.target.value)}
            />
          </div>
        )}

        <div className="flex-1 flex overflow-hidden">
          <div className="w-[200px] shrink-0 border-r overflow-y-auto" style={{ borderColor: 'var(--border)' }}>
            {allArtifactFiles(review.artifact).map((f) => (
              <button
                key={f}
                onClick={() => onSelectFile(f)}
                className="w-full text-left px-3 py-1.5 text-xs truncate transition-colors block"
                style={{
                  color: review.selectedFile === f ? 'var(--accent)' : 'var(--text2)',
                  background: review.selectedFile === f ? 'var(--bg3)' : 'transparent',
                }}
              >
                <FileText size={10} className="inline mr-1" />
                {f}
              </button>
            ))}
          </div>

          <div className="flex-1 overflow-auto p-3">
            {review.loading ? (
              <div className="text-xs" style={{ color: 'var(--text2)' }}>
                加载中...
              </div>
            ) : review.selectedFile ? (
              <div className="space-y-3">
                <div className="text-xs font-medium" style={{ color: 'var(--text)' }}>
                  {review.selectedFile}
                </div>
                {review.previewable === false ? (
                  <div
                    className="flex items-start gap-2 rounded p-3 text-xs"
                    style={{ background: 'var(--bg)', color: 'var(--text2)', border: '1px solid var(--border)' }}
                  >
                    <AlertTriangle size={14} style={{ color: 'var(--orange)' }} />
                    <div>
                      <div className="font-medium mb-1" style={{ color: 'var(--text)' }}>
                        该文件不能在 Agent Review 中按文本预览或采纳
                      </div>
                      <div>{review.blockedReason || '文件可能是二进制、大文件或包含敏感内容，请在本地工具中处理。'}</div>
                    </div>
                  </div>
                ) : (
                  <div className="grid grid-cols-2 gap-2 text-xs" style={{ fontFamily: 'monospace' }}>
                    <div>
                      <div className="mb-1" style={{ color: 'var(--text2)' }}>
                        原始
                      </div>
                      <pre className="p-2 rounded overflow-x-auto" style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: '50vh', overflowY: 'auto', whiteSpace: 'pre-wrap', wordBreak: 'break-all' }}>
                        {review.original || '(空文件)'}
                      </pre>
                    </div>
                    <div>
                      <div className="mb-1" style={{ color: 'var(--text2)' }}>
                        修改后
                      </div>
                      <pre className="p-2 rounded overflow-x-auto" style={{ background: 'var(--bg)', color: 'var(--text2)', maxHeight: '50vh', overflowY: 'auto', whiteSpace: 'pre-wrap', wordBreak: 'break-all' }}>
                        {review.modified || '(空文件)'}
                      </pre>
                    </div>
                  </div>
                )}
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
  )
}
