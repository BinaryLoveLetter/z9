import { useState, useEffect } from 'react'
import { AlertTriangle, Check, Save, Shield, Sparkles } from 'lucide-react'
import { api } from '../../services/api'
import { useTranslation, type TranslationKey } from '../../i18n'
import { template } from '../../utils/template'

interface EnvProfile {
  id: string
  name: string
  sandbox_level: string
  is_active?: boolean
  commands?: EnvCommand[]
}

interface EnvCommand {
  category: string
  label: string
  command: string
  working_dir?: string
  source?: string
  confidence?: string
}

interface InferredProfile {
  working_dir_name: string
  project_types?: string[]
  package_managers?: string[]
  commands?: EnvCommand[]
  missing_categories?: string[]
  warnings?: string[]
}

const categoryLabelKeys: Record<string, TranslationKey> = {
  install: 'environment.category.install',
  start: 'environment.category.start',
  test: 'environment.category.test',
  build: 'environment.category.build',
  lint: 'environment.category.lint',
  release: 'environment.category.release',
}

export default function EnvironmentTab() {
  const { t } = useTranslation()
  const [profiles, setProfiles] = useState<EnvProfile[]>([])
  const [activeId, setActiveId] = useState('')
  const [inferred, setInferred] = useState<InferredProfile | null>(null)
  const [loaded, setLoaded] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState('')

  const loadProfiles = async () => {
    const data = await api.get<{ profiles?: EnvProfile[] }>('/environment/profiles')
    return data.profiles || []
  }

  useEffect(() => {
    let cancelled = false
    const timer = setTimeout(() => {
      Promise.allSettled([
        loadProfiles().then((items) => {
          if (!cancelled) setProfiles(items)
        }),
        api.get<{ profile?: { id: string } }>('/environment/active').then((d) => {
          if (!cancelled && d.profile?.id) setActiveId(d.profile.id)
        }),
        api.get<{ profile?: InferredProfile }>('/environment/inferred').then((d) => {
          if (!cancelled) setInferred(d.profile || null)
        }),
      ]).finally(() => {
        if (!cancelled) setLoaded(true)
      })
    }, 0)
    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [])

  const activate = async (id: string) => {
    try {
      await api.post('/environment/activate', { profile_id: id })
      setActiveId(id)
      setProfiles((items) => items.map((p) => ({ ...p, is_active: p.id === id })))
    } catch (err) { console.warn('[EnvironmentTab] 环境激活失败', err) }
  }

  const saveInferred = async (activateAfterSave = false) => {
    if (!inferred || saving) return
    setSaving(true)
    setSaveError('')
    try {
      const name = template(t('environment.inferredName'), { workspace: inferred.working_dir_name || 'workspace' })
      const res = await api.post<{ id?: string; profile?: EnvProfile }>('/environment/inferred', {
        confirm: true,
        name,
        activate: activateAfterSave,
      })
      if (res.profile) {
        setProfiles((items) => [res.profile as EnvProfile, ...items.filter((p) => p.id !== res.profile?.id)])
        if (activateAfterSave) setActiveId(res.profile.id)
      } else {
        setProfiles(await loadProfiles())
        if (activateAfterSave && res.id) setActiveId(res.id)
      }
    } catch (err) {
      setSaveError(err instanceof Error ? err.message : t('environment.saveFailed'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="p-2 space-y-3">
      <div className="flex items-center justify-between">
        <div className="text-xs font-medium flex items-center gap-1.5" style={{ color: 'var(--text)' }}>
          <Shield size={12} style={{ color: 'var(--accent)' }} />{t('environment.title')}
        </div>
        <span className="text-xs" style={{ color: 'var(--text2)' }}>{template(t('environment.profileCount'), { count: String(profiles.length) })}</span>
      </div>

      {inferred && (
        <section className="rounded p-2" style={{ background: 'var(--bg3)' }}>
          <div className="flex items-center justify-between gap-2 mb-2">
            <div className="min-w-0">
              <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
                <Sparkles size={12} style={{ color: 'var(--accent)' }} />{t('environment.inferredTitle')}
              </div>
              <div className="text-xs truncate mt-0.5" style={{ color: 'var(--text2)' }}>
                {[...(inferred.project_types || []), ...(inferred.package_managers || [])].join(' / ') || inferred.working_dir_name}
              </div>
            </div>
            <div className="flex items-center gap-1 shrink-0">
              <button
                type="button"
                aria-busy={saving}
                onClick={() => saveInferred(false)}
                disabled={saving || (inferred.commands || []).length === 0}
                className="text-xs px-2 py-1 rounded flex items-center gap-1 disabled:opacity-50"
                style={{ background: 'var(--bg)', color: 'var(--accent)' }}
              >
                <Save size={11} />{saving ? t('environment.saving') : t('environment.save')}
              </button>
              <button
                type="button"
                aria-busy={saving}
                onClick={() => saveInferred(true)}
                disabled={saving || (inferred.commands || []).length === 0}
                className="text-xs px-2 py-1 rounded flex items-center gap-1 disabled:opacity-50"
                style={{ background: 'var(--accent)', color: '#fff' }}
              >
                <Check size={11} />{t('environment.saveAndActivate')}
              </button>
            </div>
          </div>

          <div className="space-y-1">
            {(inferred.commands || []).slice(0, 6).map((cmd) => (
              <div key={`${cmd.category}:${cmd.command}`} className="flex items-start gap-2 text-xs">
                <span className="shrink-0 px-1 py-0.5 rounded" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: 10 }}>
                  {categoryLabel(cmd.category, t)}
                </span>
                <div className="min-w-0 flex-1">
                  <div className="font-mono truncate" style={{ color: 'var(--text)' }}>{cmd.command}</div>
                  {cmd.source && <div className="truncate" style={{ color: 'var(--text2)', fontSize: 10 }}>{cmd.source}</div>}
                </div>
              </div>
            ))}
          </div>

          {(inferred.missing_categories || []).length > 0 && (
            <div className="flex items-start gap-1.5 mt-2 text-xs" style={{ color: 'var(--text2)' }}>
              <AlertTriangle size={11} className="mt-0.5 shrink-0" />
              <span>{template(t('environment.missing'), { categories: (inferred.missing_categories || []).map((c) => categoryLabel(c, t)).join(' / ') })}</span>
            </div>
          )}
          {saveError && <div className="text-xs mt-2" style={{ color: 'var(--red)' }}>{saveError}</div>}
        </section>
      )}

      <section className="space-y-1">
        {loaded && profiles.length === 0 && <div className="text-xs" style={{ color: 'var(--text2)' }}>{t('environment.empty')}</div>}
        {profiles.map((p) => (
          <div key={p.id} className="flex items-center gap-2 py-1.5 px-2 rounded" style={{ background: p.id === activeId || p.is_active ? 'var(--accent)' : 'var(--bg3)', color: p.id === activeId || p.is_active ? '#fff' : 'var(--text)' }}>
            <Shield size={12} />
            <div className="flex-1 min-w-0">
              <div className="text-xs truncate">{p.name}</div>
              <div className="text-xs opacity-70 truncate">
                {p.sandbox_level}{p.commands?.length ? ` / ${template(t('environment.commandCount'), { count: String(p.commands.length) })}` : ''}
              </div>
            </div>
            {p.id === activeId || p.is_active ? (
              <Check size={12} />
            ) : (
              <button type="button" onClick={() => activate(p.id)} className="text-xs px-2 py-0.5 rounded shrink-0" style={{ background: 'var(--bg)', color: 'var(--accent)' }}>{t('environment.activate')}</button>
            )}
          </div>
        ))}
      </section>
    </div>
  )
}

function categoryLabel(category: string, t: (key: TranslationKey, fallback?: string) => string) {
  const key = categoryLabelKeys[category]
  return key ? t(key) : category
}
