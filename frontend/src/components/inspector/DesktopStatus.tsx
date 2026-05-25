import { Monitor } from 'lucide-react'
import { KeyValue, Section } from './healthCommon'
import type { DesktopStatus } from './healthTypes'

export default function DesktopPanel({ desktop }: { desktop: DesktopStatus }) {
  const active = desktop.available && desktop.can_input_actions
  const color = active ? 'var(--green)' : 'var(--orange)'
  const mode = active ? (desktop.requires_approval ? '可交互 / 需审批' : '可交互') : '仅观测'
  const actions = desktop.actions && desktop.actions.length > 0 ? desktop.actions.join('、') : '无'
  const policy = desktop.denied_processes && desktop.denied_processes.length > 0
    ? `${desktop.denied_processes.length} 个拦截规则`
    : '默认策略'

  return (
    <Section title="Desktop" icon={<Monitor size={12} />}>
      <div className="rounded p-2 space-y-1" style={{ background: 'var(--bg3)' }}>
        <KeyValue label="模式" value={mode} valueColor={color} />
        <KeyValue label="平台" value={desktop.platform || 'unknown'} />
        <KeyValue label="动作" value={actions} />
        <KeyValue label="策略" value={policy} />
        <div style={{ color: desktop.error ? 'var(--red)' : 'var(--text2)', fontSize: 11 }}>
          {desktop.error || desktop.status || 'desktop status unavailable'}
        </div>
      </div>
    </Section>
  )
}
