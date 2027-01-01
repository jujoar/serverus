import { useEffect } from 'react'
import { dismissNews, stopBatch, useGenerator } from '../../hooks/generate'
import { t, tValue } from '../../i18n'
import ErrorBanner from '../ErrorBanner'

const unique = (values: string[]) => [...new Set(values)]

/** "guitar Hard, Medium; bass Easy" */
function listed(generated: { instrument: string; level: string }[]) {
  return unique(generated.map((g) => g.instrument)).map(
    (instrument) => `${tValue('instrument', instrument)} ${unique(generated.filter((g) => g.instrument === instrument).map((g) => g.level)).join(', ')}`,
  ).join('; ')
}

/** What has come of generating difficulties, for one song or a batch. */
export default function GeneratorStatus() {
  const { added, error, batch } = useGenerator()
  useEffect(() => dismissNews, [])

  const running = batch && !batch.finished
  const news = added ? t('generate.added', { title: added.title, list: listed(added.generated) })
    : batch?.finished ? t('generate.done', { count: batch.done }) : ''

  return (
    <>
      <ErrorBanner message={error} onDismiss={dismissNews} />
      <ErrorBanner message={batch?.finished && batch.failed ? t('generate.failed', { count: batch.failed, reason: batch.reason }) : ''} onDismiss={dismissNews} />
      {running && (
        <div className="card flex flex-wrap items-center gap-3 p-3" data-batch>
          <div className="flex min-w-48 flex-1 flex-col gap-1.5">
            <progress className="meter" max={batch.total} value={batch.done + batch.failed} aria-label={t('generate.progressLabel')} />
            <p className="text-sm tabular-nums">
              {batch.stopping ? t('generate.stopping') : t('generate.progress', { done: batch.done + batch.failed, total: batch.total })}
            </p>
          </div>
          <button type="button" className="btn-secondary" data-focusable aria-disabled={batch.stopping || undefined} onClick={() => !batch.stopping && stopBatch()}>
            {t('generate.stop')}
          </button>
        </div>
      )}
      {/* Always there: a live region that appears with its text may go unread. */}
      <p role="status" className={news ? 'text-success' : 'sr-only'}>{news || (running ? t('generate.progressLabel') : '')}</p>
    </>
  )
}
