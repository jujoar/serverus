import ErrorBanner from '../../components/ErrorBanner'
import { useJoinRequests } from '../../hooks/useJoinRequests'
import { t } from '../../i18n'

export default function JoinRequestsPanel({ hint, onReviewed }: { hint: number; onReviewed: () => void }) {
  const { requests, error, busy, review } = useJoinRequests(hint, onReviewed)
  if (!requests.length && !error) return null

  return (
    <section className="card flex flex-col gap-3 border-warning/70" aria-label={t('join.pendingLabel')}>
      <h2 className="text-lg font-semibold">{t('join.pendingTitle')}</h2>
      <p className="text-sm text-muted">{t('join.warning')}</p>
      <ErrorBanner message={error} />
      {requests.map((r) => (
        <div key={r.id} className="flex flex-col gap-2 border-t border-line pt-3">
          <strong className="text-base break-words">{r.node_name}</strong>
          <span className="text-sm break-all text-muted">
            {t(r.sync_mode === 'read_only' ? 'join.readOnly' : 'join.readWrite')} · {r.remote_addr}
          </span>
          <span className="lcd py-3 text-center text-3xl font-bold tracking-[0.2em] break-all">{r.verification_code}</span>
          <div className="flex gap-2">
            <button className="btn-primary flex-1" data-focusable aria-label={t('action.approveNamed', { name: r.node_name })} disabled={busy} onClick={() => review(r.id, 'approve')}>{t('action.approve')}</button>
            <button className="btn-danger flex-1" data-focusable aria-label={t('action.denyNamed', { name: r.node_name })} disabled={busy} onClick={() => review(r.id, 'deny')}>{t('action.deny')}</button>
          </div>
        </div>
      ))}
    </section>
  )
}
