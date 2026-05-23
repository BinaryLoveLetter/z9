import { useEffect, useState } from 'react'
import { Bot, CheckCircle, ClipboardCheck, Eye, GitBranch, Play, Target } from 'lucide-react'
import { api } from '../../services/api'
import { useSettingsStore } from '../../store/settingsStore'
import { useSessionStore } from '../../store/sessionStore'
import type { ReleaseChecklistResponse, ReleaseRun } from '../../types/release'

interface GoalInfo {
  id: string
  title: string
  status: string
  steps_total: number
  steps_done: number
}

interface StatusInfo {
  goals?: GoalInfo[]
  git?: { dirty: number; staged: number; untracked: number }
  vision?: {
    enabled: boolean
    native_vision: boolean
    adapter_vision: boolean
    local_fallback: boolean
    supports_images: boolean
    status: string
  }
}

interface FlowStep {
  id: string
  title: string
  detail: string
  tab: string
  done: boolean
}

export default function TaskFlowTab() {
  const setSidebarTab = useSettingsStore((s) => s.setSidebarTab)
  const sid = useSessionStore((s) => s.currentSessionId) || ''
  const [status, setStatus] = useState<StatusInfo | null>(null)
  const [releaseRuns, setReleaseRuns] = useState<ReleaseRun[]>([])

  useEffect(() => {
    const timer = setTimeout(() => {
      api.get<StatusInfo>(`/status${sid ? `?session_id=${encodeURIComponent(sid)}` : ''}`)
        .then(setStatus)
        .catch(() => {})
      api.get<ReleaseChecklistResponse>('/release/checklist')
        .then((data) => setReleaseRuns(data.checklist?.runs || []))
        .catch(() => {})
    }, 0)
    return () => clearTimeout(timer)
  }, [sid])

  const activeGoal = status?.goals?.find((goal) => goal.status === 'running' || goal.status === 'active')
  const latestGoal = activeGoal || status?.goals?.[0]
  const dirtyCount = (status?.git?.dirty || 0) + (status?.git?.staged || 0) + (status?.git?.untracked || 0)
  const releasePassed = releaseRuns.length > 0 && releaseRuns.every((run) => run.status === 'passed' || run.status === 'skipped')
  const visionReady = !!status?.vision && status.vision.enabled && (status.vision.native_vision || status.vision.adapter_vision || status.vision.supports_images || status.vision.local_fallback)

  const steps: FlowStep[] = [
    {
      id: 'plan',
      title: '计划任务',
      detail: latestGoal ? `${latestGoal.title || latestGoal.id}：${latestGoal.steps_done || 0}/${latestGoal.steps_total || 0}` : '用 /goal 创建目标，或先让 Agent 生成执行计划。',
      tab: 'goal',
      done: !!latestGoal,
    },
    {
      id: 'run',
      title: '执行与并行 Agent',
      detail: '查看 Agent 线程、工作树、工具调用和运行结果。',
      tab: 'agents',
      done: !!activeGoal,
    },
    {
      id: 'verify',
      title: '验证构建与测试',
      detail: releasePassed ? '最近 release checklist 已通过或跳过。' : '运行 release checklist、诊断、测试和健康检查。',
      tab: 'diagnostics',
      done: releasePassed,
    },
    {
      id: 'visual',
      title: '视觉验证',
      detail: visionReady ? status?.vision?.status || '视觉能力可用。' : '配置视觉模型或使用本地 fallback 后再做截图分析。',
      tab: 'diagnostics',
      done: visionReady,
    },
    {
      id: 'review',
      title: '审查变更',
      detail: dirtyCount > 0 ? `当前有 ${dirtyCount} 个 Git 变更项，进入变更面板审查。` : '暂无 Git 变更，完成执行后在这里审查 diff。',
      tab: 'changes',
      done: dirtyCount > 0,
    },
    {
      id: 'report',
      title: '复盘与提交',
      detail: '生成工作报告、PR 描述或提交前摘要。',
      tab: 'review',
      done: false,
    },
  ]

  return (
    <div className="p-2 space-y-2">
      <div>
        <div className="text-xs font-medium" style={{ color: 'var(--text)' }}>任务闭环</div>
        <div className="text-xs mt-1" style={{ color: 'var(--text2)' }}>
          按计划、执行、验证、视觉检查、审查和复盘的顺序完成一次本地 Codex-style 任务。
        </div>
      </div>

      <div className="space-y-1.5">
        {steps.map((step, index) => {
          const Icon = iconForStep(step.id)
          return (
            <button
              key={step.id}
              onClick={() => setSidebarTab(step.tab)}
              className="w-full text-left rounded-lg p-2 transition-colors hover:opacity-90"
              style={{ background: 'var(--bg3)' }}
            >
              <div className="flex items-start gap-2">
                <div
                  className="w-5 h-5 rounded-full flex items-center justify-center shrink-0 text-xs"
                  style={{ background: step.done ? 'var(--green)' : 'var(--bg)', color: step.done ? '#fff' : 'var(--text2)' }}
                >
                  {step.done ? <CheckCircle size={12} /> : index + 1}
                </div>
                <div className="flex-1 min-w-0">
                  <div className="flex items-center gap-1.5 text-xs font-medium" style={{ color: 'var(--text)' }}>
                    <Icon size={12} />
                    {step.title}
                  </div>
                  <div className="text-xs mt-0.5" style={{ color: 'var(--text2)' }}>{step.detail}</div>
                </div>
              </div>
            </button>
          )
        })}
      </div>
    </div>
  )
}

function iconForStep(id: string) {
  switch (id) {
    case 'plan': return Target
    case 'run': return Bot
    case 'verify': return Play
    case 'visual': return Eye
    case 'review': return GitBranch
    default: return ClipboardCheck
  }
}
