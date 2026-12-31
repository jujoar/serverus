import { useCallback, useState } from 'react'
import { api, type ReviewStatus } from '../../api'
import DownchartPrompt from '../../components/DownchartPrompt'
import ErrorBanner from '../../components/ErrorBanner'
import StatusBadge from '../../components/StatusBadge'
import StatusFilter from '../../components/StatusFilter'
import { useDownchartChoice } from '../../hooks/useDownchart'
import { useResource } from '../../hooks/useResource'
import { formatDate, t } from '../../i18n'

// pending reloads the list when a request is decided elsewhere, e.g. from the bell.
export default function SongRequests({ pending, onReviewed }: { pending: number; onReviewed: () => void }) {
  const [status, setStatus] = useState<ReviewStatus>('pending')
  const load = useCallback(async () => (await api.songRequests(status)).requests, [status, pending])
  const { data: requests, error, busy, run, retry, dismiss } = useResource(load)
  const review = (action: () => Promise<unknown>) => void run(action).then(onReviewed)
  const downchart = useDownchartChoice()
  const approve = (id: string) =>
    review(async () => {
      const generate = await downchart.choose()
      if (generate !== null) await api.approveSongRequest(id, generate)
    })

  return (
    <div className="flex flex-col gap-3">
      <ErrorBanner message={error} onDismiss={dismiss} onRetry={retry} />
      <StatusFilter value={status} disabled={busy} onChange={setStatus} />
      {status === 'approved' && (
        <p className="text-sm text-muted">{t('requests.revertHint')}</p>
      )}
      {!requests && !error && <p>{t('common.loading')}</p>}
      {requests?.length === 0 && <p className="text-muted">{t(`requests.none.${status}`)}</p>}
      <ul className="flex flex-col gap-2">
        {requests?.map((r) => (
          <li key={r.id} className="card flex flex-wrap items-center gap-2 py-3">
            <div className="mr-auto min-w-0 basis-full sm:basis-0 sm:grow">
              <p className="truncate font-semibold">{r.title}</p>
              <p className="truncate text-muted">{r.artist}</p>
              {r.charter && <p className="truncate text-sm text-muted">{t('song.chartedBy', { charter: r.charter })}</p>}
              <p className="truncate text-sm text-muted">{t('requests.requestedBy', { name: r.requested_by_username, date: formatDate(r.created_at) })}</p>
            </div>
            {r.status !== 'pending' && <StatusBadge status={r.status} />}
            {r.status !== 'approved' && (
              <button className="btn-primary flex-1 sm:flex-none" data-focusable aria-label={t('action.approveNamed', { name: r.title })} disabled={busy} onClick={() => approve(r.id)}>{t('action.approve')}</button>
            )}
            {r.status === 'pending' && (
              <button className="btn-secondary flex-1 sm:flex-none" data-focusable aria-label={t('action.denyNamed', { name: r.title })} disabled={busy} onClick={() => review(() => api.denySongRequest(r.id))}>{t('action.deny')}</button>
            )}
            {r.status === 'approved' && (
              <button className="btn-secondary flex-1 sm:flex-none" data-focusable aria-label={t('requests.revertNamed', { title: r.title })} disabled={busy} onClick={() => review(() => api.revokeSongRequest(r.id))}>{t('requests.revert')}</button>
            )}
          </li>
        ))}
      </ul>
      {downchart.pending && <DownchartPrompt onAnswer={downchart.answer} />}
    </div>
  )
}
