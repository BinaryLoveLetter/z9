import { memo } from 'react'
import { GitBranch, RotateCcw, CheckCircle2 } from 'lucide-react'
import type { SessionEvent } from './runDetailsData'
import type { Translate } from './runDetailsTypes'

// TransactionTimeline 展示 transaction 生命周期时间线（start/commit/rollback）。
// 数据来自 session_events 表中 type="transaction" 的持久化事件。
export const TransactionTimeline = memo(function TransactionTimeline({
  events,
  t,
}: {
  events: SessionEvent[]
  t: Translate
}) {
  if (events.length === 0) return null

  return (
    <div className="ui-card-muted rounded p-2 space-y-1.5">
      <div className="flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
        <GitBranch size={12} />
        <span style={{ fontSize: '11px', fontWeight: 500 }}>{t('changes.transactionTimeline', '事务生命周期')}</span>
        <span style={{ fontSize: '10px', color: 'var(--text2)' }}>({events.length})</span>
      </div>
      <div className="space-y-1">
        {events.map((evt) => {
          const data = (evt.data || {}) as Record<string, unknown>
          const operation = String(data.operation || '')
          const stashRef = String(data.stash_ref || '')
          const icon = transactionIcon(operation)
          const label = transactionLabel(operation, t)
          const tone = transactionTone(operation)
          return (
            <div
              key={evt.id || `${evt.position}-${operation}`}
              className="flex items-start gap-2 rounded px-1.5 py-1"
              style={{ background: 'var(--bg)' }}
            >
              <span className="shrink-0 mt-0.5" style={{ color: tone }}>{icon}</span>
              <div className="flex-1 min-w-0">
                <div style={{ fontSize: '10px', color: 'var(--text)' }}>{label}</div>
                {stashRef && (
                  <div className="font-mono truncate" style={{ fontSize: '9px', color: 'var(--text2)' }}>
                    {stashRef}
                  </div>
                )}
              </div>
            </div>
          )
        })}
      </div>
    </div>
  )
})

export function transactionIcon(operation: string) {
  if (operation === 'start') return <GitBranch size={10} />
  if (operation === 'commit') return <CheckCircle2 size={10} />
  if (operation === 'rollback') return <RotateCcw size={10} />
  return <GitBranch size={10} />
}

export function transactionLabel(operation: string, t: Translate): string {
  if (operation === 'start') return t('events.transactionStart', '事务已开始（stash checkpoint）')
  if (operation === 'commit') return t('events.transactionCommit', '事务已提交')
  if (operation === 'rollback') return t('events.transactionRollback', '事务已回滚')
  return operation
}

export function transactionTone(operation: string): string {
  if (operation === 'commit') return 'var(--green)'
  if (operation === 'rollback') return 'var(--orange)'
  return 'var(--accent)'
}
