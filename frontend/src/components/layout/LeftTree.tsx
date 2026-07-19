import { memo, useCallback, useEffect, useMemo, useState } from 'react'
import {
  MessageSquare, FolderGit2, GitBranch, Target,
  Bug, Terminal, Zap, Bot, Brain, Plug, BookOpen,
  DollarSign, Code2, FileText, Activity, Clock, Key, Shield, Wrench,
  Plus, Search, Archive, Undo, Trash2, Pin, PinOff,
} from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import { useSessionStore } from '../../store/sessionStore'
import { useChatStore } from '../../store/chatStore'
import type { Session } from '../../types/session'
import { api } from '../../services/api'
import { appConfirm } from '../common/AppDialog'
import { toSession, type SessionPageResponse } from '../../types/session'
import { useTranslation, type TranslationKey } from '../../i18n'

type SectionId = 'sessions' | 'workspace' | 'tools' | 'memory' | 'more'

type Section = {
  id: SectionId
  icon: typeof MessageSquare
  labelKey: TranslationKey
  children?: Array<{ id: string; icon: typeof MessageSquare; labelKey: TranslationKey }>
}

const SECTIONS: Section[] = [
  { id: 'sessions', icon: MessageSquare, labelKey: 'sidebar.sessions' },
  {
    id: 'workspace',
    icon: FolderGit2,
    labelKey: 'sidebar.workspace',
    children: [
      { id: 'workspace', icon: FolderGit2, labelKey: 'sidebar.fileBrowser' },
      { id: 'changes', icon: GitBranch, labelKey: 'sidebar.gitChanges' },
      { id: 'goal', icon: Target, labelKey: 'sidebar.goalTracking' },
    ],
  },
  {
    id: 'tools',
    icon: Terminal,
    labelKey: 'sidebar.tools',
    children: [
      { id: 'diagnostics', icon: Bug, labelKey: 'sidebar.diagnostics' },
      { id: 'commands', icon: Terminal, labelKey: 'sidebar.commands' },
      { id: 'agents', icon: Bot, labelKey: 'sidebar.agent' },
      { id: 'events', icon: Zap, labelKey: 'sidebar.events' },
    ],
  },
  {
    id: 'memory',
    icon: Brain,
    labelKey: 'sidebar.memory',
    children: [
      { id: 'memory', icon: Brain, labelKey: 'sidebar.memoryManage' },
      { id: 'extensions', icon: Wrench, labelKey: 'sidebar.extensions' },
      { id: 'mcp', icon: Plug, labelKey: 'sidebar.mcpPlugins' },
      { id: 'chronicle', icon: BookOpen, labelKey: 'sidebar.chronicle' },
    ],
  },
  {
    id: 'more',
    icon: Activity,
    labelKey: 'sidebar.more',
    children: [
      { id: 'automation', icon: Clock, labelKey: 'sidebar.automation' },
      { id: 'vault', icon: Key, labelKey: 'sidebar.vault' },
      { id: 'environment', icon: Shield, labelKey: 'sidebar.environment' },
      { id: 'review', icon: FileText, labelKey: 'sidebar.review' },
      { id: 'cost', icon: DollarSign, labelKey: 'sidebar.cost' },
      { id: 'snippets', icon: Code2, labelKey: 'sidebar.snippets' },
      { id: 'transcript', icon: FileText, labelKey: 'sidebar.transcript' },
      { id: 'status', icon: Activity, labelKey: 'sidebar.status' },
    ],
  },
]

const MOBILE_SECTIONS: Section[] = [
  SECTIONS[0],
  SECTIONS[1],
  SECTIONS[2],
  {
    ...SECTIONS[4],
    children: [
      ...(SECTIONS[3].children ?? []),
      ...(SECTIONS[4].children ?? []),
    ],
  },
]

function sectionIdForTab(tab: string, sections: Section[] = SECTIONS): SectionId {
  if (tab === 'sessions') return 'sessions'
  return sections.find((section) => section.children?.some((child) => child.id === tab))?.id ?? 'sessions'
}

