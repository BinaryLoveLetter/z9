import { useState, useEffect } from 'react'
import { Terminal, Search, Zap, GitBranch, Code, Settings, Plus, Trash2, Star } from 'lucide-react'
import { api } from '../../services/api'
import Skeleton from '../common/Skeleton'
import { getCustomCommands, saveCustomCommands, type CustomCommand } from '../../utils/customCommands'
import { useTranslation, type TranslationKey } from '../../i18n'

interface CommandInfo {
  name: string
  description: string
  type: string
  category: string
  argument_hint: string
  when_to_use: string
  priority: number
}

const typeIcons: Record<string, typeof Terminal> = {
  slash: Terminal,
  prompt: Zap,
  local: Code,
  internal: Settings,
}

const typeLabelKeys: Record<string, TranslationKey> = {
  slash: 'commands.typeSlash',
  prompt: 'commands.typePrompt',
  local: 'commands.typeLocal',
  internal: 'commands.typeInternal',
}

const categoryIcons: Record<string, typeof Terminal> = {
  general: Terminal,
  code: Code,
  git: GitBranch,
  debug: Zap,
  system: Settings,
}

export default function CommandsTab() {
  const { t } = useTranslation()
  const [commands, setCommands] = useState<CommandInfo[]>([])
  const [loading, setLoading] = useState(false)
  const [search, setSearch] = useState('')
  const [filterType, setFilterType] = useState('')
  const [customCmds, setCustomCmds] = useState<CustomCommand[]>(getCustomCommands)
  const [adding, setAdding] = useState(false)
  const [newName, setNewName] = useState('')
  const [newDesc, setNewDesc] = useState('')
  const [newPrompt, setNewPrompt] = useState('')

  useEffect(() => {
    const timer = setTimeout(() => {
      setLoading(true)
      api.get<{ commands?: CommandInfo[] }>('/status').then((data) => {
        if (data.commands) setCommands(data.commands.sort((a, b) => (b.priority || 0) - (a.priority || 0)))
      }).catch(() => {}).finally(() => setLoading(false))
    }, 0)
    return () => clearTimeout(timer)
  }, [])

  const filtered = commands.filter((c) => {
    if (filterType && c.type !== filterType) return false
    if (search && !c.name.includes(search) && !c.description.includes(search)) return false
    return true
  })

  return (
    <div className="flex flex-col h-full">
      <div className="flex items-center justify-between px-2 pt-2 pb-1">
        <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
          <Terminal size={13} style={{ color: 'var(--accent)' }} />
          {t('commands.panel')}
        </div>
        <span className="text-xs" style={{ color: 'var(--text2)' }}>
          {t('commands.count', { count: commands.length })}
        </span>
      </div>

      {/* Search */}
      <div className="px-2 pb-1">
        <div className="flex items-center gap-1.5 px-2 py-1 rounded text-xs"
          style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
          <Search size={10} />
          <input
            aria-label={t('commands.searchPlaceholder')}
            className="flex-1 bg-transparent border-none outline-none text-xs"
            style={{ color: 'var(--text)' }}
            placeholder={t('commands.searchPlaceholder')}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
      </div>

      {/* Type filter */}
      <div className="flex gap-1 px-2 pb-2">
        {['', 'slash', 'prompt', 'local', 'internal'].map((ft) => (
          <button
            key={ft}
            type="button"
            aria-pressed={filterType === ft}
            onClick={() => setFilterType(ft)}
            className="text-xs px-1.5 py-0.5 rounded-full transition-colors"
            style={{
              background: filterType === ft ? 'var(--accent)' : 'var(--bg3)',
              color: filterType === ft ? '#fff' : 'var(--text2)',
            }}>
            {ft ? t(typeLabelKeys[ft] || (ft as TranslationKey)) : t('commands.filterAll')}
          </button>
        ))}
      </div>

      {/* Command list */}
      <div className="flex-1 overflow-y-auto px-2 pb-2 space-y-1">
        {loading && <Skeleton lines={3} />}
        {!loading && filtered.length === 0 && (
          <div className="text-xs text-center py-6" style={{ color: 'var(--text2)' }}>
            <Terminal size={24} className="mx-auto mb-2 opacity-25" />
            <p>{t('commands.noMatch')}</p>
          </div>
        )}

        {filtered.map((cmd) => {
          const TypeIcon = typeIcons[cmd.type] || Terminal
          const CatIcon = categoryIcons[cmd.category] || Terminal
          return (
            <div key={cmd.name}
              className="rounded-lg p-2 transition-colors"
              style={{ background: 'var(--bg3)' }}>
              <div className="flex items-center gap-1.5">
                <TypeIcon size={11} style={{ color: 'var(--accent)' }} />
                <span className="text-xs font-mono font-bold" style={{ color: 'var(--text)' }}>
                  /{cmd.name}
                </span>
                {cmd.argument_hint && (
                  <span className="text-xs" style={{ color: 'var(--text2)', fontFamily: 'var(--font-mono)' }}>
                    {cmd.argument_hint}
                  </span>
                )}
                <span className="ml-auto text-xs px-1 py-0.5 rounded shrink-0" style={{ background: 'var(--bg)', color: 'var(--text2)', fontSize: '9px' }}>
                  {t(typeLabelKeys[cmd.type] || (cmd.type as TranslationKey))}
                </span>
              </div>
              <div className="text-xs mt-1" style={{ color: 'var(--text2)' }}>
                {cmd.description}
              </div>
              {cmd.when_to_use && (
                <div className="flex items-start gap-1 mt-1 text-xs" style={{ color: 'var(--text2)', fontSize: '10px', opacity: 0.7 }}>
                  <CatIcon size={9} className="mt-0.5 shrink-0" />
                  <span>{cmd.when_to_use}</span>
                </div>
              )}
            </div>
          )
        })}

        {/* Custom commands section */}
        <div className="mt-2 pt-2" style={{ borderTop: '1px solid var(--border)' }}>
          <div className="flex items-center justify-between mb-1.5">
            <span className="text-xs font-medium flex items-center gap-1" style={{ color: 'var(--text)' }}>
              <Star size={10} style={{ color: 'var(--orange)' }} />
              {t('commands.myCommands')}
            </span>
            <button
              type="button"
              aria-expanded={adding}
              onClick={() => setAdding(!adding)}
              className="text-xs px-2 py-0.5 rounded" style={{ background: adding ? 'var(--bg3)' : 'var(--accent)', color: adding ? 'var(--text2)' : '#fff' }}>
              <Plus size={10} className="inline mr-0.5" />{adding ? t('commands.cancel') : t('commands.new')}
            </button>
          </div>

          {/* Add form */}
          {adding && (
            <div className="space-y-1 mb-2 p-2 rounded" style={{ background: 'var(--bg3)' }}>
              <input aria-label={t('commands.namePlaceholder')} value={newName} onChange={(e) => setNewName(e.target.value)} placeholder={t('commands.namePlaceholder')}
                className="w-full px-2 py-1 rounded text-xs border-none outline-none" style={{ background: 'var(--bg)', color: 'var(--text)' }} />
              <input aria-label={t('commands.descPlaceholder')} value={newDesc} onChange={(e) => setNewDesc(e.target.value)} placeholder={t('commands.descPlaceholder')}
                className="w-full px-2 py-1 rounded text-xs border-none outline-none" style={{ background: 'var(--bg)', color: 'var(--text)' }} />
              <textarea aria-label={t('commands.promptPlaceholder')} value={newPrompt} onChange={(e) => setNewPrompt(e.target.value)} placeholder={t('commands.promptPlaceholder')}
                className="w-full px-2 py-1 rounded text-xs border-none outline-none resize-none" rows={2}
                style={{ background: 'var(--bg)', color: 'var(--text)' }} />
              <button type="button" onClick={() => {
                if (!newName || !newPrompt) return
                const updated = [{ name: newName, description: newDesc, prompt: newPrompt }, ...customCmds]
                setCustomCmds(updated); saveCustomCommands(updated)
                setNewName(''); setNewDesc(''); setNewPrompt(''); setAdding(false)
              }}
                className="px-3 py-1 rounded text-xs font-medium" style={{ background: 'var(--accent)', color: '#fff' }}>{t('commands.save')}</button>
            </div>
          )}

          {/* Custom command list */}
          {customCmds.map((cmd) => (
            <div key={cmd.name} className="flex items-center gap-2 px-2 py-1.5 rounded text-xs mb-0.5"
              style={{ background: 'var(--bg3)' }}>
              <Star size={10} style={{ color: 'var(--orange)' }} />
              <span className="font-mono font-bold" style={{ color: 'var(--text)' }}>/{cmd.name}</span>
              <span className="flex-1 truncate" style={{ color: 'var(--text2)' }}>{cmd.description}</span>
              <button type="button" aria-label={t('commands.delete')} onClick={() => {
                const updated = customCmds.filter((c) => c.name !== cmd.name)
                setCustomCmds(updated); saveCustomCommands(updated)
              }} className="p-0.5 rounded shrink-0" style={{ color: 'var(--red)' }}>
                <Trash2 size={10} />
              </button>
            </div>
          ))}
          {!adding && customCmds.length === 0 && (
            <div className="text-xs py-2" style={{ color: 'var(--text2)', opacity: 0.6 }}>
              {t('commands.emptyHint')}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
