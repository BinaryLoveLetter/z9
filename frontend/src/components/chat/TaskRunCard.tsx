import { memo, useEffect, useMemo, useState } from 'react'
import { Activity, CheckCircle2, ChevronDown, ChevronRight, Circle, Clock3, FileText, Info, LoaderCircle, OctagonX, Square, Wrench } from 'lucide-react'
import type { ChatMessage } from '../../store/chatStore'
import type { ChatAction } from '../../store/chatStore'
import { useTranslation } from '../../i18n'
import { useSettingsStore } from '../../store/settingsStore'
import { buildRunSteps, summarizeToolResult, type RunStep } from './runPresentation'

interface TaskRunCardProps {
  messages: ChatMessage[]
  running: boolean
  taskTitle?: string
}

function TaskRunCard({ messages, running, taskTitle }: TaskRunCardProps) {
  const { t } = useTranslation()
  const openWorkbenchPanel = useSettingsStore((s) => s.openWorkbenchPanel)
  const isMobile = useSettingsStore((s) => s.isMobile)
  const setMobileInspectorOpen = useSettingsStore((s) => s.setMobileInspectorOpen)
  const latestRunStatus = [...messages].reverse().find((message) => message.runStatus)?.runStatus?.toLowerCase() || ''
  const isStopped = latestRunStatus === 'aborted' || latestRunStatus === 'cancelled'
  const isTerminal = ['done', 'completed', 'failed', 'aborted', 'cancelled'].includes(latestRunStatus)
  const isActive = running && !isTerminal
  const steps = useMemo(() => buildRunSteps(messages, isActive), [isActive, messages])
  const toolSteps = useMemo(() => steps.filter((step) => step.toolName), [steps])
  const evidenceImages = useMemo(() => messages.flatMap((message) => (
    (message.images || [])
      .filter((image) => image.url.trim())
      .map((image, index) => ({
        id: `${message.id}-evidence-${index}`,
        image,
        alt: image.name || `${message.toolName || 'tool'} evidence ${index + 1}`,
      }))
  )), [messages])
  const hasFailure = latestRunStatus === 'failed'
  const [expanded, setExpanded] = useState(hasFailure)
  const timestamps = useMemo(() => messages.map((message) => message.timestamp).filter((value): value is number => Boolean(value)), [messages])
  const startedAt = timestamps.length > 0 ? Math.min(...timestamps) : undefined
  const finishedAt = timestamps.length > 0 ? Math.max(...timestamps) : undefined
  const [now, setNow] = useState(0)
  const finalReport = useMemo(() => {
    if (isActive) return ''
    const report = [...messages].reverse().find((message) => (
      message.role === 'system' &&
      message.runStatus &&
      TERMINAL_RUN_STATUSES.has(message.runStatus.toLowerCase()) &&
      message.content.trim()
    ))
    return report ? firstReportLine(report.content) : ''
  }, [isActive, messages])
  const quickActions = useMemo(() => visibleRunActions(messages), [messages])

  useEffect(() => {
    if (!isActive) return
    const timer = window.setInterval(() => setNow(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [isActive])

  if (steps.length === 0) return null

  const currentStep = [...steps].reverse().find((step) => step.status === 'running') || steps.at(-1)
  const currentTool = currentStep?.toolName ? currentStep : [...toolSteps].reverse().at(0)
  const completedCount = steps.filter((step) => step.status === 'completed' || step.status === 'info').length
  const title = isActive
    ? t('runCard.runningTitle')
    : hasFailure
      ? t('runCard.failedTitle')
      : isStopped
        ? t('runCard.statusAborted')
        : t('runCard.completedTitle')
  const elapsedEnd = isActive ? (now || finishedAt) : finishedAt
  const elapsed = startedAt && elapsedEnd ? formatDuration(Math.max(0, elapsedEnd - startedAt)) : ''
  const activeStage = isTerminal
    ? 3
    : latestRunStatus === 'planning'
      ? 0
      : latestRunStatus === 'validating' || looksLikeValidation(currentStep?.label || '')
        ? 2
        : 1

  const openAction = (tab: string) => {
    openWorkbenchPanel(tab)
    document.dispatchEvent(new CustomEvent('alaric-open-context-tab', { detail: { tab } }))
    if (tab === 'diagnostics') {
      window.setTimeout(() => {
        window.dispatchEvent(new CustomEvent('alaric-refresh-health'))
      }, 0)
    }
    if (isMobile) setMobileInspectorOpen(true)
  }

  return (
    <article className="taskrun-card animate-fade-in" aria-labelledby={`run-card-${messages[0]?.id}`}>
      <div className="taskrun-card-summary">
        <RunStatusIcon running={isActive} failed={hasFailure} stopped={isStopped} />
        <div className="taskrun-card-copy" aria-live="polite">
          <div className="taskrun-card-title-row">
            <h2 id={`run-card-${messages[0]?.id}`} className="taskrun-card-title">{title}</h2>
            {elapsed && <span className="taskrun-card-time">{elapsed}</span>}
          </div>
          <div className="taskrun-card-current">
            {currentStep ? t('runCard.currentStep', { step: currentStep.label }) : taskTitle}
          </div>
          <div className="taskrun-card-telemetry" aria-label={t('runCard.telemetry')}>
            {elapsed && (
              <span className="taskrun-card-chip">
                <Clock3 size={11} />
                <span>{elapsed}</span>
              </span>
            )}
            {currentTool?.toolName && (
              <span className="taskrun-card-chip taskrun-card-chip-strong" title={currentTool.toolName}>
                <Wrench size={11} />
                <span>{currentTool.toolName}</span>
              </span>
            )}
            {toolSteps.length > 0 && (
              <span className="taskrun-card-chip">
                <Activity size={11} />
                <span>{t('runCard.toolCalls', { count: toolSteps.length })}</span>
              </span>
            )}
            <span className="taskrun-card-progress-copy">{t('runCard.completedSteps', { count: completedCount })}</span>
            {quickActions.map((action) => (
              <button
                key={action.tab}
                type="button"
                className="taskrun-card-link ui-focus-ring"
                title={t('runCard.openAction', { label: action.label })}
                onClick={() => openAction(action.tab)}
              >
                {action.tab === 'agents' ? <Activity size={11} /> : <FileText size={11} />}
                <span>{action.label}</span>
              </button>
            ))}
          </div>
          {finalReport && (
            <div className="taskrun-card-report">
              <FileText size={12} />
              <span>{finalReport}</span>
            </div>
          )}
        </div>
        <div className="taskrun-card-actions">
          {isActive && (
            <button
              type="button"
              className="taskrun-card-stop ui-focus-ring"
              onClick={() => document.dispatchEvent(new CustomEvent('alaric-abort-task'))}
            >
              <Square size={10} fill="currentColor" />
              <span>{t('runCard.stop')}</span>
            </button>
          )}
          <button
            type="button"
            aria-expanded={expanded}
            aria-label={t(expanded ? 'runCard.collapse' : 'runCard.expand')}
            title={t(expanded ? 'runCard.collapse' : 'runCard.expand')}
            className="taskrun-card-toggle ui-icon-button ui-focus-ring"
            onClick={() => setExpanded((value) => !value)}
          >
            {expanded ? <ChevronDown size={15} /> : <ChevronRight size={15} />}
          </button>
        </div>
      </div>

      {expanded && (
        <div className="taskrun-card-details">
          <ol className="taskrun-card-stages" aria-label={t('runCard.completedTitle')}>
            {[
              t('runCard.stageUnderstand'),
              t('runCard.stageExecute'),
              t('runCard.stageVerify'),
              t('runCard.stageComplete'),
            ].map((label, index) => (
              <li key={label} data-state={index < activeStage ? 'done' : index === activeStage ? 'active' : 'pending'}>
                <span>{index < activeStage ? <CheckCircle2 size={12} /> : <Circle size={12} />}</span>
                <span>{label}</span>
              </li>
            ))}
          </ol>

          <div className="taskrun-card-timeline">
            {steps.map((step) => <RunStepRow key={step.id} step={step} />)}
          </div>

          {evidenceImages.length > 0 && (
            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2" aria-label={t('collaboration.sourceImage')}>
              {evidenceImages.map(({ id, image, alt }) => (
                <img
                  key={id}
                  src={image.url}
                  alt={alt}
                  loading="lazy"
                  className="max-h-56 w-full rounded border object-contain"
                  style={{ borderColor: 'var(--border)', background: 'var(--bg)' }}
                />
              ))}
            </div>
          )}

          {toolSteps.length > 0 && (
            <details className="taskrun-card-technical">
              <summary>{t('runCard.technicalDetails')}</summary>
              <div>
                {toolSteps.map((step) => (
                  <div key={`technical-${step.id}`} className="taskrun-card-technical-row">
                    <code>{step.toolName}</code>
                    {step.input && <pre>{safeInputPreview(step.input)}</pre>}
                    {step.result && <p>{summarizeToolResult(step.result, 360)}</p>}
                  </div>
                ))}
              </div>
            </details>
          )}
        </div>
      )}
    </article>
  )
}

const TERMINAL_RUN_STATUSES = new Set(['done', 'completed', 'failed', 'aborted', 'cancelled'])

function visibleRunActions(messages: ChatMessage[]): ChatAction[] {
  const tabs = new Map<string, string>()
  for (const message of messages) {
    for (const action of message.actions || []) {
      if (!action.tab || tabs.has(action.tab)) continue
      tabs.set(action.tab, action.label)
    }
  }
  return ['agents', 'events', 'diagnostics', 'changes']
    .filter((tab) => tabs.has(tab))
    .slice(0, 3)
    .map((tab) => ({ tab, label: tabs.get(tab) || tab }))
}

function firstReportLine(content: string): string {
  const line = content.split('\n').map((item) => item.trim()).find(Boolean) || ''
  return line.length > 128 ? `${line.slice(0, 128)}…` : line
}

function RunStatusIcon({ running, failed, stopped }: { running: boolean; failed: boolean; stopped: boolean }) {
  if (running) return <LoaderCircle className="taskrun-card-status is-running" size={18} />
  if (failed) return <OctagonX className="taskrun-card-status is-failed" size={18} />
  if (stopped) return <Square className="taskrun-card-status is-stopped" size={16} />
  return <CheckCircle2 className="taskrun-card-status is-complete" size={18} />
}

const RunStepRow = memo(function RunStepRow({ step }: { step: RunStep }) {
  const Icon = step.status === 'running'
    ? LoaderCircle
    : step.status === 'failed'
      ? OctagonX
      : step.status === 'info'
        ? Info
        : CheckCircle2
  return (
    <div className="task-run-step" data-status={step.status}>
      <Icon size={13} className={step.status === 'running' ? 'animate-spin' : ''} />
      <span>{step.label}</span>
      {step.result && <span className="task-run-step-result">{summarizeToolResult(step.result, 72)}</span>}
    </div>
  )
})

function formatDuration(milliseconds: number): string {
  const totalSeconds = Math.floor(milliseconds / 1000)
  const minutes = Math.floor(totalSeconds / 60)
  const seconds = totalSeconds % 60
  return minutes > 0 ? `${minutes}:${String(seconds).padStart(2, '0')}` : `${seconds}s`
}

function looksLikeValidation(label: string): boolean {
  return /核对|验证|检查|test|lint|build/i.test(label)
}

function safeInputPreview(input: Record<string, unknown>): string {
  const value = JSON.stringify(input, (key, item) => {
    if (/token|secret|password|cookie|authorization|api.?key/i.test(key)) return '[已隐藏]'
    if (typeof item === 'string' && /^https?:\/\//i.test(item)) {
      try {
        const url = new URL(item)
        return `${url.origin}${url.pathname}`
      } catch {
        return '网页地址'
      }
    }
    return item
  }, 2)
  return value.length > 800 ? `${value.slice(0, 800)}\n…` : value
}

export default memo(TaskRunCard)
