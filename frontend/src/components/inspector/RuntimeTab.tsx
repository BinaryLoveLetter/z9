export default function RuntimeTab() {
  const metrics = [
    { label: 'Provider', value: 'DeepSeek V4 Pro' },
    { label: 'Token 用量', value: '0 tokens' },
    { label: '费用', value: '$0.00' },
    { label: '权限模式', value: 'default' },
    { label: '会话 ID', value: '-' },
    { label: '消息数', value: '0' },
  ]

  return (
    <div className="p-3 space-y-3">
      <div className="text-xs font-medium" style={{ color: 'var(--text)' }}>运行时状态</div>
      <div className="grid grid-cols-2 gap-2">
        {metrics.map((m) => (
          <div key={m.label} className="rounded-lg p-2" style={{ background: 'var(--bg3)' }}>
            <div className="text-xs mb-0.5" style={{ color: 'var(--text2)' }}>{m.label}</div>
            <div className="text-xs font-medium" style={{ color: 'var(--text)', fontFamily: 'var(--font-mono)' }}>{m.value}</div>
          </div>
        ))}
      </div>
    </div>
  )
}
