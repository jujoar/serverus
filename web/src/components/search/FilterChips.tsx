import { t } from '../../i18n'
import Icon from '../Icon'
import type { Chip } from './filters'

interface Props {
  chips: Chip[]
  onRemove: (chip: Chip) => void
  onClear: () => void
}

/** The active filters, each removable in one press. */
export default function FilterChips({ chips, onRemove, onClear }: Props) {
  return (
    <ul className="flex flex-wrap items-center gap-2" aria-label={t('search.filters.active')}>
      {chips.map((chip) => (
        <li key={chip.id} className="max-w-full">
          <button type="button" className="btn-secondary min-h-11 max-w-full px-3 text-sm" data-focusable aria-label={t('search.filters.remove', { filter: chip.label })} onClick={() => onRemove(chip)}>
            <span className="min-w-0 truncate">{chip.label}</span>
            <Icon name="close" className="size-4" />
          </button>
        </li>
      ))}
      <li>
        <button type="button" className="btn-ghost min-h-11 px-3 text-sm" data-focusable onClick={onClear}>{t('search.filters.clearAll')}</button>
      </li>
    </ul>
  )
}
