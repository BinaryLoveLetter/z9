import { memo, useCallback, useMemo } from 'react'
import { Bug, FileText, FolderOpen, GitBranch, PanelRight, Search } from 'lucide-react'
import { useSettingsStore } from '../../store/settingsStore'
import { useTranslation } from '../../i18n'
import { formatShortcut, useShortcutConfig } from '../../utils/shortcuts'
import { isRightContextContentTab } from './RightContext'

export const RIGHT_INSPECTOR_RAIL_FALLBACK_TAB = 'changes'

export function resolveRightInspectorRailTab(tab: string) {
  return isRightContextContentTab(tab) ? tab : RIGHT_INSPECTOR_RAIL_FALLBACK_TAB
}

export function rightInspectorRailTabActive(tab: string, activeTab: string) {
  return tab === activeTab
}

export function rightInspectorRailTitle(label: string, detail = '') {
  return detail ? `${label} · ${detail}` : label
}

function RightInspectorRail() {
  const { t } = useTranslation()
  const shortcuts = useShortcutConfig()
  const sidebarTab = useSettingsStore((s) => s.sidebarTab)
  const openWorkbenchPanel = useSettingsStore((s) => s.openWorkbenchPanel)
  const activeTab = resolveRightInspectorRailTab(sidebarTab)
  const commandShortcut = useMemo(() => formatShortcut(shortcuts.commandCenter), [shortcuts.commandCenter])

  const openTab = useCallback((tab: string) => {
    openWorkbenchPanel(tab)
    document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab } }))
  }, [openWorkbenchPanel])

  const openCommandCenter = useCallback(() => {
    document.dispatchEvent(new CustomEvent('alaric-open-command-center'))
  }, [])

  const tabActions = useMemo(() => [
    { id: 'expand', tab: activeTab, icon: PanelRight, label: t('context.expandInspector') },
    { id: 'changes', tab: 'changes', icon: GitBranch, label: t('context.changes') },
    { id: 'diagnostics', tab: 'diagnostics', icon: Bug, label: t('context.validate') },
    { id: 'snapshot', tab: 'snapshot', icon: FileText, label: t('inspector.snapshot') },
    { id: 'workspace', tab: 'workspace', icon: FolderOpen, label: t('sidebar.fileBrowser') },
  ], [activeTab, t])

  const commandTitle = rightInspectorRailTitle(t('context.commands'), commandShortcut)

  return (
    <aside
      className="w-11 shrink-0 border-l"
      aria-label={t('context.collapsedInspector')}
      style={{
        background: 'color-mix(in srgb, var(--bg2) 82%, transparent)',
        borderColor: 'var(--border)',
      }}
    >
      <div className="flex h-full flex-col items-center gap-1 px-1 py-2">
        {tabActions.map(({ id, tab, icon: Icon, label }, index) => {
          const active = id !== 'expand' && rightInspectorRailTabActive(tab, activeTab)
          const title = id === 'expand' ? label : rightInspectorRailTitle(label, t('context.expandInspector'))
          return (
            <div key={id} className="flex flex-col items-center gap-1">
              {index === 1 && <div className="h-px w-6" style={{ background: 'color-mix(in srgb, var(--border) 62%, transparent)' }} />}
              <button
                type="button"
                onClick={() => openTab(tab)}
                title={title}
                aria-label={title}
                aria-pressed={active}
                className="ui-icon-button ui-focus-ring !min-h-9 !min-w-9 border transition-[background-color,border-color,color,transform] hover:bg-[var(--bg3)] active:scale-[0.96]"
                style={{
                  background: active ? 'var(--bg3)' : 'transparent',
                  borderColor: active ? 'color-mix(in srgb, var(--accent) 54%, transparent)' : 'transparent',
                  color: active ? 'var(--accent)' : 'var(--text2)',
                }}
              >
                <Icon size={15} />
              </button>
            </div>
          )
        })}

        <div className="mt-auto">
          <button
            type="button"
            onClick={openCommandCenter}
            title={commandTitle}
            aria-label={commandTitle}
            className="ui-icon-button ui-focus-ring !min-h-9 !min-w-9 border border-transparent transition-[background-color,border-color,color,transform] hover:bg-[var(--bg3)] active:scale-[0.96]"
            style={{ color: 'var(--text2)' }}
          >
            <Search size={15} />
          </button>
        </div>
      </div>
    </aside>
  )
}

export default memo(RightInspectorRail)
