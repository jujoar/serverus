import { useState } from 'react'
import { api, type BulkDelete } from '../api'
import { useAction } from '../hooks/usePolled'
import ConfirmDialog from '../views/ConfirmDialog'
import ErrorBanner from './ErrorBanner'

const PREVIEW = 3

/** Deletions the safety brake has paused until an admin decides. */
export default function BulkDeleteBanner({ batches, refresh }: { batches: BulkDelete[]; refresh: () => void }) {
  const [doomed, setDoomed] = useState<BulkDelete>()
  const { busy, error, run, dismiss } = useAction(refresh)

  async function confirm(id: number) {
    await run(() => api.resolveBulkDelete(id, 'confirm'))
    setDoomed(undefined)
  }

  return (
    <>
      <ErrorBanner message={error} onDismiss={dismiss} />
      {batches.map((b) => (
        <div key={b.id} role="alert" className="notice flex flex-col gap-2 border-2">
          <strong className="text-warning">Bulk deletion paused: {b.song_count} songs</strong>
          <p>
            {b.source === 'local'
              ? 'These songs disappeared from this computer (deleted in Explorer or on disk). Nothing has been deleted on other devices yet.'
              : 'A peer asks to delete these songs. Nothing has been deleted here yet.'}
          </p>
          <ul className="text-sm break-all text-muted">
            {b.songs.slice(0, PREVIEW).map((s) => <li key={`${s.game_id}/${s.rel_path}`}>{s.rel_path}</li>)}
            {b.song_count > PREVIEW && <li>…and {b.song_count - PREVIEW} more</li>}
          </ul>
          <div className="flex flex-wrap justify-end gap-2">
            <button className="btn-secondary" disabled={busy} onClick={() => void run(() => api.resolveBulkDelete(b.id, 'cancel'))}>
              Cancel &amp; Keep/Restore
            </button>
            <button className="btn-danger" disabled={busy} onClick={() => setDoomed(b)}>Confirm Deletion</button>
          </div>
        </div>
      ))}
      {doomed && (
        <ConfirmDialog
          title={`Delete ${doomed.song_count} songs?`}
          message="The deletion will be applied and replicated to your network. This cannot be undone."
          busy={busy}
          onCancel={() => setDoomed(undefined)}
          onConfirm={() => void confirm(doomed.id)}
        />
      )}
    </>
  )
}
