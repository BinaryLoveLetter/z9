import { CheckCircle2, ClipboardList, Route, ShieldCheck } from 'lucide-react'
import { memo, useCallback, useMemo } from 'react'
import { useChatStore } from '../../store/chatStore'
import { useTranslation } from '../../i18n'
import { appendContextSnippet, contextQuickInsertItems, type ContextQuickInsertKind } from './contextInsertModel'

const icons: Record<ContextQuickInsertKind, typeof ClipboardList> = {
  progress: ClipboardList,
  rules: ShieldCheck,
  plan: Route,
  validation: CheckCircle2,
}

function ContextQuickInsert() {
  const { t } = useTranslation()
  const setInput = useChatStore((s) => s.setInput)
  const running = useChatStore((s) => s.running)
  const quickInsertButtons = useMemo(() => contextQuickInsertItems.map((item) => ({
    kind: item.kind,
    Icon: icons[item.kind],
    label: t(item.labelKey),
    prompt: t(item.promptKey),
  })), [t])

  const insertContext = useCallback((prompt: string) => {
    const input = useChatStore.getState().input
    setInput(appendContextSnippet(input, prompt))
    document.dispatchEvent(new CustomEvent('alaric-focus-input'))
  }, [setInput])

  return (
    <div className="hidden items-center gap-1.5 overflow-x-auto px-3 py-0.5 sm:flex" style={{ borderTop: '1px solid var(--border)' }}>
      <span className="hidden shrink-0 text-xs sm:inline" style={{ color: 'var(--text2)', fontSize: '10px' }}>
        {t('contextInsert.label')}
      </span>
      {quickInsertButtons.map((item) => (
        <QuickInsertButton
          key={item.kind}
          Icon={item.Icon}
          label={item.label}
          prompt={item.prompt}
          disabled={running}
          onInsert={insertContext}
        />
      ))}
    </div>
  )
}

export default memo(ContextQuickInsert)

const QuickInsertButton = memo(function QuickInsertButton({
  Icon,
  label,
  prompt,
  disabled,
  onInsert,
}: {
  Icon: typeof ClipboardList
  label: string
  prompt: string
  disabled: boolean
  onInsert: (prompt: string) => void
}) {
  return (
    <button
      type="button"
      disabled={disabled}
      aria-label={label}
      onClick={() => onInsert(prompt)}
      title={label}
      className="ui-focus-ring flex min-h-6 shrink-0 items-center gap-1 rounded-md px-2 py-0.5 text-xs transition-colors hover:bg-[var(--bg3)] disabled:opacity-50"
      style={{ background: 'var(--bg3)', color: 'var(--text2)', fontSize: '10px' }}
    >
      <Icon size={9} />
      <span className="hidden sm:inline">{label}</span>
    </button>
  )
})
