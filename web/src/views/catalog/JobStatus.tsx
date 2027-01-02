import { codeText, type Download } from '../../api'
import StatusBadge from '../../components/StatusBadge'
import TransferStatus from '../../components/TransferStatus'
import { isActive } from '../../hooks/useDownloads'

/** How the latest download of a catalog entry stands. */
export default function JobStatus({ job, name }: { job: Download; name: string }) {
  if (isActive(job)) return <div className="w-full"><TransferStatus job={job} name={name} /></div>
  return (
    <>
      <StatusBadge status={job.status} />
      {job.status === 'failed' && <span className="w-full text-xs break-words text-danger">{codeText(job.error_message) ?? job.error_message}</span>}
    </>
  )
}
