export function Section({ title, icon, children }: { title: string; icon: React.ReactNode; children: React.ReactNode }) {
  return (
    <div>
      <div className="flex items-center gap-1.5 mb-1.5 font-medium" style={{ color: 'var(--text)' }}>
        {icon}
        {title}
      </div>
      {children}
    </div>
  )
}

export function StatCard({ label, value, color }: { label: string; value: number; color: string }) {
  return (
    <div className="rounded p-2 text-center" style={{ background: 'var(--bg3)' }}>
      <div className="text-lg font-bold" style={{ color }}>{value}</div>
      <div style={{ color: 'var(--text2)', fontSize: '10px' }}>{label}</div>
    </div>
  )
}

export function CompactMetric({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded p-2" style={{ background: 'var(--bg)' }}>
      <div style={{ color: 'var(--text2)', fontSize: 10 }}>{label}</div>
      <div className="truncate mt-0.5" style={{ color: 'var(--text)' }}>{value}</div>
    </div>
  )
}

export function EmptyState({ text }: { text: string }) {
  return <div style={{ color: 'var(--text2)' }}>{text}</div>
}

export function KeyValue({ label, value, valueColor = 'var(--text)' }: { label: string; value: string; valueColor?: string }) {
  return (
    <div className="flex items-center justify-between gap-2">
      <span style={{ color: 'var(--text2)' }}>{label}</span>
      <span className="truncate text-right" style={{ color: valueColor, fontFamily: 'var(--font-mono)', fontSize: 11, maxWidth: 180 }}>
        {value}
      </span>
    </div>
  )
}
