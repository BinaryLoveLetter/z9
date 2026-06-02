import { memo, useCallback, useMemo } from 'react'
import type { MouseEvent } from 'react'
import { X, Circle } from 'lucide-react'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { appConfirm } from '../common/AppDialog'
import { useTranslation } from '../../i18n'

interface TabButtonProps {
  active: boolean
  closeFileTitle: string
  closeTitle: string
  closeUnsavedConfirm: string
  closeUnsavedTitle: string
  filename: string
  onActivate: (filename: string) => void
  onClose: (filename: string) => void
  saved: boolean
}

const TabButton = memo(function TabButton({
  active,
  closeFileTitle,
  closeTitle,
  closeUnsavedConfirm,
  closeUnsavedTitle,
  filename,
  onActivate,
  onClose,
  saved,
}: TabButtonProps) {
  const handleActivate = useCallback(() => onActivate(filename), [filename, onActivate])
  const handleClose = useCallback(async (event: MouseEvent<HTMLSpanElement>) => {
    event.stopPropagation()
    if (!saved && !(await appConfirm(template(closeUnsavedConfirm, { filename }), closeFileTitle))) return
    onClose(filename)
  }, [closeFileTitle, closeUnsavedConfirm, filename, onClose, saved])

  return (
    <button
      onClick={handleActivate}
      className="flex items-center gap-1.5 px-3 py-1.5 text-xs border-r whitespace-nowrap transition-colors shrink-0 max-w-[180px]"
      style={{
        background: active ? 'var(--bg)' : 'transparent',
        color: active ? 'var(--text)' : 'var(--text2)',
        borderColor: 'var(--border)',
        borderBottom: active ? '2px solid var(--accent)' : '2px solid transparent',
      }}
    >
      {!saved && (
        <Circle size={8} fill="var(--text2)" color="var(--text2)" />
      )}
      <span className="truncate">{filename}</span>
      <span
        className="ml-1 rounded p-0.5 hover:opacity-80"
        title={saved ? closeTitle : closeUnsavedTitle}
        onClick={handleClose}
      >
        <X size={10} />
      </span>
    </button>
  )
})

function TabBar() {
  const { t } = useTranslation()
  const openTabs = useWorkspaceStore((s) => s.openTabs)
  const activeTab = useWorkspaceStore((s) => s.activeTab)
  const closeTab = useWorkspaceStore((s) => s.closeTab)
  const activateTab = useWorkspaceStore((s) => s.activateTab)
  const tabs = useMemo(
    () => Object.entries(openTabs).map(([filename, tab]) => ({ filename, saved: tab.saved })),
    [openTabs],
  )
  const closeTitle = t('editor.close')
  const closeUnsavedTitle = t('editor.closeUnsavedTooltip')
  const closeUnsavedConfirm = t('editor.closeUnsavedConfirm')
  const closeFileTitle = t('editor.closeFile')

  if (tabs.length === 0) return null

  return (
    <div className="flex items-center border-b overflow-x-auto shrink-0" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      {tabs.map(({ filename, saved }) => (
        <TabButton
          key={filename}
          active={filename === activeTab}
          closeFileTitle={closeFileTitle}
          closeTitle={closeTitle}
          closeUnsavedConfirm={closeUnsavedConfirm}
          closeUnsavedTitle={closeUnsavedTitle}
          filename={filename}
          onActivate={activateTab}
          onClose={closeTab}
          saved={saved}
        />
      ))}
    </div>
  )
}

export default memo(TabBar)

function template(value: string, replacements: Record<string, string>) {
  return Object.entries(replacements).reduce((text, [key, replacement]) => text.replace(`{${key}}`, replacement), value)
}