function preloadSidebarTab(tab: string) {
  if (tab === 'workspace') {
    void import('../inspector/WorkspaceTab')
      .then((module) => module.preloadWorkspaceTree())
      .catch(() => undefined)
  }
  if (tab === 'events') {
    void import('../inspector/EventsTab').catch(() => undefined)
  }
}

function preloadSidebarSection(sectionId: SectionId) {
  if (sectionId === 'workspace') {
    preloadSidebarTab('workspace')
  }
  if (sectionId === 'tools') {
    preloadSidebarTab('events')
  }
}

type DateGroup = { label: string; key: string; sessions: Session[] }

export function groupSessionsByDate(sessions: Session[], t: (key: TranslationKey) => string): DateGroup[] {
  const now = Date.now()
  const day = 86400000
  const groups: Record<string, Session[]> = { today: [], yesterday: [], thisWeek: [], older: [] }
  for (const s of sessions) {
    const ts = new Date(s.updatedAt || s.createdAt).getTime()
    const age = now - ts
    if (age < day) groups.today.push(s)
    else if (age < 2 * day) groups.yesterday.push(s)
    else if (age < 7 * day) groups.thisWeek.push(s)
    else groups.older.push(s)
  }
  const labelMap: Record<string, TranslationKey> = { today: 'sidebar.today', yesterday: 'sidebar.yesterday', thisWeek: 'sidebar.thisWeek', older: 'sidebar.older' }
  return Object.entries(groups)
    .filter(([, items]) => items.length > 0)
    .map(([key, items]) => ({ label: t(labelMap[key]), key, sessions: items }))
}

export function formatSessionModelLabel(modelId: string): string {
  return modelId.split('-').filter(Boolean).slice(0, 2).join('-')
}

export function getSessionSearchText(session: Session): string {
  return [session.title, session.modelId].filter(Boolean).join(' ').toLowerCase()
}

function mergeSessions(current: Session[], next: Session[]): Session[] {
  const seen = new Set<string>()
  const merged: Session[] = []
  for (const session of [...current, ...next]) {
    if (!session.id || seen.has(session.id)) continue
    seen.add(session.id)
    merged.push(session)
  }
  return merged
}

export function selectAutoRestoreSessionId(currentSessionId: string | null, visibleSessions: Session[], currentSession?: Session | null): string | null {
  if (currentSessionId && visibleSessions.some((session) => session.id === currentSessionId)) return null
  return currentSession?.id || null
}

const SIDEBAR_BORDER = 'color-mix(in srgb, var(--border) 54%, transparent)'
const SIDEBAR_SURFACE = 'color-mix(in srgb, var(--bg2) 78%, var(--bg) 22%)'
const SIDEBAR_ACTIVE_BG = 'color-mix(in srgb, var(--bg3) 56%, transparent)'
const SIDEBAR_SEARCH_BG = 'color-mix(in srgb, var(--bg3) 42%, transparent)'
const SESSION_PAGE_LIMIT = 50

