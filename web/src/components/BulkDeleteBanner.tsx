import { useState } from 'react'
import { api, type BulkDelete } from '../api'
import { useAction } from '../hooks/usePolled'
import { t } from '../i18n'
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
          <strong className="text-warning">{t('bulk.title', { count: b.song_count })}</strong>
          <p>
            {t(b.source === 'local' ? 'bulk.local' : 'bulk.peer')}
          </p>
          <ul className="text-sm break-all text-muted">
            {b.songs.slice(0, PREVIEW).map((s) => <li key={`${s.game_id}/${s.rel_path}`}>{s.rel_path}</li>)}
            {b.song_count > PREVIEW && <li>{t('bulk.more', { count: b.song_count - PREVIEW })}</li>}
          </ul>
          <div className="flex flex-wrap justify-end gap-2">
            <button className="btn-secondary" disabled={busy} onClick={() => void run(() => api.resolveBulkDelete(b.id, 'cancel'))}>
              {t('bulk.cancel')}
            </button>
            <button className="btn-danger" disabled={busy} onClick={() => setDoomed(b)}>{t('bulk.confirm')}</button>
          </div>
        </div>
      ))}
      {doomed && (
        <ConfirmDialog
          title={t('bulk.confirmTitle', { count: doomed.song_count })}
          message={t('bulk.confirmMessage')}
          busy={busy}
          onCancel={() => setDoomed(undefined)}
          onConfirm={() => void confirm(doomed.id)}
        />
      )}
    </>
  )
}
