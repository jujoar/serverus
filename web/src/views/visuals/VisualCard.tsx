import type { Visual } from '../../api'
import { formatBytes, t } from '../../i18n'
import VisualPreview from './VisualPreview'

interface Props {
  visual: Visual
  contain: boolean
  busy: boolean
  onDelete?: (visual: Visual) => void // admins only
}

export default function VisualCard({ visual, contain, busy, onDelete }: Props) {
  return (
    // A stop for the D-pad where nothing in the card is one.
    <li className="card flex min-w-0 scroll-mb-24 flex-col gap-2 p-2" data-row tabIndex={-1} data-visual={visual.id}>
      <VisualPreview key={visual.url} visual={visual} contain={contain} />
      <p className="truncate text-sm font-semibold" title={visual.name}>{visual.name}</p>
      {visual.ignored_by_game && <p className="text-xs text-warning">{t('visuals.ignored')}</p>}
      <div className="mt-auto flex items-center justify-between gap-2">
        <span className="font-mono text-xs text-muted tabular-nums">{formatBytes(visual.size)}</span>
        {onDelete && (
          <button type="button" className="btn-secondary min-h-11 px-3 text-sm text-danger" data-focusable data-quick-delete aria-label={t('action.deleteNamed', { name: visual.name })} aria-disabled={busy || undefined} onClick={() => !busy && onDelete(visual)}>{t('action.delete')}</button>
        )}
      </div>
    </li>
  )
}
