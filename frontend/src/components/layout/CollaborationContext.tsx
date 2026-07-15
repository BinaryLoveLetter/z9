import { memo, useMemo, useState } from 'react'
import { FileSearch, Globe2, Image, Layers3, X } from 'lucide-react'
import { useChatStore, type ChatMessage } from '../../store/chatStore'
import { useSettingsStore } from '../../store/settingsStore'
import { useTranslation, type TranslationKey } from '../../i18n'
import { humanizeToolStep, summarizeToolResult } from '../chat/runPresentation'

export type CollaborationEvidenceKind = 'page' | 'image' | 'result'

export interface CollaborationEvidenceItem {
  id: string
  kind: CollaborationEvidenceKind
  title: string
  preview: string
  imageUrl?: string
  timestamp?: number
}

const FILTERS: Array<{ id: 'all' | CollaborationEvidenceKind; labelKey: TranslationKey }> = [
  { id: 'all', labelKey: 'collaboration.filterAll' },
  { id: 'page', labelKey: 'collaboration.filterPages' },
  { id: 'image', labelKey: 'collaboration.filterImages' },
]

function CollaborationContext() {
  const { t } = useTranslation()
  const messages = useChatStore((s) => s.messages)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const mobileInspectorOpen = useSettingsStore((s) => s.mobileInspectorOpen)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const toggleCollaborationPanel = useSettingsStore((s) => s.toggleCollaborationPanel)
  const [activeTab, setActiveTab] = useState<'evidence' | 'assets'>('evidence')
  const [filter, setFilter] = useState<'all' | CollaborationEvidenceKind>('all')
  const items = useMemo(() => collectCollaborationEvidence(messages), [messages])
  const visibleItems = useMemo(() => items.filter((item) => {
    if (activeTab === 'assets' && item.kind !== 'image') return false
    return filter === 'all' || item.kind === filter
  }), [activeTab, filter, items])

  const close = () => {
    if (isMobile) setMobileInspectorOpen(false)
    else toggleCollaborationPanel()
  }

  return (
    <aside
      className={`${isMobile ? `mobile-panel right ${mobileInspectorOpen ? 'open' : ''}` : ''} collaboration-context shrink-0 border-l flex flex-col`}
      aria-label={t('collaboration.panelTitle')}
    >
      <header className="collaboration-context-header">
        <div className="min-w-0">
          <h2>{t('collaboration.panelTitle')}</h2>
          <p>{t('collaboration.panelSubtitle')}</p>
        </div>
        <button type="button" onClick={close} className="ui-icon-button ui-focus-ring" aria-label={t('collaboration.closePanel')} title={t('collaboration.closePanel')}>
          <X size={15} />
        </button>
      </header>

      <div className="collaboration-context-tabs" role="tablist" aria-label={t('collaboration.panelTitle')}>
        <button type="button" role="tab" aria-selected={activeTab === 'evidence'} onClick={() => setActiveTab('evidence')}>
          <FileSearch size={13} />
          {t('collaboration.tabEvidence')}
        </button>
        <button type="button" role="tab" aria-selected={activeTab === 'assets'} onClick={() => setActiveTab('assets')}>
          <Layers3 size={13} />
          {t('collaboration.tabAssets')}
        </button>
        <span>{t('collaboration.itemCount', { count: visibleItems.length })}</span>
      </div>

      <div className="collaboration-context-filters" aria-label={t('collaboration.panelTitle')}>
        {FILTERS.map((item) => (
          <button
            key={item.id}
            type="button"
            aria-pressed={filter === item.id}
            onClick={() => setFilter(item.id)}
            className="ui-focus-ring"
          >
            {t(item.labelKey)}
          </button>
        ))}
      </div>

      <div className="collaboration-context-content">
        {visibleItems.length === 0 ? (
          <div className="collaboration-context-empty">
            <div><FileSearch size={19} /></div>
            <h3>{t('collaboration.emptyTitle')}</h3>
            <p>{t('collaboration.emptyDescription')}</p>
          </div>
        ) : (
          <div className="collaboration-evidence-list">
            {visibleItems.map((item) => <EvidenceItem key={item.id} item={item} />)}
          </div>
        )}
      </div>
    </aside>
  )
}

const EvidenceItem = memo(function EvidenceItem({ item }: { item: CollaborationEvidenceItem }) {
  const { t } = useTranslation()
  const Icon = item.kind === 'image' ? Image : item.kind === 'page' ? Globe2 : FileSearch
  const kindKey: TranslationKey = item.kind === 'image'
    ? 'collaboration.sourceImage'
    : item.kind === 'page'
      ? 'collaboration.sourcePage'
      : 'collaboration.sourceResult'
  return (
    <article className="collaboration-evidence-item">
      {item.imageUrl && <img src={item.imageUrl} alt={item.title} />}
      <div className="collaboration-evidence-item-copy">
        <div className="collaboration-evidence-meta">
          <span><Icon size={11} />{t(kindKey)}</span>
          {item.timestamp && <time dateTime={new Date(item.timestamp).toISOString()}>{formatEvidenceTime(item.timestamp)}</time>}
        </div>
        <h3>{item.title}</h3>
        {item.preview && <p>{item.preview}</p>}
      </div>
    </article>
  )
})

export function collectCollaborationEvidence(messages: ChatMessage[]): CollaborationEvidenceItem[] {
  const items: CollaborationEvidenceItem[] = []
  for (const message of messages) {
    message.images?.forEach((image, index) => {
      items.push({
        id: `${message.id}-image-${index}`,
        kind: 'image',
        title: image.name || `图片 ${items.length + 1}`,
        preview: '',
        imageUrl: image.url,
        timestamp: message.timestamp,
      })
    })

    if (message.role !== 'tool_result') continue
    const toolName = message.toolName || 'tool'
    const kind = evidenceKind(toolName)
    items.push({
      id: `${message.id}-result`,
      kind,
      title: humanizeToolStep(toolName),
      preview: summarizeToolResult(message.toolResult || message.content, 150),
      timestamp: message.timestamp,
    })
  }
  return items.reverse()
}

function evidenceKind(toolName: string): CollaborationEvidenceKind {
  if (/screenshot|snapshot|capture|image|vision|ocr/i.test(toolName)) return 'image'
  if (/playwright|browser|navigate|web|search|http/i.test(toolName)) return 'page'
  return 'result'
}

function formatEvidenceTime(timestamp: number): string {
  return new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit' }).format(timestamp)
}

export default memo(CollaborationContext)
