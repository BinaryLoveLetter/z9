import { Shield, ShieldCheck, ShieldAlert, ShieldOff, Eye, Zap } from 'lucide-react'
import { useTranslation, type TranslationKey } from '../../i18n'
import { useSettingsStore } from '../../store/settingsStore'

const modeConfig: Record<string, {
  icon: typeof Shield
  color: string
  labelKey: TranslationKey
  descKey: TranslationKey
}> = {
  default: { icon: Shield, color: 'var(--accent)', labelKey: 'permission.mode.default', descKey: 'permission.mode.defaultDesc' },
  manual: { icon: Shield, color: 'var(--accent)', labelKey: 'permission.mode.default', descKey: 'permission.mode.defaultDesc' },
  plan: { icon: Eye, color: 'var(--blue)', labelKey: 'permission.mode.plan', descKey: 'permission.mode.planDesc' },
  'review-only': { icon: Eye, color: 'var(--blue)', labelKey: 'permission.mode.plan', descKey: 'permission.mode.planDesc' },
  accept_edits: { icon: ShieldCheck, color: 'var(--green)', labelKey: 'permission.mode.acceptEdits', descKey: 'permission.mode.acceptEditsDesc' },
  bypass_permissions: { icon: ShieldOff, color: 'var(--red)', labelKey: 'permission.mode.bypass', descKey: 'permission.mode.bypassDesc' },
  dont_ask: { icon: ShieldAlert, color: 'var(--orange)', labelKey: 'permission.mode.dontAsk', descKey: 'permission.mode.dontAskDesc' },
  auto: { icon: Zap, color: 'var(--purple)', labelKey: 'permission.mode.auto', descKey: 'permission.mode.autoDesc' },
}

export default function PermissionModeIndicator() {
  const { t } = useTranslation()
  const approvalMode = useSettingsStore((s) => s.approvalMode)

  const mode = approvalMode || 'manual'
  const config = modeConfig[mode as keyof typeof modeConfig] || modeConfig.default
  const Icon = config.icon

  return (
    <div
      className="hidden items-center gap-1.5 px-3 py-0.5 text-xs sm:flex"
      style={{ color: 'var(--text2)' }}
      title={t(config.descKey)}
    >
      <Icon size={12} style={{ color: config.color }} />
      <span className="hidden truncate sm:inline">{t(config.labelKey)}</span>
    </div>
  )
}