function LeftTree({ compact = false }: { compact?: boolean }) {
  const { t } = useTranslation()
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
  const workMode = useSettingsStore((s) => s.workMode)
  const setSidebarTab = useSettingsStore((s) => s.setSidebarTab)
  const openWorkbenchPanel = useSettingsStore((s) => s.openWorkbenchPanel)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const mobileSidebarOpen = useSettingsStore((s) => s.mobileSidebarOpen)
  const setMobileSidebarOpen = useSettingsStore((s) => s.setMobileSidebarOpen)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const sessions = useSessionStore((s) => s.sessions)
  const currentSessionId = useSessionStore((s) => s.currentSessionId)
  const setSessions = useSessionStore((s) => s.setSessions)
  const setCurrentSession = useSessionStore((s) => s.setCurrentSession)
  const updateSession = useSessionStore((s) => s.updateSession)
  const [search, setSearch] = useState('')
  const [showArchived, setShowArchived] = useState(false)
  const [hasMoreSessions, setHasMoreSessions] = useState(false)
  const [loadingSessions, setLoadingSessions] = useState(false)
  const [compactExpanded, setCompactExpanded] = useState(false)
  const [collapsedGroups, setCollapsedGroups] = useState<Set<string>>(new Set())
  const railOnly = compact && !compactExpanded

  const loadSessionPage = useCallback(async (offset = 0) => {
    setLoadingSessions(true)
    try {
      const params = new URLSearchParams({
        format: 'page',
        limit: String(SESSION_PAGE_LIMIT),
        offset: String(offset),
      })
      const q = search.trim()
      if (q) params.set('q', q)
      if (showArchived) params.set('archived', 'true')
      const page = await api.get<SessionPageResponse>('/sessions?' + params.toString())
      const next = Array.isArray(page.sessions) ? page.sessions.map(toSession) : []
      if (offset === 0) {
        setSessions(next)
        if (!q && !showArchived) {
          const current = useSessionStore.getState().currentSessionId
          const restore = page.current_session ? toSession(page.current_session) : null
          const restoreId = selectAutoRestoreSessionId(current, next, restore)
          if (restoreId && restore) {
            const merged = mergeSessions(next, [restore])
            setSessions(merged)
            useSessionStore.getState().rememberCurrentSession(restoreId)
          }
        }
      } else {
        setSessions(mergeSessions(useSessionStore.getState().sessions, next))
      }
      setHasMoreSessions(Boolean(page.has_more))
    } catch {
      if (offset === 0) setSessions([])
      setHasMoreSessions(false)
    } finally {
      setLoadingSessions(false)
    }
  }, [search, setSessions, showArchived])

  useEffect(() => {
    const timer = window.setTimeout(() => { void loadSessionPage(0) }, 0)
    return () => window.clearTimeout(timer)
  }, [loadSessionPage])

  const sections = useMemo(() => workMode === 'daily' ? [SECTIONS[0]] : (isMobile ? MOBILE_SECTIONS : SECTIONS), [isMobile, workMode])

  const toggleArchive = useCallback(async (session: Session) => {
    const archived = !session.archived
    try {
      await api.put('/session?id=' + encodeURIComponent(session.id), { archived })
      setSessions(useSessionStore.getState().sessions.filter((item) => item.id !== session.id))
    } catch (err) {
      console.warn('[LeftTree] 更新会话归档状态失败', err)
    }
  }, [setSessions])

  const togglePinned = useCallback(async (session: Session) => {
    const pinned = !session.pinned
    updateSession(session.id, { pinned })
    try {
      await api.put('/session?id=' + encodeURIComponent(session.id), { pinned })
      void loadSessionPage(0)
    } catch (err) {
      updateSession(session.id, { pinned: session.pinned })
      console.warn('[LeftTree] 更新会话置顶状态失败', err)
    }
  }, [loadSessionPage, updateSession])

  const filtered = useMemo(() => sessions.filter((s: Session) => showArchived ? s.archived : !s.archived), [sessions, showArchived])
  const visibleSessions = filtered

  const groupedSessions = useMemo(() => groupSessionsByDate(filtered, t), [filtered, t])
  const activeSection = useMemo(() => sectionIdForTab(sidebarTab, sections), [sections, sidebarTab])
  const activeSectionConfig = useMemo(() => sections.find((section) => section.id === activeSection) ?? sections[0], [activeSection, sections])

  const openSection = useCallback((sectionId: SectionId) => {
    if (compact) setCompactExpanded(true)
    preloadSidebarSection(sectionId)
    if (sectionId === 'sessions') {
      setSidebarTab('sessions')
      return
    }
    const section = sections.find((s) => s.id === sectionId)
    const next = section?.children?.find((child) => child.id === sidebarTab) ?? section?.children?.[0]
    if (next) {
      preloadSidebarTab(next.id)
      if (isMobile) setSidebarTab(next.id)
      else openWorkbenchPanel(next.id)
    }
  }, [compact, isMobile, openWorkbenchPanel, sections, setSidebarTab, sidebarTab])

  const startNewSession = useCallback(() => {
    document.dispatchEvent(new CustomEvent('alaric-new-session'))
    useChatStore.getState().clearMessages()
    if (compact) setCompactExpanded(false)
  }, [compact])

  const renderSessions = () => (
    <>
      <div className="border-b p-1.5" style={{ borderColor: SIDEBAR_BORDER }}>
        <button
          type="button"
          onClick={startNewSession}
          className="ui-focus-ring flex min-h-8 w-full items-center gap-2 rounded-md px-2 py-1 text-xs font-medium transition-colors hover:bg-[var(--bg3)]"
          style={{ color: 'var(--text2)' }}
        >
          <Plus size={14} />
          {t('sidebar.newSession')}
        </button>
      </div>

      <div className="px-2 pt-1.5">
        <div
          className="ui-focus-ring flex min-h-7 items-center gap-1.5 rounded-md border px-2 py-1"
          style={{ background: SIDEBAR_SEARCH_BG, borderColor: SIDEBAR_BORDER }}
        >
          <Search size={10} style={{ color: 'var(--text2)' }} />
          <input
            className="flex-1 bg-transparent border-none outline-none text-xs"
            style={{ color: 'var(--text)' }}
            aria-label={t('sidebar.search')}
            placeholder={t('sidebar.search')}
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
      </div>

      <div className="flex-1 overflow-y-auto px-2 py-1.5 space-y-0.5">
        <button
          type="button"
          onClick={() => setShowArchived(!showArchived)}
          aria-pressed={showArchived}
          className="flex w-full min-h-7 items-center gap-1.5 rounded px-2 py-1 text-xs transition-colors hover:bg-[var(--bg3)]"
          style={{ color: showArchived ? 'var(--accent)' : 'var(--text2)' }}
        >
          <Archive size={10} />
          {showArchived ? t('sidebar.archiveBack') : t('sidebar.archived')}
        </button>

        {search ? (
          visibleSessions.map((s) => (
            <div key={s.id} className="group relative flex w-full items-center rounded-md text-xs transition-colors" style={{ background: s.id === currentSessionId ? SIDEBAR_ACTIVE_BG : 'transparent' }}>
              <button type="button" aria-current={s.id === currentSessionId ? 'page' : undefined} onClick={() => { setCurrentSession(s.id); if (isMobile) setMobileSidebarOpen(false) }} className="ui-focus-ring flex min-h-8 flex-1 min-w-0 flex-col justify-center rounded-md px-2 py-1 text-left transition-colors hover:bg-[var(--bg3)]" style={{ color: s.id === currentSessionId ? 'var(--text)' : 'var(--text2)' }}>
                <span className="block truncate">{s.title || t('sidebar.untitled')}</span>
                {s.modelId && (
                  <span className="mt-0.5 truncate text-xs opacity-60" style={{ fontSize: '9px' }}>{formatSessionModelLabel(s.modelId)}</span>
                )}
              </button>
              <span className="pointer-events-none absolute right-1 top-1/2 flex -translate-y-1/2 items-center gap-0.5 text-xs opacity-0 transition-opacity group-hover:pointer-events-auto group-hover:opacity-100 group-focus-within:pointer-events-auto group-focus-within:opacity-100" style={{ fontSize: '9px' }}>
                <button type="button" className="ui-icon-button ui-focus-ring !min-h-8 !min-w-8" aria-label={s.pinned ? t('sidebar.unpin') : t('sidebar.pin')} title={s.pinned ? t('sidebar.unpin') : t('sidebar.pin')} onClick={(e) => { e.stopPropagation(); void togglePinned(s) }} style={{ color: s.pinned ? 'var(--accent)' : 'var(--text2)' }}>
                  {s.pinned ? <PinOff size={10} /> : <Pin size={10} />}
                </button>
                <button type="button" className="ui-icon-button ui-focus-ring !min-h-8 !min-w-8" aria-label={s.archived ? t('sidebar.unarchive') : t('sidebar.archive')} title={s.archived ? t('sidebar.unarchive') : t('sidebar.archive')} onClick={(e) => { e.stopPropagation(); void toggleArchive(s) }} style={{ color: s.archived ? 'var(--green)' : 'var(--text2)' }}>
                  {s.archived ? <Undo size={10} /> : <Archive size={10} />}
                </button>
              </span>
            </div>
          ))
        ) : (
          groupedSessions.map((group) => (
            <div key={group.key}>
              <button
                type="button"
                aria-expanded={!collapsedGroups.has(group.key)}
                onClick={() => setCollapsedGroups((prev) => { const next = new Set(prev); if (next.has(group.key)) { next.delete(group.key) } else { next.add(group.key) }; return next })}
                className="ui-focus-ring flex min-h-6 w-full items-center gap-1 rounded-md px-2 py-0.5 text-[11px] font-medium transition-colors hover:bg-[var(--bg3)]"
                style={{ color: 'color-mix(in srgb, var(--text2) 82%, transparent)' }}
              >
                <span className="transition-transform" style={{ transform: collapsedGroups.has(group.key) ? 'rotate(-90deg)' : 'rotate(0deg)', fontSize: '8px' }}>▼</span>
                {group.label}
                <span className="opacity-50">({group.sessions.length})</span>
              </button>
              {!collapsedGroups.has(group.key) && group.sessions.map((s) => (
                <div
                  key={s.id}
                  className="group relative flex w-full items-center rounded-md text-xs transition-colors"
                  style={{ background: s.id === currentSessionId ? SIDEBAR_ACTIVE_BG : 'transparent' }}
                >
                  <button
                    type="button"
                    aria-current={s.id === currentSessionId ? 'page' : undefined}
                    onClick={() => { setCurrentSession(s.id); if (isMobile) setMobileSidebarOpen(false) }}
                    className="ui-focus-ring flex min-h-8 flex-1 min-w-0 flex-col justify-center rounded-md px-2 py-1 text-left transition-colors hover:bg-[var(--bg3)]"
                    style={{ color: s.id === currentSessionId ? 'var(--text)' : 'var(--text2)' }}
                  >
                    <span className="block truncate">{s.title || t('sidebar.untitled')}</span>
                    {s.modelId && (
                      <span className="mt-0.5 truncate text-xs opacity-60" style={{ fontSize: '9px' }}>{formatSessionModelLabel(s.modelId)}</span>
                    )}
                  </button>
                  <span className="pointer-events-none absolute right-1 top-1/2 flex -translate-y-1/2 items-center gap-0.5 text-xs opacity-0 transition-opacity group-hover:pointer-events-auto group-hover:opacity-100 group-focus-within:pointer-events-auto group-focus-within:opacity-100" style={{ fontSize: '9px' }}>
                    <button type="button" className="ui-icon-button ui-focus-ring !min-h-8 !min-w-8" aria-label={s.pinned ? t('sidebar.unpin') : t('sidebar.pin')} title={s.pinned ? t('sidebar.unpin') : t('sidebar.pin')} onClick={(e) => { e.stopPropagation(); void togglePinned(s) }} style={{ color: s.pinned ? 'var(--accent)' : 'var(--text2)' }}>
                      {s.pinned ? <PinOff size={10} /> : <Pin size={10} />}
                    </button>
                    <button type="button" className="ui-icon-button ui-focus-ring !min-h-8 !min-w-8" aria-label={s.archived ? t('sidebar.unarchive') : t('sidebar.archive')} title={s.archived ? t('sidebar.unarchive') : t('sidebar.archive')} onClick={(e) => { e.stopPropagation(); void toggleArchive(s) }} style={{ color: s.archived ? 'var(--green)' : 'var(--text2)' }}>
                      {s.archived ? <Undo size={10} /> : <Archive size={10} />}
                    </button>
                    <button type="button" className="ui-icon-button ui-focus-ring !min-h-8 !min-w-8" aria-label={t('sidebar.deleteTitle')} title={t('sidebar.deleteTitle')} onClick={async (e) => { e.stopPropagation(); if (!(await appConfirm(`${t('sidebar.deleteTitle')} "${s.title || t('sidebar.untitled')}"?`, t('sidebar.deleteTitle')))) return; try { await api.delete('/session?id=' + s.id); setSessions(sessions.filter((x) => x.id !== s.id)); if (s.id === currentSessionId) setCurrentSession(null) } catch (err) { console.warn('[LeftTree] 删除会话失败', err) } }} style={{ color: 'var(--red)' }}>
                      <Trash2 size={10} />
                    </button>
                  </span>
                </div>
              ))}
            </div>
          ))
        )}
        {hasMoreSessions && (
          <button
            type="button"
            disabled={loadingSessions}
            onClick={() => { void loadSessionPage(sessions.length) }}
            className="ui-focus-ring mt-1 flex min-h-8 w-full items-center justify-center rounded-md px-2 py-1 text-xs transition-colors hover:bg-[var(--bg3)] disabled:opacity-60"
            style={{ color: 'var(--text2)' }}
          >
            {loadingSessions ? t('sidebar.loading') : t('sidebar.showMore')}
          </button>
        )}
      </div>
    </>
  )

  const renderSection = () => (
    <>
      <div className="border-b px-3 py-2" style={{ borderColor: SIDEBAR_BORDER }}>
        <div className="text-[11px] font-semibold" style={{ color: 'var(--text2)' }}>
          {t(activeSectionConfig.labelKey)}
        </div>
      </div>
      <div className="flex-1 overflow-y-auto p-2 space-y-0.5">
        {activeSectionConfig.children?.map((child) => (
          <button
            type="button"
            key={child.id}
            onClick={() => {
              preloadSidebarTab(child.id)
              if (isMobile) {
                setSidebarTab(child.id)
                setMobileInspectorOpen(true)
              } else {
                openWorkbenchPanel(child.id)
              }
            }}
            className="ui-focus-ring flex min-h-8 w-full items-center gap-1.5 rounded-md px-2 py-1 text-xs transition-colors hover:bg-[var(--bg3)]"
            style={{ background: sidebarTab === child.id ? SIDEBAR_ACTIVE_BG : 'transparent', color: sidebarTab === child.id ? 'var(--text)' : 'var(--text2)' }}
          >
            <child.icon size={12} />
            <span className="truncate">{t(child.labelKey)}</span>
          </button>
        ))}
      </div>
    </>
  )

  return (
    <aside
      className={`${isMobile ? `mobile-panel left ${mobileSidebarOpen ? 'open' : ''}` : railOnly ? 'w-11' : 'w-[244px]'} shrink-0 border-r flex overflow-hidden text-xs`}
      style={{
        background: SIDEBAR_SURFACE,
        borderColor: SIDEBAR_BORDER,
        width: isMobile ? '300px' : railOnly ? '44px' : undefined,
        maxWidth: isMobile ? '300px' : railOnly ? '44px' : undefined,
      }}
    >
      <div className={`${railOnly ? 'w-11' : 'w-10 border-r'} shrink-0 flex flex-col items-center py-2 gap-1`} style={{ borderColor: SIDEBAR_BORDER }}>
        {sections.map((section) => {
          const Icon = section.icon
          const active = activeSection === section.id
          return (
            <button
              type="button"
              key={section.id}
              onClick={() => openSection(section.id)}
              aria-pressed={active}
              className="ui-icon-button ui-focus-ring"
              style={{ background: active ? 'var(--bg3)' : 'transparent', color: active ? 'var(--accent)' : 'var(--text2)' }}
              title={t(section.labelKey)}
            >
              <Icon size={13} />
            </button>
          )
        })}
        {railOnly && (
          <button
            type="button"
            onClick={startNewSession}
            className="ui-icon-button ui-focus-ring mt-auto"
            style={{ color: 'var(--text2)' }}
            title={t('sidebar.newSession')}
          >
            <Plus size={13} />
          </button>
        )}
      </div>

      {!railOnly && (
        <div className="flex-1 min-w-0 flex flex-col overflow-hidden">
          {activeSection === 'sessions' ? renderSessions() : renderSection()}
        </div>
      )}
    </aside>
  )
}

export default memo(LeftTree)
