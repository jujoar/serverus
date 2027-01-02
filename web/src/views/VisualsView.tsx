import { useState } from 'react'
import Segmented from '../components/Segmented'
import { arrowKeys } from '../hooks/arrowKeys'
import { t } from '../i18n'
import CatalogView from './catalog/CatalogView'
import VisualFiles from './visuals/VisualFiles'

type Part = 'files' | 'catalog'
// Kept while the user is elsewhere in the app.
let last: Part = 'files'

export default function VisualsView(props: { isAdmin: boolean; writable: boolean }) {
  const [part, setPart] = useState(last)

  return (
    <section className="flex flex-col gap-3" aria-labelledby="visuals-title">
      <div className="flex flex-wrap items-center gap-2">
        <h2 id="visuals-title" className="mr-auto text-xl font-bold">{t('tabs.Visuals')}</h2>
        <div className="w-full min-[30rem]:w-72" onKeyDown={arrowKeys}>
          <Segmented<Part>
            label={t('visuals.sections')} value={part} onChange={(next) => setPart((last = next))}
            options={[['files', t('visuals.files')], ['catalog', t('visuals.catalog')]]}
          />
        </div>
      </div>
      {part === 'files' ? <VisualFiles {...props} /> : <CatalogView {...props} />}
    </section>
  )
}
