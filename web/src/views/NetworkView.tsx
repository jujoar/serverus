import ErrorBanner from '../components/ErrorBanner'
import type { MeshStatus } from '../api'
import { useMeshInfo } from '../hooks/useMeshStatus'
import NodeSettingsCard from './network/NodeSettingsCard'
import PeersPanel from './network/PeersPanel'
import SyncStatusCard from './network/SyncStatusCard'

interface Props {
  isAdmin: boolean
  status?: MeshStatus
  statusError: string
  refreshStatus: () => void
}

export default function NetworkView({ isAdmin, status, statusError, refreshStatus }: Props) {
  const { data: info, error, refresh } = useMeshInfo(isAdmin)

  return (
    <section className="flex flex-col gap-3">
      <SyncStatusCard status={status} error={statusError} isAdmin={isAdmin} refresh={refreshStatus} />
      <ErrorBanner message={error} onRetry={refresh} />
      {info && !info.join_code && (
        <p className="card text-muted">This server was set up before mesh networks, so it has no Join Code or peers.</p>
      )}
      {info?.join_code && (
        <>
          <NodeSettingsCard info={info} refresh={refresh} />
          <PeersPanel info={info} refresh={refresh} />
        </>
      )}
    </section>
  )
}
