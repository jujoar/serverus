import { useEffect, useRef } from 'react'
import type { Outcome } from '../../hooks/useBatch'
import { t } from '../../i18n'
import Icon from '../Icon'

const SENTENCES = [['queued', 'batch.queued'], ['alreadyQueued', 'batch.alreadyQueued'], ['inLibrary', 'batch.inLibrary'], ['failed', 'batch.failed']] as const

interface Props {
  count: number
  busy: boolean
  outcome?: Outcome
  onDownload: () => void
  onClear: () => void
}

/**
 * What to do with the picked results, and what came of it. It sticks to the top,
 * clear of the tabs and the player at the bottom.
 */
export default function BatchBar({ count, busy, outcome, onDownload, onClear }: Props) {
  const shown = count > 0 || !!outcome
  const bar = useRef<HTMLDivElement>(null)
  // The player floats over the page's lower end: the bar must not appear under it.
  useEffect(() => {
    const player = document.querySelector('[data-player]')
    if (!shown || !bar.current || !player) return
    const under = bar.current.getBoundingClientRect().bottom + 8 - player.getBoundingClientRect().top
    if (under > 0) window.scrollBy(0, under)
  }, [shown])

  return (
    <div ref={bar} data-batch-bar data-sticky={shown || undefined} role="group" aria-label={t('batch.actions')}
      className={shown ? 'batch-bar card flex flex-wrap items-center gap-2 p-2 shadow-lg shadow-overlay-shadow' : 'sr-only'}>
      {/* Always there: a live region that appears with its text may go unread. */}
      <p role="status" className="min-w-0 flex-1 basis-full px-1 text-sm font-semibold break-words sm:basis-0 sm:text-base">
        {count > 0
          ? t('batch.selected', { count })
          : outcome && SENTENCES.filter(([key]) => outcome[key] > 0).map(([key, text]) => t(text, { count: outcome[key] })).join(' ')}
      </p>
      {count > 0 && (
        <>
          {/* aria-disabled rather than disabled, which would drop the focus. */}
          <button type="button" className="btn-primary flex-1 px-2 text-sm sm:flex-none sm:px-4 sm:text-base" data-focusable aria-disabled={busy || undefined} onClick={() => !busy && onDownload()}>
            <Icon name="Downloads" />
            {t(busy ? 'batch.queueing' : 'batch.download')}
          </button>
          <button type="button" className="btn-ghost px-2 text-sm sm:px-3 sm:text-base" data-focusable aria-label={t('batch.clearNamed')} onClick={onClear}>{t('batch.clear')}</button>
        </>
      )}
      {count === 0 && outcome && (
        <button type="button" className="icon-btn" data-focusable aria-label={t('action.dismiss')} title={t('action.dismiss')} onClick={onClear}>
          <Icon name="close" />
        </button>
      )}
    </div>
  )
}
