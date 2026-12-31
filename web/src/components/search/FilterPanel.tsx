import { t } from '../../i18n'
import { difficultyName, instrumentName } from './chart'
import { Choice, RangeField, Toggle } from './FilterFields'
import { DIFFICULTIES, DRUMS, drumsName, featureName, INSTRUMENTS, SEARCH_FEATURES, SORTS, TEXT_FIELDS, type Filters, type Range, type Sort } from './filters'

const OPTIONS: Record<Range, number[] | undefined> = {
  intensity: [0, 1, 2, 3, 4, 5, 6],
  length: [1, 2, 3, 4, 5, 6, 8, 10],
  year: undefined,
}

interface Props {
  filters: Filters
  active: boolean // there is something to reset
  onChange: (filters: Filters) => void
  onReset: () => void
}

/** The fields of the advanced search. It sits in the search form, which Apply submits. */
export default function FilterPanel({ filters, active, onChange, onReset }: Props) {
  const set = (change: Partial<Filters>) => onChange({ ...filters, ...change })
  const toggled = <T,>(list: T[], item: T) => (list.includes(item) ? list.filter((i) => i !== item) : [...list, item])
  const range = (name: Range) => (
    <RangeField label={t(`search.range.${name}`)} options={OPTIONS[name]} values={[filters[`min_${name}`], filters[`max_${name}`]]}
      onChange={(end, value) => set({ [`${end}_${name}`]: value })} />
  )

  return (
    <div className="card flex flex-col gap-5">
      <fieldset className="min-w-0">
        <legend className="eyebrow mb-2">{t('search.filters.track')}</legend>
        <div className="grid gap-3 sm:grid-cols-2">
          {TEXT_FIELDS.map((field) => (
            <div key={field} className="flex items-end gap-2">
              <label className="field min-w-0 flex-1">
                {t(`search.field.${field}`)}
                <input className="input" data-focusable value={filters[field]} maxLength={200} onChange={(e) => set({ [field]: e.target.value })} />
              </label>
              <label className="flex min-h-12 shrink-0 cursor-pointer items-center gap-1.5 text-sm">
                <input type="checkbox" className="size-5 accent-(--accent-primary)" data-focusable aria-label={t('search.filters.exactFor', { field: t(`search.field.${field}`) })}
                  checked={filters.exact.includes(field)} onChange={() => set({ exact: toggled(filters.exact, field) })} />
                {t('search.filters.exact')}
              </label>
            </div>
          ))}
        </div>
      </fieldset>

      <fieldset className="min-w-0">
        <legend className="eyebrow mb-2">{t('search.filters.parts')}</legend>
        <div className="grid gap-3 min-[30rem]:grid-cols-2">
          <Choice label={t('chart.instrument')} value={filters.instrument} options={INSTRUMENTS.map((name) => [name, instrumentName({ name })] as const)}
            onChange={(instrument) => set({ instrument, drums: instrument === 'drums' ? filters.drums : '' })} />
          <Choice label={t('chart.difficulty')} value={filters.difficulty} options={DIFFICULTIES.map((id) => [id, difficultyName(id)] as const)}
            onChange={(difficulty) => set({ difficulty })} />
          {filters.instrument === 'drums' && (
            <Choice label={t('search.filters.drumType')} value={filters.drums} options={DRUMS.map((id) => [id, drumsName(id)] as const)}
              onChange={(drums) => set({ drums })} />
          )}
          {range('intensity')}
        </div>
        <p className="mt-2 text-xs text-muted">{t('search.filters.intensityHint')}</p>
      </fieldset>

      <fieldset className="min-w-0">
        <legend className="eyebrow mb-2">{t('chart.features')}</legend>
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
          {SEARCH_FEATURES.map((id) => (
            <Toggle key={id} label={featureName(id)} on={filters.features.includes(id)} onClick={() => set({ features: toggled(filters.features, id) })} />
          ))}
        </div>
      </fieldset>

      <fieldset className="min-w-0">
        <legend className="eyebrow mb-2">{t('search.filters.more')}</legend>
        <div className="grid gap-3 min-[30rem]:grid-cols-2 sm:grid-cols-3">
          {range('length')}
          {range('year')}
          <Choice label={t('search.filters.sort')} none={t('search.sort.best')} value={filters.sort}
            options={Object.keys(SORTS).map((id) => [id, t(`search.sort.${id as keyof typeof SORTS}`)] as const)}
            onChange={(sort) => set({ sort: sort as Sort })} />
        </div>
      </fieldset>

      <div className="flex flex-wrap justify-end gap-2">
        <button type="button" className="btn-ghost" data-focusable aria-disabled={!active || undefined} onClick={() => active && onReset()}>{t('search.filters.reset')}</button>
        <button type="submit" className="btn-primary" data-focusable>{t('search.filters.apply')}</button>
      </div>
    </div>
  )
}
