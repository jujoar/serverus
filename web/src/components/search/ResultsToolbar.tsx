import { t } from '../../i18n'
import Check from '../Check'
import { Toggle } from './FilterFields'
import { SORTS, type Sort } from './filters'

interface Props {
  // The select-all box; absent for who cannot download.
  select?: { all: boolean | 'mixed'; disabled: boolean; onClick: (el: HTMLButtonElement) => void }
  hideOwned: boolean
  onHideOwned: (hide: boolean) => void
  directOnly: boolean
  onDirectOnly: (only: boolean) => void
  sort: Sort
  onSort: (sort: Sort) => void
}

export default function ResultsToolbar({ select, hideOwned, onHideOwned, directOnly, onDirectOnly, sort, onSort }: Props) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      {select && (
        <Check selectAll checked={select.all} disabled={select.disabled} label={t('batch.selectAll')} onClick={select.onClick} className="min-h-12 border border-line bg-surface px-3 text-sm font-semibold">
          {t('batch.all')}
        </Check>
      )}
      <Toggle label={t('search.hideOwned')} on={hideOwned} onClick={() => onHideOwned(!hideOwned)} />
      <Toggle label={t('search.directOnly')} on={directOnly} onClick={() => onDirectOnly(!directOnly)} />
      <label className="ml-auto flex min-w-0 items-center gap-2 text-sm font-semibold">
        {t('search.filters.sort')}
        <select className="input w-auto" data-focusable value={sort} onChange={(e) => onSort(e.target.value as Sort)}>
          <option value="">{t('search.sort.best')}</option>
          {(Object.keys(SORTS) as (keyof typeof SORTS)[]).map((id) => <option key={id} value={id}>{t(`search.sort.${id}`)}</option>)}
        </select>
      </label>
    </div>
  )
}
