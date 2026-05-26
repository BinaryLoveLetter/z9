import { X, Circle } from 'lucide-react'
import { useWorkspaceStore } from '../../store/workspaceStore'
import { appConfirm } from '../common/AppDialog'
import { useTranslation } from '../../i18n'

export default function TabBar() {
  const { t } = useTranslation()
  const { openTabs, activeTab, closeTab, activateTab } = useWorkspaceStore()
  const tabs = Object.entries(openTabs)

  if (tabs.length === 0) return null

  return (
    <div className="flex items-center border-b overflow-x-auto shrink-0" style={{ background: 'var(--bg2)', borderColor: 'var(--border)' }}>
      {tabs.map(([filename, { saved }]) => (
        <button
          key={filename}
          onClick={() => activateTab(filename)}
          className="flex items-center gap-1.5 px-3 py-1.5 text-xs border-r whitespace-nowrap transition-colors shrink-0 max-w-[180px]"
          style={{
            background: filename === activeTab ? 'var(--bg)' : 'transparent',
            color: filename === activeTab ? 'var(--text)' : 'var(--text2)',
            borderColor: 'var(--border)',
            borderBottom: filename === activeTab ? '2px solid var(--accent)' : '2px solid transparent',
          }}
        >
          {!saved && (
            <Circle size={8} fill="var(--text2)" color="var(--text2)" />
          )}
          <span className="truncate">{filename}</span>
          <span
            className="ml-1 rounded p-0.5 hover:opacity-80"
            title={saved ? t('editor.close') : t('editor.closeUnsavedTooltip')}
            onClick={async (e) => {
              e.stopPropagation()
              if (!saved && !(await appConfirm(template(t('editor.closeUnsavedConfirm'), { filename }), t('editor.closeFile')))) return
              closeTab(filename)
            }}
          >
            <X size={10} />
          </span>
        </button>
      ))}
    </div>
  )
}

function template(value: string, replacements: Record<string, string>) {
  return Object.entries(replacements).reduce((text, [key, replacement]) => text.replace(`{${key}}`, replacement), value)
}
