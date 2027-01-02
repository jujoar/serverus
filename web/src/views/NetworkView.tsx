import ErrorBanner from '../components/ErrorBanner'
import type { MeshStatus } from '../api'
import { useMeshInfo } from '../hooks/useMeshStatus'
import { t } from '../i18n'
import JoinRequestsPanel from './network/JoinRequestsPanel'
import JoinCodeCard from './network/JoinCodeCard'
import MediaSyncCard from './network/MediaSyncCard'
import PeersPanel from './network/PeersPanel'
import SyncStatusCard from './network/SyncStatusCard'

interface Props {
  isAdmin: boolean
  status?: MeshStatus
  statusError: string
  refreshStatus: () => void
  pendingJoins: number // changes when the inbox sees requests come or go
  refreshInbox: () => void
}

export default function NetworkView({ isAdmin, status, statusError, refreshStatus, pendingJoins, refreshInbox }: Props) {
  const { data: info, error, refresh } = useMeshInfo(isAdmin)

  return (
    <section className="flex flex-col gap-3">
      {isAdmin && <JoinRequestsPanel hint={pendingJoins} onReviewed={refreshInbox} />}
      <SyncStatusCard status={status} error={statusError} isAdmin={isAdmin} refresh={refreshStatus} />
      <ErrorBanner message={error} onRetry={refresh} />
      {info && !info.join_code && (
        <p className="card text-muted">{t('network.legacy')}</p>
      )}
      {info?.join_code && (
        <>
          {isAdmin && <MediaSyncCard />}
          <JoinCodeCard code={info.join_code} network={info.network_name} />
          <PeersPanel info={info} syncing={status?.running ? status.current_peer : undefined} refresh={refresh} />
        </>
      )}
    </section>
  )
}
