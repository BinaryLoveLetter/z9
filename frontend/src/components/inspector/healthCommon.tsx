export function Section({ title, icon, children }: { title: string; icon: React.ReactNode; children: React.ReactNode }) {
  return (
    <section className="ui-inspector-section space-y-2">
      <div className="ui-section-title flex items-center gap-1.5 font-semibold">
        {icon}
        <span className="min-w-0">{title}</span>
      </div>
      {children}
    </section>
  )
}

export function StatCard({ label, value, color }: { label: string; value: number; color: string }) {
  return (
    <div className="ui-metric-card p-2 text-center">
      <div className="text-lg font-semibold tabular-nums leading-none" style={{ color }}>{value}</div>
      <div className="mt-1 truncate" style={{ color: 'var(--text2)', fontSize: '10px' }}>{label}</div>
    </div>
  )
}

export function CompactMetric({ label, value }: { label: string; value: string }) {
  return (
    <div className="ui-compact-metric min-w-0 p-2">
      <div className="truncate" style={{ color: 'var(--text2)', fontSize: 10 }}>{label}</div>
      <div className="mt-0.5 truncate tabular-nums" style={{ color: 'var(--text)' }}>{value}</div>
    </div>
  )
}

export function EmptyState({ text }: { text: string }) {
  return <div className="ui-empty-state rounded-md px-2 py-2" style={{ background: 'var(--bg)' }}>{text}</div>
}

export function KeyValue({ label, value, valueColor = 'var(--text)' }: { label: string; value: string; valueColor?: string }) {
  return (
    <div className="flex min-w-0 items-center justify-between gap-2">
      <span className="min-w-0 text-pretty" style={{ color: 'var(--text2)' }}>{label}</span>
      <span className="min-w-0 truncate text-right tabular-nums" style={{ color: valueColor, fontFamily: 'var(--font-mono)', fontSize: 11, maxWidth: 180 }}>
        {value}
      </span>
    </div>
  )
}
