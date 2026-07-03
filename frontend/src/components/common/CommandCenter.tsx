import { memo, useState, useEffect, useCallback, useMemo } from 'react'
import { Search, MessageSquare, FolderGit2, Terminal, Target, File, Brain, ClipboardList, HeartPulse, Scissors, Activity } from 'lucide-react'
import { useSessionStore } from '../../store/sessionStore'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { useSettingsStore } from '../../store/settingsStore'
import { api } from '../../services/api'
import { useTranslation, type TranslationKey } from '../../i18n'
import { insertSlashCommand, openWorkbenchTab, openWorkspaceFile } from './commandCenterActions'

interface CommandItem {
  id: string
  label: string
  kind: string
  detail: string
  icon: typeof Search
  action: () => void
}

// Static commands always available
const staticCommandDefs = [
  { id: 'new-session', labelKey: 'cmd.newSession', detailKey: undefined, icon: MessageSquare },
  { id: 'focus-composer', labelKey: 'cmd.focusComposer', detailKey: 'cmd.focusComposerDetail', icon: MessageSquare },
  { id: 'toggle-theme', labelKey: 'cmd.toggleTheme', detailKey: undefined, icon: Terminal },
  { id: 'toggle-inspector', labelKey: 'cmd.toggleInspector', detailKey: undefined, icon: Terminal },
  { id: 'toggle-terminal', labelKey: 'cmd.toggleTerminal', detailKey: undefined, icon: Terminal },
  { id: 'help', labelKey: 'cmd.help', detailKey: 'cmd.helpDetail', icon: Search },
] satisfies Array<{ id: string; labelKey: TranslationKey; detailKey?: TranslationKey; icon: typeof Search }>

const workbenchCommandDefs = [
  { id: 'open-health', labelKey: 'cmd.openHealth', detailKey: 'cmd.openPanelDetail', tab: 'diagnostics', icon: HeartPulse },
  { id: 'open-goal', labelKey: 'cmd.openGoal', detailKey: 'cmd.openPanelDetail', tab: 'goal', icon: Target },
  { id: 'open-events', labelKey: 'cmd.openEvents', detailKey: 'cmd.openPanelDetail', tab: 'events', icon: Activity },
  { id: 'open-status', labelKey: 'cmd.openStatus', detailKey: 'cmd.openPanelDetail', tab: 'status', icon: Activity },
  { id: 'open-commands', labelKey: 'cmd.openCommands', detailKey: 'cmd.openPanelDetail', tab: 'commands', icon: Terminal },
  { id: 'open-memory', labelKey: 'cmd.openMemory', detailKey: 'cmd.openPanelDetail', tab: 'memory', icon: Brain },
  { id: 'open-snippets', labelKey: 'cmd.openSnippets', detailKey: 'cmd.openPanelDetail', tab: 'snippets', icon: Scissors },
  { id: 'open-changes', labelKey: 'cmd.openChanges', detailKey: 'cmd.openPanelDetail', tab: 'changes', icon: ClipboardList },
] satisfies Array<{ id: string; labelKey: TranslationKey; detailKey: TranslationKey; tab: string; icon: typeof Search }>

