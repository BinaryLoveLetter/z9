export default function Skeleton({ lines = 3 }: { lines?: number }) {
  return (
    <div className="space-y-2 p-2">
      {Array.from({ length: lines }).map((_, i) => (
        <div key={i} className="skeleton rounded" style={{ height: i === 0 ? 14 : 10, width: `${85 - i * 15}%` }} />
      ))}
    </div>
  )
}
