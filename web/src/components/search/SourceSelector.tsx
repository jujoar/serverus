import { arrowKeys } from '../../hooks/arrowKeys'
import { SOURCE_NAMES } from '../../hooks/useSources'
import { t } from '../../i18n'
import type { Source } from '../../types'
import Segmented from '../Segmented'

/** enchor.us, RhythmVerse or both; shown once an admin has enabled the second. */
export default function SourceSelector({ value, onChange }: { value: Source; onChange: (source: Source) => void }) {
  return (
    <div onKeyDown={arrowKeys}>
      <Segmented label={t('search.source')} value={value} onChange={(next) => next !== value && onChange(next)}
        options={[['enchor', SOURCE_NAMES.enchor], ['rhythmverse', SOURCE_NAMES.rhythmverse], ['all', t('search.source.all')]]} />
    </div>
  )
}
