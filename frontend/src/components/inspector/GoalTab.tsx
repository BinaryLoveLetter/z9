import { useState, useEffect } from 'react'
import { CheckCircle, Circle, Clock } from 'lucide-react'
import { api } from '../../services/api'
import Skeleton from '../common/Skeleton'
import { useTranslation } from '../../i18n'

interface Goal {
  id: string
  title: string
  status: string
  steps_total: number
  steps_done: number
  created_at: string
}

export default function GoalTab() {
  const { t } = useTranslation()
  const [goals, setGoals] = useState<Goal[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    const timer = setTimeout(() => {
      setLoading(true)
      api.get<{ goals?: Goal[] }>('/status').then((data) => {
        if (data.goals) setGoals(data.goals)
      }).catch(() => {}).finally(() => setLoading(false))
    }, 0)
    return () => clearTimeout(timer)
  }, [])

  const statusIcon = (status: string) => {
    switch (status) {
      case 'complete': return <CheckCircle size={12} style={{ color: 'var(--green)' }} />
      case 'running': return <Clock size={12} style={{ color: 'var(--accent)' }} />
      case 'failed': return <Circle size={12} style={{ color: 'var(--red)' }} />
      default: return <Circle size={12} style={{ color: 'var(--text2)' }} />
    }
  }

  return (
    <div className="p-2">
      <div className="text-xs font-medium mb-2" style={{ color: 'var(--text)' }}>{t('goal.progress')}</div>
      {loading && <Skeleton lines={2} />}
      {!loading && goals.length === 0 && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>{t('goal.empty')}</div>
      )}
      {goals.map((g) => (
        <div key={g.id} className="rounded-lg p-2 mb-1.5" style={{ background: 'var(--bg3)' }}>
          <div className="flex items-center gap-1.5 mb-1">
            {statusIcon(g.status)}
            <span className="text-xs font-medium truncate" style={{ color: 'var(--text)' }}>{g.title}</span>
          </div>
          {g.steps_total > 0 && (
            <div className="flex items-center gap-2">
              <div className="flex-1 h-1 rounded-full overflow-hidden" style={{ background: 'var(--bg)' }}>
                <div className="h-full rounded-full transition-all" style={{
                  width: `${(g.steps_done / g.steps_total) * 100}%`,
                  background: 'var(--accent)',
                }} />
              </div>
              <span className="text-xs" style={{ color: 'var(--text2)' }}>{g.steps_done}/{g.steps_total}</span>
            </div>
          )}
        </div>
      ))}
    </div>
  )
}
