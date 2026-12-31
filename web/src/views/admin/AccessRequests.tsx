import { useCallback, useState } from 'react'
import { api, type AccountRequest, type ReviewStatus, type Role } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import StatusBadge from '../../components/StatusBadge'
import StatusFilter from '../../components/StatusFilter'
import { useResource } from '../../hooks/useResource'
import { t, tValue } from '../../i18n'
import ConfirmDialog from '../ConfirmDialog'

// pending reloads the list when a request is decided elsewhere, e.g. from the bell.
export default function AccessRequests({ pending, onReviewed }: { pending: number; onReviewed: () => void }) {
  const [status, setStatus] = useState<ReviewStatus>('pending')
  const [overrides, setOverrides] = useState<Record<string, Role>>({})
  const load = useCallback(async () => (await api.accountRequests(status)).requests, [status, pending])
  const { data: requests, error, busy, run, retry, dismiss } = useResource(load)
  const [doomed, setDoomed] = useState<AccountRequest>()
  const review = (action: () => Promise<unknown>) => run(action).then(onReviewed)

  async function revoke(id: string) {
    await review(() => api.revokeAccountRequest(id))
    setDoomed(undefined)
  }

  return (
    <div className="flex flex-col gap-3">
      <ErrorBanner message={error} onDismiss={dismiss} onRetry={retry} />
      <StatusFilter value={status} disabled={busy} onChange={setStatus} />
      {!requests && !error && <p>{t('common.loading')}</p>}
      {requests?.length === 0 && <p className="text-muted">{t(`access.none.${status}`)}</p>}
      <ul className="flex flex-col gap-2">
        {requests?.map((r) => {
          const role = overrides[r.id] ?? r.requested_role
          return (
            <li key={r.id} className="card flex flex-wrap items-center gap-2 py-3">
              <div className="mr-auto min-w-0 basis-full sm:basis-0 sm:grow">
                <p className="truncate font-semibold">{r.username}</p>
                <p className="text-sm text-muted">{t('access.requested', { role: tValue('role', r.requested_role) })}</p>
                {r.assigned_role && <p className="text-sm text-muted">{t('access.assigned', { role: tValue('role', r.assigned_role) })}</p>}
              </div>
              {r.status !== 'pending' && <StatusBadge status={r.status} />}
              {r.status !== 'approved' && (
                <>
                  <select className="input w-auto" data-focusable aria-label={t('access.roleFor', { name: r.username })} value={role} disabled={busy} onChange={(e) => setOverrides({ ...overrides, [r.id]: e.target.value as Role })}>
                    <option value="user">{t('role.user')}</option>
                    <option value="admin">{t('role.admin')}</option>
                  </select>
                  <button className="btn-primary" disabled={busy} data-focusable aria-label={t('action.approveNamed', { name: r.username })} onClick={() => void review(() => api.approveAccountRequest(r.id, role))}>{t('action.approve')}</button>
                  {r.status === 'pending' && (
                    <button className="btn-secondary flex-1 sm:flex-none" data-focusable aria-label={t('action.denyNamed', { name: r.username })} disabled={busy} onClick={() => void review(() => api.denyAccountRequest(r.id))}>{t('action.deny')}</button>
                  )}
                </>
              )}
              {r.status === 'approved' && (
                <button className="btn-secondary flex-1 text-danger sm:flex-none" data-focusable aria-label={t('access.revokeNamed', { name: r.username })} disabled={busy} onClick={() => setDoomed(r)}>{t('access.revoke')}</button>
              )}
            </li>
          )
        })}
      </ul>
      {doomed && (
        <ConfirmDialog
          title={t('access.revokeTitle')}
          message={t('access.revokeMessage', { name: doomed.username })}
          confirmLabel={t('access.revoke')}
          busy={busy}
          onCancel={() => setDoomed(undefined)}
          onConfirm={() => void revoke(doomed.id)}
        />
      )}
    </div>
  )
}