function CommandCenter() {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState('')
  const [index, setIndex] = useState(0)
  const [goalData, setGoalData] = useState<CommandItem[]>([])
  const [commandData, setCommandData] = useState<CommandItem[]>([])
  const [searchResults, setSearchResults] = useState<CommandItem[]>([])
  const sessions = useSessionStore((s) => s.sessions)
  const tree = useWorkspaceStore((s) => s.tree)

  const toggle = useCallback(() => setOpen((v) => !v), [])

  // FTS5 search
  useEffect(() => {
    if (!open || query.trim().length < 2) return
    const timer = setTimeout(() => {
      api.get<{ results?: Array<{ session_id: string; message_id: string; role: string; snippet: string; content: string; source?: string; reason?: string }> }>(`/search?q=${encodeURIComponent(query)}`)
        .then((data) => {
          if (data.results) {
            setSearchResults(data.results.map((r) => ({
              id: `mem-${r.message_id}`,
              label: r.snippet?.replace(/<mark>/g, '').replace(/<\/mark>/g, '') || r.content?.slice(0, 60) || '',
              kind: t('cmd.kind.memory'),
              detail: [r.role, r.reason || r.source].filter(Boolean).join(' · '),
              icon: Search,
              action: () => setOpen(false),
            })))
          }
        }).catch(() => setSearchResults([]))
    }, 300)
    return () => clearTimeout(timer)
  }, [query, open, t])

  useEffect(() => {
    if (open && query.trim().length >= 2) return
    const timer = setTimeout(() => setSearchResults([]), 0)
    return () => clearTimeout(timer)
  }, [open, query])

  // Load real data when opened
  useEffect(() => {
    if (!open) return
    // Goals
    api.get<{ goals?: Array<{ id: string; title: string; status: string }> }>('/status').then((data) => {
      if (data.goals) {
        setGoalData(data.goals.slice(0, 10).map((g) => ({
          id: `goal-${g.id}`,
          label: g.title,
          kind: 'Goal',
          detail: g.status,
          icon: Target,
          action: () => setOpen(false),
        })))
      }
    }).catch(() => {})
    // Commands
    api.get<{ commands?: Array<{ name: string; description: string }> }>('/status').then((data) => {
      if (data.commands) {
        setCommandData(data.commands.slice(0, 10).map((c) => ({
          id: `cmd-${c.name}`,
          label: c.name,
          kind: t('cmd.kind.command'),
          detail: c.description || '',
          icon: Terminal,
          action: () => {
            insertSlashCommand(c.name)
            setOpen(false)
          },
        })))
      }
    }).catch(() => {})
  }, [open, t])

  const sessionData = useMemo(() => {
    if (!open) return []
    return sessions.slice(0, 10).map((s) => ({
      id: `session-${s.id}`,
      label: s.title || t('sidebar.untitled'),
      kind: t('cmd.kind.session'),
      detail: `${s.messageCount} ${t('cmd.messages')}`,
      icon: MessageSquare,
      action: () => {
        useSessionStore.getState().setCurrentSession(s.id)
        setOpen(false)
      },
    }))
  }, [open, sessions, t])

  useEffect(() => {
    const handler = () => toggle()
    document.addEventListener('alaric-open-command-center', handler)
    return () => document.removeEventListener('alaric-open-command-center', handler)
  }, [toggle])

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false)
    }
    document.addEventListener('keydown', handler)
    return () => document.removeEventListener('keydown', handler)
  }, [])

  // Build workspace file items
  const workspaceData = useMemo(() => {
    if (!open) return []
    const flatten = (entries: typeof tree, prefix = ''): CommandItem[] => {
      return entries.flatMap((e) => {
        const item: CommandItem = {
          id: `file-${e.path}`,
          label: e.name,
          kind: t('cmd.kind.file'),
          detail: prefix || e.path,
          icon: e.isDir ? FolderGit2 : File,
          action: () => {
            if (!e.isDir) void openWorkspaceFile(e.path, e.name)
            setOpen(false)
          },
        }
        if (e.children) return [item, ...flatten(e.children, e.path)]
        return [item]
      })
    }
    return flatten(tree).slice(0, 20)
  }, [open, tree, t])

  const staticCommands = useMemo<CommandItem[]>(() => {
    if (!open) return []
    return staticCommandDefs.map((item) => ({
      id: item.id,
      label: t(item.labelKey),
      kind: t('cmd.kind.command'),
      detail: item.detailKey ? t(item.detailKey) : '',
      icon: item.icon,
      action: () => {},
    }))
  }, [open, t])

  const workbenchCommands = useMemo<CommandItem[]>(() => {
    if (!open) return []
    return workbenchCommandDefs.map((item) => ({
      id: item.id,
      label: t(item.labelKey),
      kind: t('cmd.kind.panel'),
      detail: t(item.detailKey),
      icon: item.icon,
      action: () => {
        openWorkbenchTab(item.tab)
        setOpen(false)
      },
    }))
  }, [open, t])

  const allItems = useMemo(() => {
    if (!open) return []
    return [...staticCommands, ...workbenchCommands, ...commandData, ...sessionData, ...goalData, ...workspaceData, ...searchResults]
  }, [commandData, goalData, open, searchResults, sessionData, staticCommands, workbenchCommands, workspaceData])

  const filtered = useMemo(() => {
    if (!open) return []
    if (!query.trim()) return allItems.slice(0, 20)
    const q = query.toLowerCase()
    return allItems
      .filter((item) => item.label.toLowerCase().includes(q) || item.detail.toLowerCase().includes(q))
      .slice(0, 15)
  }, [allItems, open, query])

  useEffect(() => {
    const timer = setTimeout(() => setIndex(0), 0)
    return () => clearTimeout(timer)
  }, [query])

  const execute = useCallback((item: CommandItem) => {
    item.action()
    if (item.id === 'toggle-theme') useSettingsStore.getState().toggleTheme()
    if (item.id === 'toggle-inspector') useSettingsStore.getState().toggleInspector()
    if (item.id === 'toggle-terminal') useSettingsStore.getState().toggleTerminal()
    if (item.id === 'new-session') document.dispatchEvent(new CustomEvent('alaric-new-session'))
    if (item.id === 'focus-composer') document.dispatchEvent(new CustomEvent('alaric-focus-input'))
    if (item.id === 'help') document.dispatchEvent(new CustomEvent('alaric-toggle-help'))
    setOpen(false)
  }, [])

  const handleKeyDown = useCallback((e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') { e.preventDefault(); setIndex((i) => Math.min(i + 1, filtered.length - 1)) }
    if (e.key === 'ArrowUp') { e.preventDefault(); setIndex((i) => Math.max(i - 1, 0)) }
    if (e.key === 'Enter' && filtered[index]) { execute(filtered[index]) }
    if (e.key === 'Escape') setOpen(false)
  }, [execute, filtered, index])

  if (!open) return null

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center pt-[15vh] modal-overlay"
      style={{ background: 'rgba(0,0,0,0.5)' }}
      onClick={() => setOpen(false)}>
      <div className="w-[560px] max-h-[400px] rounded-xl overflow-hidden shadow-2xl"
        role="dialog"
        aria-modal="true"
        aria-label={t('cmd.placeholder')}
        style={{ background: 'var(--bg2)', border: '1px solid var(--border)' }}
        onClick={(e) => e.stopPropagation()}>
        <div className="flex items-center gap-2 px-4 py-3 border-b" style={{ borderColor: 'var(--border)' }}>
          <Search size={16} style={{ color: 'var(--text2)' }} />
          <input
            autoFocus
            className="flex-1 bg-transparent border-none outline-none text-sm"
            style={{ color: 'var(--text)' }}
            placeholder={t('cmd.placeholder')}
            aria-label={t('cmd.placeholder')}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
          />
        </div>
        <div className="overflow-y-auto max-h-[300px] p-2" role="listbox" aria-label={t('cmd.placeholder')}>
          {filtered.map((item, i) => {
            const Icon = item.icon
            return (
              <button
                type="button"
                role="option"
                aria-selected={i === index}
                key={item.id}
                className={`w-full flex items-center gap-3 px-3 py-2 rounded text-sm text-left transition-colors ${i === index ? 'bg-[var(--bg3)]' : ''}`}
                style={{ color: i === index ? 'var(--accent)' : 'var(--text)' }}
                onMouseEnter={() => setIndex(i)}
                onClick={() => execute(item)}
              >
                <Icon size={14} style={{ color: 'var(--text2)' }} />
                <span className="flex-1 truncate">{item.label}</span>
                {item.detail && (
                  <span className="text-xs truncate max-w-[120px]" style={{ color: 'var(--text2)' }}>{item.detail}</span>
                )}
                <span className="text-xs px-1.5 py-0.5 rounded" style={{ background: 'var(--bg3)', color: 'var(--text2)' }}>
                  {item.kind}
                </span>
              </button>
            )
          })}
          {filtered.length === 0 && (
            <div className="text-center py-6 text-sm" style={{ color: 'var(--text2)' }}>{t('cmd.noResults')}</div>
          )}
        </div>
      </div>
    </div>
  )
}

export default memo(CommandCenter)
