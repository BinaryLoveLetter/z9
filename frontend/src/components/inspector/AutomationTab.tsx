import { useState, useEffect, useCallback } from 'react'
import { Clock, Plus, Trash2, ToggleLeft, ToggleRight, AlertCircle } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation, type TranslationKey } from '../../i18n'
import { template } from '../../utils/template'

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

export const automationPresets = [
  { nameKey: 'automation.preset.weeklyCheck.name', cron: '0 9 * * 1', promptKey: 'automation.preset.weeklyCheck.prompt' },
  { nameKey: 'automation.preset.dailyHealth.name', cron: '0 9 * * *', promptKey: 'automation.preset.dailyHealth.prompt' },
  { nameKey: 'automation.preset.hourlyDeps.name', cron: '0 * * * *', promptKey: 'automation.preset.hourlyDeps.prompt' },
  { nameKey: 'automation.preset.weekdayBuild.name', cron: '0 8 * * 1-5', promptKey: 'automation.preset.weekdayBuild.prompt' },
] satisfies Array<{ nameKey: TranslationKey; cron: string; promptKey: TranslationKey }>

export default function AutomationTab() {
  const { t } = useTranslation()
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
    } catch (err) { console.warn('[AutomationTab] 加载自动化列表失败', err) } finally { setLoading(false) }
  }, [])

  useEffect(() => {
    const timer = setTimeout(load, 0)
    return () => clearTimeout(timer)
  }, [load])

  const add = async (preset?: { name: string; cron: string; prompt: string }) => {
    const a: Partial<Automation> = preset
      ? { name: preset.name, cron_expr: preset.cron, goal_prompt: preset.prompt, enabled: true, goal_budget: 100000 }
      : { name: t('automation.defaultName'), cron_expr: '0 9 * * *', goal_prompt: t('automation.defaultPrompt'), enabled: true, goal_budget: 100000 }
    try {
      await api.post('/automation', a)
      load()
    } catch (err) { console.warn('[AutomationTab] 添加自动化失败', err) }
  }

  const toggle = async (id: string, enabled: boolean) => {
    try {
      await api.put('/automation', { id, enabled })
      load()
    } catch (err) { console.warn('[AutomationTab] 切换自动化状态失败', err) }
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
    } catch (err) { console.warn('[AutomationTab] 保存自动化编辑失败', err) }
  }

  const remove = async (id: string) => {
    try {
      await api.delete('/automation?id=' + id)
      load()
    } catch (err) { console.warn('[AutomationTab] 删除自动化失败', err) }
  }

  const cronLabel = (expr: string): string => {
    if (expr === '0 9 * * 1') return t('automation.cron.weeklyMonday9')
    if (expr === '0 9 * * *') return t('automation.cron.daily9')
    if (expr === '0 * * * *') return t('automation.cron.hourly')
    if (expr === '0 8 * * 1-5') return t('automation.cron.weekday8')
    if (expr.startsWith('*/')) return template(t('automation.cron.everyMinutes'), { minutes: expr.slice(2) })
    return expr
  }

  return (
    <div className="p-2">
      <div className="flex items-center justify-between mb-2">
        <span className="text-xs font-medium" style={{ color: 'var(--text)' }}>
          <Clock size={12} className="inline mr-1" />{t('automation.title')}
        </span>
        <button type="button" onClick={() => add()} className="flex items-center gap-1 text-xs px-2 py-0.5 rounded"
          style={{ background: 'var(--accent)', color: '#fff' }}>
          <Plus size={10} />{t('automation.new')}
        </button>
      </div>

      {/* Presets */}
      <div className="mb-2">
        <div className="text-xs mb-1" style={{ color: 'var(--text2)' }}>{t('automation.quickTemplates')}</div>
        {automationPresets.map((p, i) => (
          <button type="button" key={i} onClick={() => add({ name: t(p.nameKey), cron: p.cron, prompt: t(p.promptKey) })}
            className="w-full text-left text-xs px-2 py-1 rounded mb-0.5 transition-colors hover:opacity-80"
            style={{ background: 'var(--bg)' }}>
            <Clock size={10} className="inline mr-1" style={{ color: 'var(--accent)' }} />
            <span style={{ color: 'var(--text)' }}>{t(p.nameKey)}</span>
            <span className="ml-1" style={{ color: 'var(--text2)' }}>({cronLabel(p.cron)})</span>
          </button>
        ))}
      </div>

      {/* List */}
      {items.length === 0 && !loading && (
        <div className="text-xs" style={{ color: 'var(--text2)' }}>{t('automation.empty')}</div>
      )}
      {items.map((a) => (
        <div key={a.id} className="rounded-lg p-2 mb-1.5" style={{ background: 'var(--bg3)' }}>
          <div className="flex items-center gap-2">
            <button
              type="button"
              aria-expanded={editing === a.id}
              onClick={() => startEdit(a)}
              className="flex-1 min-w-0 text-left bg-transparent border-none p-0"
              style={{ cursor: 'pointer' }}
            >
              <div className="text-xs font-medium truncate" style={{ color: a.enabled ? 'var(--text)' : 'var(--text2)' }}>
                {a.name}
              </div>
              <div className="text-xs flex items-center gap-2" style={{ color: 'var(--text2)' }}>
                <span>{cronLabel(a.cron_expr)}</span>
                {a.run_count > 0 && <span>{template(t('automation.runCount'), { count: String(a.run_count) })}</span>}
              </div>
            </button>
            <button
              type="button"
              aria-label={a.enabled ? t('automation.disable') : t('automation.enable')}
              aria-pressed={a.enabled}
              onClick={() => toggle(a.id, !a.enabled)}
              title={a.enabled ? t('automation.disable') : t('automation.enable')}
            >
              {a.enabled
                ? <ToggleRight size={16} style={{ color: 'var(--green)' }} />
                : <ToggleLeft size={16} style={{ color: 'var(--text2)' }} />
              }
            </button>
            <button type="button" aria-label={t('automation.delete')} onClick={() => remove(a.id)} style={{ color: 'var(--red)' }}>
              <Trash2 size={12} />
            </button>
          </div>
          {editing === a.id && (
            <div className="mt-1.5 space-y-1">
              <input aria-label={t('automation.namePlaceholder')} className="w-full text-xs px-2 py-1 rounded border" style={{ background: 'var(--bg)', color: 'var(--text)', borderColor: 'var(--border)' }}
                value={editName} onChange={(e) => setEditName(e.target.value)} placeholder={t('automation.namePlaceholder')} />
              <input aria-label={t('automation.cronPlaceholder')} className="w-full text-xs px-2 py-1 rounded border" style={{ background: 'var(--bg)', color: 'var(--text)', borderColor: 'var(--border)' }}
                value={editCron} onChange={(e) => setEditCron(e.target.value)} placeholder={t('automation.cronPlaceholder')} />
              <textarea aria-label={t('automation.promptPlaceholder')} className="w-full text-xs px-2 py-1 rounded border resize-none" rows={2} style={{ background: 'var(--bg)', color: 'var(--text)', borderColor: 'var(--border)' }}
                value={editPrompt} onChange={(e) => setEditPrompt(e.target.value)} placeholder={t('automation.promptPlaceholder')} />
              <div className="flex gap-1">
                <button type="button" onClick={saveEdit} className="text-xs px-2 py-0.5 rounded" style={{ background: 'var(--accent)', color: '#fff' }}>{t('automation.save')}</button>
                <button type="button" onClick={() => setEditing(null)} className="text-xs px-2 py-0.5 rounded" style={{ color: 'var(--text2)' }}>{t('automation.cancel')}</button>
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

