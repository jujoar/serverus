import { useEffect, useState } from 'react'
import { api, errorText, type CatalogEntry, type CatalogTarget, type Download } from '../../api'
import ErrorBanner from '../../components/ErrorBanner'
import Pagination from '../../components/Pagination'
import { useCatalog } from '../../hooks/useCatalog'
import { isActive, useDownloads } from '../../hooks/useDownloads'
import { t } from '../../i18n'
import ConfirmDialog from '../ConfirmDialog'
import CatalogFilters from './CatalogFilters'
import CatalogStatus from './CatalogStatus'
import LinkCard from './LinkCard'
import TimecodeCard from './TimecodeCard'
import ToolsDialog from './ToolsDialog'

type Wanted = { entry: CatalogEntry; target: CatalogTarget | '' }

/** The packs, visuals and video timecodes of community sheets. */
export default function CatalogView({ isAdmin, writable }: { isAdmin: boolean; writable: boolean }) {
  const catalog = useCatalog()
  const { data, error, notice, busy, run, load } = catalog
  const { data: downloads, refresh } = useDownloads()
  const [replacing, setReplacing] = useState<CatalogEntry>()
  const [needing, setNeeding] = useState<Wanted>() // waiting for the tools

  // The newest download of each entry; the queue lists the newest first.
  const jobs = new Map<string, Download>()
  downloads?.forEach((d) => d.provider_id === 'catalog' && !jobs.has(d.provider_song_id) && jobs.set(d.provider_song_id, d))
  // A finished one may have added a video to a song.
  const finished = [...jobs.values()].filter((d) => !isActive(d)).map((d) => d.id).join()
  useEffect(() => void (finished && load()), [finished])

  async function queue({ entry, target }: Wanted) {
    await run(() => api.downloadCatalogItem(entry.id, target), () => t('catalog.queued', { title: entry.title }))
    refresh()
  }

  // A YouTube video needs the tools, which are only installed when asked for.
  async function download(wanted: Wanted) {
    if (wanted.entry.host !== 'youtube') return queue(wanted)
    try {
      const tools = await api.toolsStatus()
      if (tools.ready) return queue(wanted)
      setNeeding(wanted)
    } catch (e) {
      catalog.setError(errorText(e))
    }
  }

  const askVideo = (entry: CatalogEntry) => (entry.song?.video ? setReplacing(entry) : void download({ entry, target: '' }))
  const apply = (entry: CatalogEntry) => void run(() => api.setVideoStart(entry.song!.id, entry.offset!), () => t('catalog.offsetApplied'))

  const pages = data ? Math.ceil(data.total / data.page_size) : 0
  const shared = { isAdmin, writable, busy }

  return (
    <div className="flex flex-col gap-3" data-catalog>
      <CatalogStatus catalog={catalog} isAdmin={isAdmin} />
      <ErrorBanner message={error} onDismiss={catalog.dismiss} onRetry={catalog.retry} />
      <p role="status" className={notice ? 'text-success' : 'sr-only'}>{notice?.text()}</p>
      {!data && !error && <p>{t('common.loading')}</p>}
      {data && !data.sheets.length && !catalog.reading && <p className="card text-muted">{t(isAdmin ? 'catalog.emptyHint' : 'catalog.emptyUser')}</p>}
      {data && data.sheets.length > 0 && (
        <>
          <CatalogFilters catalog={catalog} />
          {!data.items.length && <p className="card text-muted">{t(data.view === 'videos' && catalog.query.owned && !catalog.query.q ? 'catalog.noOwned' : 'catalog.none')}</p>}
          {data.view === 'videos' ? (
            <ul className="flex flex-col gap-2" aria-label={t('catalog.videos', { count: data.videos })}>
              {data.items.map((entry) => <TimecodeCard key={entry.id} entry={entry} job={jobs.get(entry.id)} {...shared} onDownload={askVideo} onApply={apply} />)}
            </ul>
          ) : (
            <ul className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,20rem),1fr))] gap-2" aria-label={t('catalog.links', { count: data.links })}>
              {data.items.map((entry) => (
                <LinkCard key={entry.id} entry={entry} job={jobs.get(entry.id)} {...shared}
                  onDownload={(entry, target) => void download({ entry, target })}
                  onImport={(url) => void run(() => api.addSheet(url), (sheet) => t('catalog.added', { name: sheet.name, count: sheet.items }))} />
              ))}
            </ul>
          )}
          {pages > 1 && <Pagination page={data.page} pages={pages} onPage={(page) => catalog.filter({ page })} />}
        </>
      )}
      {replacing && (
        <ConfirmDialog
          title={t('catalog.replaceTitle')} message={t('catalog.replaceMessage', { title: replacing.song!.title })} confirmLabel={t('video.replace')} tone="primary"
          busy={busy} onCancel={() => setReplacing(undefined)}
          onConfirm={() => { setReplacing(undefined); void download({ entry: replacing, target: '' }) }}
        />
      )}
      {needing && (
        <ToolsDialog
          title={needing.entry.song?.title || needing.entry.title} onClose={() => setNeeding(undefined)}
          onReady={() => { setNeeding(undefined); void queue(needing) }}
        />
      )}
    </div>
  )
}
