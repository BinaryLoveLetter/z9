import { AlertTriangle, File, CheckCircle, XCircle } from 'lucide-react'
import { useTranslation } from '../../i18n'

interface FileConflict {
  file: string
  task_ids: string[]
  conflict_type: string
  severity: 'low' | 'medium' | 'high'
}

interface ConflictListProps {
  conflicts: FileConflict[]
  onResolve?: (strategy: 'skip' | 'serial' | 'manual') => void
}

export default function ConflictList({ conflicts, onResolve }: ConflictListProps) {
  const { t } = useTranslation()

  if (conflicts.length === 0) {
    return null
  }

  const getSeverityColor = (severity: string) => {
    switch (severity) {
      case 'high':
        return 'var(--red)'
      case 'medium':
        return 'var(--orange)'
      default:
        return 'var(--text2)'
    }
  }

  const getSeverityIcon = (severity: string) => {
    switch (severity) {
      case 'high':
        return <XCircle size={14} style={{ color: 'var(--red)' }} />
      case 'medium':
        return <AlertTriangle size={14} style={{ color: 'var(--orange)' }} />
      default:
        return <AlertTriangle size={14} style={{ color: 'var(--text2)' }} />
    }
  }

  return (
    <div className="rounded-lg overflow-hidden" style={{ background: 'var(--bg3)', border: '1px solid var(--orange)' }}>
      {/* Header */}
      <div className="flex items-center gap-2 px-3 py-2" style={{ background: 'rgba(255,165,0,0.1)' }}>
        <AlertTriangle size={14} style={{ color: 'var(--orange)' }} />
        <span className="text-sm font-medium" style={{ color: 'var(--orange)' }}>
          {t('parallel.conflicts', 'Conflicts Detected')}
        </span>
        <span className="text-xs" style={{ color: 'var(--text2)' }}>
          ({conflicts.length} {t('parallel.files', 'files')})
        </span>
      </div>

      {/* Conflict List */}
      <div className="px-3 py-2 space-y-2">
        {conflicts.map((conflict, index) => (
          <div
            key={index}
            className="flex items-start gap-2 p-2 rounded-md"
            style={{ background: 'var(--bg)' }}
          >
            {getSeverityIcon(conflict.severity)}
            <div className="flex-1 min-w-0">
              <div className="flex items-center gap-2">
                <File size={12} style={{ color: 'var(--text2)' }} />
                <span className="text-xs font-mono truncate" style={{ color: 'var(--text)' }}>
                  {conflict.file}
                </span>
              </div>
              <div className="mt-1 text-xs" style={{ color: 'var(--text2)' }}>
                {t('parallel.conflictType', 'Type')}: {conflict.conflict_type}
              </div>
              <div className="mt-1 flex flex-wrap gap-1">
                {conflict.task_ids.map((taskId) => (
                  <span
                    key={taskId}
                    className="px-1.5 py-0.5 rounded text-xs"
                    style={{ background: 'var(--bg3)', color: 'var(--text2)' }}
                  >
                    {taskId}
                  </span>
                ))}
              </div>
            </div>
            <span
              className="px-1.5 py-0.5 rounded text-xs"
              style={{ background: getSeverityColor(conflict.severity), color: '#fff' }}
            >
              {conflict.severity}
            </span>
          </div>
        ))}
      </div>

      {/* Resolution Buttons */}
      {onResolve && (
        <div className="flex gap-2 px-3 py-2" style={{ borderTop: '1px solid var(--border)' }}>
          <button
            type="button"
            onClick={() => onResolve('skip')}
            className="flex-1 flex items-center justify-center gap-1.5 px-3 py-2 rounded-md text-xs font-medium transition-opacity hover:opacity-80"
            style={{ background: 'var(--bg)', color: 'var(--text)' }}
          >
            <XCircle size={12} />
            {t('parallel.skipConflicts', 'Skip Conflicts')}
          </button>
          <button
            type="button"
            onClick={() => onResolve('serial')}
            className="flex-1 flex items-center justify-center gap-1.5 px-3 py-2 rounded-md text-xs font-medium transition-opacity hover:opacity-80"
            style={{ background: 'var(--accent)', color: '#fff' }}
          >
            <CheckCircle size={12} />
            {t('parallel.runSerial', 'Run Serially')}
          </button>
        </div>
      )}
    </div>
  )
}
