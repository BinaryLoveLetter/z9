import type { HealthData, HealthSummary, ReleaseSummary } from './healthTypes'
import type { ReleaseRun } from '../../types/release'

export function buildHealthSummary(data: HealthData | null, release: ReleaseSummary): HealthSummary {
  const lspErrors = data?.lsp?.error_count || 0
  const lspWarnings = data?.lsp?.warning_count || 0
  const gitDirty = gitDirtyCount(data?.git)
  const releasePenalty = release.failed > 0 ? 12 : release.pending > 0 ? 4 : 0
  const score = Math.max(0, 100 - lspErrors * 15 - lspWarnings * 3 - gitDirty * 5 - releasePenalty)
  const grade = score >= 90 ? 'A' : score >= 70 ? 'B' : score >= 50 ? 'C' : 'D'
  const color = grade === 'A' ? 'var(--green)' : grade === 'B' ? 'var(--accent)' : grade === 'C' ? 'var(--orange)' : 'var(--red)'
  const label = grade === 'A' ? '状态良好' : grade === 'B' ? '可用但有待整理' : grade === 'C' ? '需要关注' : '存在明显风险'

  const signals = [
    { label: 'LSP 错误', value: `${lspErrors}`, color: lspErrors > 0 ? 'var(--red)' : 'var(--green)' },
    { label: 'LSP 警告', value: `${lspWarnings}`, color: lspWarnings > 0 ? 'var(--orange)' : 'var(--green)' },
    { label: 'Git 变更', value: `${gitDirty}`, color: gitDirty > 0 ? 'var(--orange)' : 'var(--green)' },
    { label: '发布检查', value: release.overall, color: release.failed > 0 ? 'var(--red)' : 'var(--text2)' },
  ]

  const nextStep = buildNextStep(data, release)

  return { score, grade, color, label, signals, nextStep }
}

export function buildNextStep(data: HealthData | null, release: ReleaseSummary): string {
  if (release.failed > 0) return '先处理失败的发布检查，再回看变更和诊断。'
  if ((data?.lsp?.error_count || 0) > 0) return '先修复 LSP 错误，再检查相关文件的变更是否闭环。'
  if (gitDirtyCount(data?.git) > 0) return '当前还有未提交变更，建议先检查 diff 再决定是否采纳。'
  if (release.pending > 0) return '还有未运行的发布检查，建议先补齐验证再看最终结论。'
  if (data?.vision?.enabled && !data.vision.supports_images) return '视觉能力未完全接通，建议确认图片输入或适配器配置。'
  if (data?.desktop && !data.desktop.available) return '桌面能力未就绪，若需要桌面操作先确认平台与权限。'
  return '当前状态稳定，可以继续做最终人工复核。'
}

export function buildReleaseSummary(runs: ReleaseRun[]): ReleaseSummary {
  const summary = runs.reduce<ReleaseSummary>((acc, run) => {
    acc.total += 1
    acc[run.status] += 1
    return acc
  }, { total: 0, pending: 0, running: 0, passed: 0, failed: 0, skipped: 0, overall: '暂无' })
  summary.overall = summary.total === 0
    ? '暂无'
    : summary.failed > 0
      ? '失败'
      : summary.running > 0
        ? '进行中'
        : summary.pending > 0
          ? '待运行'
        : summary.skipped > 0
          ? '部分跳过'
          : '全部通过'
  return summary
}

export function gitDirtyCount(git?: HealthData['git']): number {
  return git?.dirty ?? git?.dirty_files ?? 0
}

export function gitStagedCount(git?: HealthData['git']): number {
  return git?.staged ?? git?.staged_files ?? 0
}

export function gitUntrackedCount(git?: HealthData['git']): number {
  return git?.untracked ?? git?.untracked_files ?? 0
}
