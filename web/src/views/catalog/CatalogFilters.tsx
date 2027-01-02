import type { CatalogTarget, CatalogViewName } from '../../api'
import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import type { Catalog } from '../../hooks/useCatalog'
import { t } from '../../i18n'

const KINDS = ['', 'highway', 'background', 'pack'] as const

/** Which part of the catalog is shown. */
export default function CatalogFilters({ catalog: { query, filter, text, setText, data } }: { catalog: Catalog }) {
  return (
    <div className="flex flex-col gap-2" onKeyDown={arrowKeys}>
      <Segmented<CatalogViewName>
        label={t('catalog.view')} value={query.view} onChange={(view) => filter({ view })}
        options={[['videos', t('catalog.videos', { count: data?.videos ?? 0 })], ['links', t('catalog.links', { count: data?.links ?? 0 })]]}
      />
      {query.view === 'videos' ? (
        <Segmented
          label={t('catalog.scope')} value={query.owned ? 'mine' : 'all'} onChange={(scope) => filter({ owned: scope === 'mine' })}
          options={[['mine', t('catalog.mine', { count: data?.owned ?? 0 })], ['all', t('catalog.all')]]}
        />
      ) : (
        <Segmented<CatalogTarget | ''>
          label={t('catalog.kind')} value={query.target} onChange={(target) => filter({ target })} className="grid-cols-2 min-[40rem]:grid-cols-4"
          options={KINDS.map((id) => [id, id ? t(`catalog.target.${id}`) : t('catalog.all')] as const)}
        />
      )}
      <input className="input" data-focusable type="search" aria-label={t('catalog.search')} placeholder={t('catalog.search')} value={text} onChange={(e) => setText(e.target.value)} />
    </div>
  )
}
