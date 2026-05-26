import type { HealthData, HealthSummary, ReleaseSummary } from './healthTypes'
import type { ReleaseRun } from '../../types/release'
import type { TranslationKey } from '../../i18n'

type Translate = (key: TranslationKey, fallback?: string) => string

export function buildHealthSummary(data: HealthData | null, release: ReleaseSummary, t: Translate): HealthSummary {
  const lspErrors = data?.lsp?.error_count || 0
  const lspWarnings = data?.lsp?.warning_count || 0
  const gitDirty = gitDirtyCount(data?.git)
  const releasePenalty = release.failed > 0 ? 12 : release.pending > 0 ? 4 : 0
  const score = Math.max(0, 100 - lspErrors * 15 - lspWarnings * 3 - gitDirty * 5 - releasePenalty)
  const grade = score >= 90 ? 'A' : score >= 70 ? 'B' : score >= 50 ? 'C' : 'D'
  const color = grade === 'A' ? 'var(--green)' : grade === 'B' ? 'var(--accent)' : grade === 'C' ? 'var(--orange)' : 'var(--red)'
  const label = grade === 'A' ? t('health.scoreLabel.ok') : grade === 'B' ? t('health.scoreLabel.usable') : grade === 'C' ? t('health.scoreLabel.attention') : t('health.scoreLabel.risky')

  const signals = [
    { label: t('health.signal.lspErrors'), value: `${lspErrors}`, color: lspErrors > 0 ? 'var(--red)' : 'var(--green)' },
    { label: t('health.signal.lspWarnings'), value: `${lspWarnings}`, color: lspWarnings > 0 ? 'var(--orange)' : 'var(--green)' },
    { label: t('health.signal.gitChanges'), value: `${gitDirty}`, color: gitDirty > 0 ? 'var(--orange)' : 'var(--green)' },
    { label: t('health.signal.releaseChecks'), value: release.overall, color: release.failed > 0 ? 'var(--red)' : 'var(--text2)' },
  ]

  const nextStep = buildNextStep(data, release, t)

  return { score, grade, color, label, signals, nextStep }
}

export function buildNextStep(data: HealthData | null, release: ReleaseSummary, t: Translate): string {
  if (release.failed > 0) return t('health.next.releaseFailed')
  if ((data?.lsp?.error_count || 0) > 0) return t('health.next.lspErrors')
  if (gitDirtyCount(data?.git) > 0) return t('health.next.gitDirty')
  if (release.pending > 0) return t('health.next.releasePending')
  if (data?.vision?.enabled && !data.vision.supports_images) return t('health.next.visionIncomplete')
  if (data?.desktop && !data.desktop.available) return t('health.next.desktopUnavailable')
  return t('health.next.stable')
}

export function buildReleaseSummary(runs: ReleaseRun[], t: Translate): ReleaseSummary {
  const summary = runs.reduce<ReleaseSummary>((acc, run) => {
    acc.total += 1
    acc[run.status] += 1
    return acc
  }, { total: 0, pending: 0, running: 0, passed: 0, failed: 0, skipped: 0, overall: t('health.release.none') })
  summary.overall = summary.total === 0
    ? t('health.release.none')
    : summary.failed > 0
      ? t('health.release.failed')
      : summary.running > 0
        ? t('health.release.running')
        : summary.pending > 0
          ? t('health.release.pending')
        : summary.skipped > 0
          ? t('health.release.skipped')
          : t('health.release.passed')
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
