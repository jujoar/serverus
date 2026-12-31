import { t } from '../../i18n'
import { Toggle } from './FilterFields'
import { SORTS, type Sort } from './filters'

interface Props {
  hideOwned: boolean
  onHideOwned: (hide: boolean) => void
  sort: Sort
  onSort: (sort: Sort) => void
}

export default function ResultsToolbar({ hideOwned, onHideOwned, sort, onSort }: Props) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2">
      <Toggle label={t('search.hideOwned')} on={hideOwned} onClick={() => onHideOwned(!hideOwned)} />
      <label className="flex min-w-0 items-center gap-2 text-sm font-semibold">
        {t('search.filters.sort')}
        <select className="input w-auto" data-focusable value={sort} onChange={(e) => onSort(e.target.value as Sort)}>
          <option value="">{t('search.sort.best')}</option>
          {(Object.keys(SORTS) as (keyof typeof SORTS)[]).map((id) => <option key={id} value={id}>{t(`search.sort.${id}`)}</option>)}
        </select>
      </label>
    </div>
  )
}
