import { codeText, type MergeJob } from '../../api'
import { t } from '../../i18n'

const reason = (code?: string) => (code ? codeText(code) : undefined) ?? t('code.merge_failed')

/** A merge under way, and how it ended. */
export default function MergeProgress({ job }: { job: MergeJob }) {
  const running = job.state === 'running'
  const share = job.total_bytes ? Math.floor((job.bytes / job.total_bytes) * 100) : undefined
  const result = job.result

  return (
    <div className="flex flex-col gap-2 text-sm" data-merge-state={job.state}>
      {running && (
        <>
          <p>{t('merge.running', { done: job.done, total: job.total })}</p>
          <progress className="meter" max={100} value={share} aria-label={t('merge.progress')} />
          <p className="text-muted">{t('merge.runningHint')}</p>
        </>
      )}
      <div role="status" className="flex flex-col gap-1 empty:sr-only">
        {job.state === 'failed' && <p className="text-danger">{t('merge.stopped', { reason: reason(job.code) })}</p>}
        {!running && result && (
          <>
            <p className="text-success">{t('merge.done', { count: result.added })}</p>
            {result.skipped > 0 && <p>{t('merge.skipped', { count: result.skipped })}</p>}
            {result.failed > 0 && <p className="text-danger">{t('merge.failed', { count: result.failed })}</p>}
            {result.failures?.map((f, i) => <p key={i} className="break-words text-danger">{t('visuals.failed', { name: f.title, reason: reason(f.code) })}</p>)}
            {result.added > 0 && <p className="text-muted">{t('merge.rescan')}</p>}
          </>
        )}
      </div>
    </div>
  )
}
