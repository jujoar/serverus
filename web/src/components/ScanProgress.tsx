import type { Indexing } from '../types'

export default function ScanProgress({ indexing }: { indexing: Indexing }) {
  const { phase, hashed, total } = indexing
  const hashing = phase === 'hashing' && total > 0
  return (
    <div className="card flex items-center gap-3 text-sm text-muted">
      <p role="status">{hashing ? `Indexing for sync: ${hashed} / ${total}` : 'Reading library…'}</p>
      <progress className="h-1 min-w-0 flex-1 accent-accent" max={hashing ? total : undefined} value={hashing ? hashed : undefined} aria-label="Indexing progress" />
    </div>
  )
}
