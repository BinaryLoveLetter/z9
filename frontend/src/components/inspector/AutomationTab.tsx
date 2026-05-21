import { useState, useEffect, useCallback } from 'react'
import { Clock, Plus, Trash2, ToggleLeft, ToggleRight, AlertCircle } from 'lucide-react'
import { api } from '../../services/api'

interface Automation {
  id: string
  name: string
  cron_expr: string
  goal_prompt: string
  goal_budget: number
  enabled: boolean
  last_run_at: string
  last_run_err: string
  run_count: number
}

const PRESETS = [
  { name: '每日代码健康检查', cron: '0 9 * * *', prompt: '检查项目代码质量：运行 go vet、检查测试覆盖率、查看最近的 git 变更是否有风险' },
  { name: '每小时依赖更新检查', cron: '0 * * * *', prompt: '检查项目依赖是否有更新，查看 go.mod 或 package.json 的变化' },
  { name: '工作日早间构建', cron: '0 8 * * 1-5', prompt: '执行完整构建 go build ./... && npm run build，如果失败则分析并修复' },
]

export default function AutomationTab() {
  const [items, setItems] = useState<Automation[]>([])
  const [loading, setLoading] = useState(false)
  const [editing, setEditing] = useState<string | null>(null)
  const [editName, setEditName] = useState('')
  const [editCron, setEditCron] = useState('')
  const [editPrompt, setEditPrompt] = useState('')

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const d = await api.get<{ automations?: Automation[] }>('/automations')
      if (d.automations) setItems(d.automations)
    } catch { /* */ } finally { setLoading(false) }
  }, [])

  useEffect(() => {
    const timer = setTimeout(load, 0)
    return () => clearTimeout(timer)
  }, [load])

  const add = async (preset?: { name: string; cron: string; prompt: string }) => {
    const a: Partial<Automation> = preset
      ? { name: preset.name, cron_expr: preset.cron, goal_prompt: preset.prompt, enabled: true, goal_budget: 100000 }
      : { name: '新自动化', cron_expr: '0 9 * * *', goal_prompt: '执行每日任务', enabled: true, goal_budget: 100000 }
    try {
      await api.post('/automation', a)
      load()
    } catch { /* */ }
  }

  const toggle = async (id: string, enabled: boolean) => {
    try {
      await api.put('/automation', { id, enabled })
      load()
    } catch { /* */ }
  }

  const startEdit = (a: Automation) => {
    setEditing(a.id); setEditName(a.name); setEditCron(a.cron_expr); setEditPrompt(a.goal_prompt)
  }
  const saveEdit = async () => {
    if (!editing) return
    const orig = items.find((i) => i.id === editing)
    try {
      await api.post('/automation', { id: editing, name: editName, cron_expr: editCron, goal_prompt: editPrompt, goal_budget: orig?.goal_budget || 100000, enabled: orig?.enabled ?? true })
      setEditing(null); load()
    } catch { /* */ }
  }

  const remove = async (id: string) => {
    try {
      await api.delete('/automation?id=' + id)
      load()
    } catch { /* */ }
  }

  const cronLabel = (expr: string): string => {
    if (expr === '0 9 * * *') return '每天 9:00'
    if (expr === '0 * * * *') return '每小时'
    if (expr === '0 8 * * 1-5') return '工作日 8:00'
    if (expr.startsWith('*/')) return `每 ${expr.slice(2)} 分钟`
    return expr
  }

  return (
    <div className="p-2">
      <div className="flex items-center justify-between mb-2">
        <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>
          <Clock size={12} className="inline mr-1" />自动化
        </span>
        <button onClick={() => add()} className="flex items-center gap-1 text-xs px-2 py-0.5 rounded"
          style={{ background: 'var(--accent)', color: '#fff' }}>
          <Plus size={10} />新建
        </button>
      </div>

      {/* Presets */}
      <div className="mb-2">
        <div className="text-xs mb-1" style={{ color: 'var(--text2)' }}>快速模板:</div>
        {PRESETS.map((p, i) => (
          <button key={i} onClick={() => add(p)}
            className="w-full text-left text-xs px-2 py-1 rounded mb-0.5 transition-colors hover:opacity-80"
            style={{ background: 'var(--bg)' }}>
            <Clock size={10} className="inline mr-1" style={{ color: 'var(--accent)' }} />
            <span style={{ color: 'var(--text)' }}>{p.name}</span>
            <span className="ml-1" style={{ color: 'var(--text2)' }}>({cronLabel(p.cron)})</span>
          </button>
        ))}
      </div>

      {/* List */}
      {items.length === 0 && !loading && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>暂无自动化任务</div>
      )}
      {items.map((a) => (
        <div key={a.id} className="rounded-lg p-2 mb-1.5" style={{ background: 'var(--bg3)' }}>
          <div className="flex items-center gap-2">
            <div className="flex-1 min-w-0" onClick={() => startEdit(a)} style={{ cursor: 'pointer' }}>
              <div className="text-xs font-medium truncate" style={{ color: a.enabled ? 'var(--text)' : 'var(--text2)' }}>
                {a.name}
              </div>
              <div className="text-xs flex items-center gap-2" style={{ color: 'var(--text2)' }}>
                <span>{cronLabel(a.cron_expr)}</span>
                {a.run_count > 0 && <span>已运行 {a.run_count} 次</span>}
              </div>
            </div>
            <button onClick={() => toggle(a.id, !a.enabled)} title={a.enabled ? '禁用' : '启用'}>
              {a.enabled
                ? <ToggleRight size={16} style={{ color: 'var(--green)' }} />
                : <ToggleLeft size={16} style={{ color: 'var(--text2)' }} />
              }
            </button>
            <button onClick={() => remove(a.id)} style={{ color: 'var(--red)' }}>
              <Trash2 size={12} />
            </button>
          </div>
          {editing === a.id && (
            <div className="mt-1.5 space-y-1">
              <input className="w-full text-xs px-2 py-1 rounded border" style={{ background: 'var(--bg)', color: 'var(--text)', borderColor: 'var(--border)' }}
                value={editName} onChange={(e) => setEditName(e.target.value)} placeholder="名称" />
              <input className="w-full text-xs px-2 py-1 rounded border" style={{ background: 'var(--bg)', color: 'var(--text)', borderColor: 'var(--border)' }}
                value={editCron} onChange={(e) => setEditCron(e.target.value)} placeholder="cron 表达式 (如 0 9 * * *)" />
              <textarea className="w-full text-xs px-2 py-1 rounded border resize-none" rows={2} style={{ background: 'var(--bg)', color: 'var(--text)', borderColor: 'var(--border)' }}
                value={editPrompt} onChange={(e) => setEditPrompt(e.target.value)} placeholder="任务描述" />
              <div className="flex gap-1">
                <button onClick={saveEdit} className="text-xs px-2 py-0.5 rounded" style={{ background: 'var(--accent)', color: '#fff' }}>保存</button>
                <button onClick={() => setEditing(null)} className="text-xs px-2 py-0.5 rounded" style={{ color: 'var(--text2)' }}>取消</button>
              </div>
            </div>
          )}
          {a.last_run_err && (
            <div className="text-xs mt-1 flex items-center gap-1" style={{ color: 'var(--red)' }}>
              <AlertCircle size={10} />{a.last_run_err}
            </div>
          )}
        </div>
      ))}
    </div>
  )
}
