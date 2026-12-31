import { t } from '../i18n'
import type { Indexing } from '../types'

export default function ScanProgress({ indexing }: { indexing: Indexing }) {
  const { phase, hashed, total } = indexing
  const hashing = phase === 'hashing' && total > 0
  return (
    <div className="card flex flex-col gap-2 py-3 text-sm text-muted">
      <p className="font-mono tabular-nums">{hashing ? t('scan.indexing', { hashed, total }) : t('scan.reading')}</p>
      {/* Read out when the phase changes, not for every song. */}
      <p role="status" className="sr-only">{t(hashing ? 'scan.progress' : 'scan.reading')}</p>
      <progress className="meter" max={hashing ? total : undefined} value={hashing ? hashed : undefined} aria-label={t('scan.progress')} />
    </div>
  )
}
