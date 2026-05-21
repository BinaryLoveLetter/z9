import { useState, useEffect } from 'react'
import { DollarSign, TrendingUp, BarChart3 } from 'lucide-react'
import { api } from '../../services/api'
import { useSessionStore } from '../../store/sessionStore'
import Skeleton from '../common/Skeleton'

interface CostData {
  session_cost: number; today_cost: number; month_cost: number
  by_model?: Record<string, number>
  by_session?: Array<{ title: string; cost: number }>
}

export default function CostTab() {
  const [data, setData] = useState<CostData | null>(null)
  const [loading, setLoading] = useState(false)
  const sid = useSessionStore((s) => s.currentSessionId) || ''

  useEffect(() => {
    const timer = setTimeout(() => {
      if (!sid) { setLoading(false); return }
      setLoading(true)
      api.get<CostData>(`/usage?session_id=${sid}`).then(setData).catch(() => {}).finally(() => setLoading(false))
    }, 0)
    return () => clearTimeout(timer)
  }, [sid])

  if (loading) return <div className="p-2"><Skeleton lines={4} /></div>
  if (!data) return <div className="p-4 text-xs text-center" style={{ color: 'var(--text2)' }}>暂无数据</div>

  const total = (data.month_cost ?? data.today_cost ?? data.session_cost) || 0
  const budget = 10

  return (
    <div className="p-2 space-y-3 text-xs">
      {/* Header */}
      <div className="flex items-center gap-1.5 font-medium" style={{ color: 'var(--text)' }}>
        <DollarSign size={13} style={{ color: 'var(--accent)' }} />
        成本分析
      </div>

      {/* Big numbers */}
      <div className="grid grid-cols-3 gap-2">
        <CostCard label="本次会话" value={data.session_cost} />
        <CostCard label="今日" value={data.today_cost} />
        <CostCard label="本月" value={data.month_cost} />
      </div>

      {/* Budget bar */}
      <div className="rounded-lg p-2.5" style={{ background: 'var(--bg3)' }}>
        <div className="flex items-center justify-between mb-1">
          <span style={{ color: 'var(--text)' }}>📊 本月趋势</span>
          <span style={{ color: 'var(--text2)' }}>${total.toFixed(2)} / ${budget.toFixed(0)} 预算</span>
        </div>
        <div className="h-2 rounded-full overflow-hidden" style={{ background: 'var(--bg)' }}>
          <div className="h-full rounded-full transition-all" style={{
            width: `${Math.min((total / budget) * 100, 100)}%`,
            background: total > budget * 0.8 ? 'var(--red)' : total > budget * 0.5 ? 'var(--orange)' : 'var(--accent)',
          }} />
        </div>
      </div>

      {/* By model */}
      {data.by_model && Object.keys(data.by_model).length > 0 && (
        <div>
          <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
            <BarChart3 size={12} />
            按模型
          </div>
          {Object.entries(data.by_model).map(([model, cost]) => (
            <div key={model} className="flex items-center justify-between py-1">
              <span style={{ color: 'var(--text2)' }}>{model}</span>
              <span className="font-mono" style={{ color: 'var(--text)' }}>${(cost as number).toFixed(4)}</span>
            </div>
          ))}
        </div>
      )}

      {/* Saving tip */}
      <div className="rounded-lg p-2 text-xs" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
        <TrendingUp size={10} className="inline mr-1" style={{ color: 'var(--green)' }} />
        使用 <code style={{ color: 'var(--accent)' }}>/compact</code> 压缩上下文可节省 ~30% token 费用
      </div>
    </div>
  )
}

function CostCard({ label, value }: { label: string; value: number | undefined }) {
  return (
    <div className="rounded p-2 text-center" style={{ background: 'var(--bg3)' }}>
      <div className="text-lg font-bold font-mono" style={{ color: 'var(--accent)' }}>
        ${typeof value === 'number' ? value.toFixed(4) : '—'}
      </div>
      <div style={{ color: 'var(--text2)', fontSize: '10px' }}>{label}</div>
    </div>
  )
}
