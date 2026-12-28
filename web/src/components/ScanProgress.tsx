import type { Indexing } from '../types'

export default function ScanProgress({ indexing }: { indexing: Indexing }) {
  const { phase, hashed, total } = indexing
  const hashing = phase === 'hashing' && total > 0
  return (
    <div className="card flex flex-col gap-2 py-3 text-sm text-muted">
      <p role="status" className="font-mono tabular-nums">{hashing ? `Indexing for sync: ${hashed} / ${total}` : 'Reading library…'}</p>
      <progress className="meter" max={hashing ? total : undefined} value={hashing ? hashed : undefined} aria-label="Indexing progress" />
    </div>
  )
}
