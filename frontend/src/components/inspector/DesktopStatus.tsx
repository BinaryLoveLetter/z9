import { Monitor } from 'lucide-react'
import { KeyValue, Section } from './healthCommon'
import type { DesktopStatus } from './healthTypes'
import { useTranslation } from '../../i18n'

export default function DesktopPanel({ desktop }: { desktop: DesktopStatus }) {
  const { t } = useTranslation()
  const active = desktop.available && desktop.can_input_actions
  const color = active ? 'var(--green)' : 'var(--orange)'
  const mode = active ? (desktop.requires_approval ? t('desktop.interactiveApproval') : t('desktop.interactive')) : t('desktop.observeOnly')
  const actions = desktop.actions && desktop.actions.length > 0 ? desktop.actions.join('、') : t('desktop.noActions')
  const policy = desktop.denied_processes && desktop.denied_processes.length > 0
    ? `${desktop.denied_processes.length} ${t('desktop.blockRules')}`
    : t('desktop.defaultPolicy')

  return (
    <Section title={t('desktop.title')} icon={<Monitor size={12} />}>
      <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg3)' }}>
        <KeyValue label={t('desktop.mode')} value={mode} valueColor={color} />
        <KeyValue label={t('desktop.platform')} value={desktop.platform || 'unknown'} />
        <KeyValue label={t('desktop.actions')} value={actions} />
        <KeyValue label={t('desktop.policy')} value={policy} />
        <div style={{ color: desktop.error ? 'var(--red)' : 'var(--text2)', fontSize: 11 }}>
          {desktop.error || desktop.status || t('desktop.unavailable')}
        </div>
      </div>
    </Section>
  )
}
