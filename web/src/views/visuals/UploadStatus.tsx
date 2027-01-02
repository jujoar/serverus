import type { useVisuals } from '../../hooks/useVisuals'
import { t } from '../../i18n'

/** The upload under way, and how the batch ended. */
export default function UploadStatus({ uploads }: { uploads: ReturnType<typeof useVisuals>['uploads'] }) {
  const { current, added, failed } = uploads
  return (
    <>
      {current && (
        <div className="card flex flex-col gap-1 p-3 text-sm" data-upload>
          <p className="break-all">{t('visuals.uploading', { name: current.name, percent: current.percent })}</p>
          <progress className="meter" max={100} value={current.percent} aria-label={t('visuals.uploading', { name: current.name, percent: current.percent })} />
        </div>
      )}
      {/* Always there: a live region that appears with its text may go unread. */}
      <div role="status" className="flex flex-col gap-1 text-sm empty:sr-only">
        {!current && added > 0 && <p className="text-success">{t('visuals.added', { count: added })}</p>}
        {failed.map((f, i) => <p key={i} className="break-words text-danger">{t('visuals.failed', f)}</p>)}
      </div>
    </>
  )
}
