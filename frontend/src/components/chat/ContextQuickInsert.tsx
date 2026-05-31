import { CheckCircle2, ClipboardList, Route, ShieldCheck } from 'lucide-react'
import { useChatStore } from '../../store/chatStore'
import { useTranslation } from '../../i18n'
import { appendContextSnippet, contextQuickInsertItems, type ContextQuickInsertKind } from './contextInsertModel'

const icons: Record<ContextQuickInsertKind, typeof ClipboardList> = {
  progress: ClipboardList,
  rules: ShieldCheck,
  plan: Route,
  validation: CheckCircle2,
}

export default function ContextQuickInsert() {
  const { t } = useTranslation()
  const input = useChatStore((s) => s.input)
  const setInput = useChatStore((s) => s.setInput)
  const running = useChatStore((s) => s.running)

  return (
    <div className="flex items-center gap-1.5 overflow-x-auto px-3 py-1.5" style={{ borderTop: '1px solid var(--border)' }}>
      <span className="shrink-0 text-xs" style={{ color: 'var(--text2)', fontSize: '10px' }}>
        {t('contextInsert.label')}
      </span>
      {contextQuickInsertItems.map((item) => {
        const Icon = icons[item.kind]
        return (
          <button
            key={item.kind}
            type="button"
            disabled={running}
            onClick={() => {
              setInput(appendContextSnippet(input, t(item.promptKey)))
              document.dispatchEvent(new CustomEvent('alaric-focus-input'))
            }}
            className="flex shrink-0 items-center gap-1 rounded-full px-2 py-0.5 text-xs transition-colors hover:opacity-80 disabled:opacity-50"
            style={{ background: 'var(--bg3)', color: 'var(--text2)', fontSize: '10px' }}
          >
            <Icon size={9} />
            {t(item.labelKey)}
          </button>
        )
      })}
    </div>
  )
}
