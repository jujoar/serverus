import type { ReactNode } from 'react'
import { t } from '../../i18n'

interface Props {
  count: number
  busy: boolean
  onDelete: () => void
  onClear: () => void
  children: ReactNode // how to pick them all
}

/** What to do with the picked songs; it sticks to the top once scrolled past. */
export default function SelectionBar({ count, busy, onDelete, onClear, children }: Props) {
  const off = busy || !count
  return (
    <div data-sticky role="group" aria-label={t('doctor.actions')} className="batch-bar card flex flex-wrap items-center gap-2 p-2 shadow-lg shadow-overlay-shadow">
      {children}
      <p role="status" className="flex-1 px-1 text-sm font-semibold whitespace-nowrap">{count > 0 && t('doctor.selected', { count })}</p>
      {count > 0 && <button type="button" className="btn-ghost px-2 text-sm" data-focusable onClick={onClear}>{t('doctor.clear')}</button>}
      {/* aria-disabled rather than disabled, which would drop the focus. */}
      <button type="button" className="btn-danger ml-auto px-3 text-sm" data-focusable aria-disabled={off || undefined} onClick={() => !off && onDelete()}>
        {t('doctor.deleteSelected')}
      </button>
    </div>
  )
}
