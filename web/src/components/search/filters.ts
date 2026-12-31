// The search filters: their values, their API parameters and their chips.
import { t } from '../../i18n'
import { difficultyName, FEATURES, instrumentName } from './chart'

export const TEXT_FIELDS = ['title', 'artist', 'album', 'genre', 'charter'] as const
export const INSTRUMENTS = ['guitar', 'guitarcoop', 'rhythm', 'bass', 'drums', 'keys', 'guitarghl', 'guitarcoopghl', 'rhythmghl', 'bassghl']
export const DIFFICULTIES = ['expert', 'hard', 'medium', 'easy']
export const DRUMS = ['four_lane', 'pro', 'five_lane'] as const
// Vocals has no difficulties, so it is a feature here rather than an instrument.
export const SEARCH_FEATURES = [...FEATURES, 'vocals'] as const
export const RANGES = ['intensity', 'length', 'year'] as const
/** The orders offered, as the API's sort and order; '' is the best match. */
export const SORTS = {
  newest: ['modified', 'desc'], title: ['title', 'asc'], artist: ['artist', 'asc'],
  shortest: ['length', 'asc'], longest: ['length', 'desc'],
} as const

export type TextField = (typeof TEXT_FIELDS)[number]
export type SearchFeature = (typeof SEARCH_FEATURES)[number]
export type Range = (typeof RANGES)[number]
export type Sort = keyof typeof SORTS | ''

export type Filters = Record<TextField | `${'min' | 'max'}_${Range}`, string> & {
  exact: TextField[] // the text fields that must match as a whole
  instrument: string
  difficulty: string
  drums: string
  features: SearchFeature[]
  sort: Sort
}

export const NO_FILTERS: Filters = {
  title: '', artist: '', album: '', genre: '', charter: '', exact: [],
  instrument: '', difficulty: '', drums: '', features: [], sort: '',
  min_intensity: '', max_intensity: '', min_length: '', max_length: '', min_year: '', max_year: '',
}

export function searchParams(query: string, filters: Filters) {
  const params = new URLSearchParams()
  const set = (name: string, value: string) => value && params.set(name, value)
  set('q', query.trim())
  for (const field of TEXT_FIELDS) {
    set(field, filters[field].trim())
    if (filters[field].trim() && filters.exact.includes(field)) params.set(`${field}_exact`, 'true')
  }
  set('instrument', filters.instrument)
  set('difficulty', filters.difficulty)
  set('drums', filters.drums)
  set('features', filters.features.join(','))
  for (const range of RANGES) {
    set(`min_${range}`, filters[`min_${range}`])
    set(`max_${range}`, filters[`max_${range}`])
  }
  if (filters.sort) {
    const [sort, order] = SORTS[filters.sort]
    set('sort', sort)
    set('order', order)
  }
  return params
}

/** The first range whose minimum is above its maximum. */
export const rangeError = (filters: Filters) =>
  RANGES.find((range) => filters[`min_${range}`] && filters[`max_${range}`] && Number(filters[`min_${range}`]) > Number(filters[`max_${range}`]))

export const featureName = (id: SearchFeature) => (id === 'vocals' ? instrumentName({ name: id }) : t(`feature.${id}`))

export const drumsName = (id: (typeof DRUMS)[number]) =>
  id === 'four_lane' ? instrumentName({ name: 'drumsFour' }) : instrumentName({ name: 'drums', drums: id })

export interface Chip {
  id: string
  label: string
  without: Filters // the filters once this one is removed
}

/** One chip for each active filter. */
export function chips(filters: Filters): Chip[] {
  const list: Chip[] = []
  const add = (id: string, label: string, change: Partial<Filters>) => list.push({ id, label, without: { ...filters, ...change } })

  for (const field of TEXT_FIELDS) {
    const value = filters[field].trim()
    const key = filters.exact.includes(field) ? 'search.chip.exact' : 'search.chip.value'
    if (value) add(field, t(key, { field: t(`search.field.${field}`), value }), { [field]: '', exact: filters.exact.filter((f) => f !== field) })
  }
  if (filters.instrument) add('instrument', instrumentName({ name: filters.instrument }), { instrument: '', drums: '' })
  if (filters.difficulty) add('difficulty', difficultyName(filters.difficulty), { difficulty: '' })
  const drums = DRUMS.find((id) => id === filters.drums)
  if (drums) add('drums', drumsName(drums), { drums: '' })
  for (const id of filters.features) add(id, featureName(id), { features: filters.features.filter((f) => f !== id) })
  for (const range of RANGES) {
    const [min, max] = [filters[`min_${range}`], filters[`max_${range}`]]
    if (!min && !max) continue
    const field = t(`search.range.${range}`)
    const label = min === max ? t('search.chip.value', { field, value: min })
      : min && max ? t('search.chip.between', { field, min, max })
      : t(min ? 'search.chip.atLeast' : 'search.chip.atMost', { field, value: min || max })
    add(range, label, { [`min_${range}`]: '', [`max_${range}`]: '' })
  }
  if (filters.sort) add('sort', t('search.chip.value', { field: t('search.filters.sort'), value: t(`search.sort.${filters.sort}`) }), { sort: '' })
  return list
}
