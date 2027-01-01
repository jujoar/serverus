import { useEffect, useRef, useState } from 'react'
import { api, errorText, type DeleteMode, type Song, type SongScore } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import ImportButton from '../components/imports/ImportButton'
import Icon from '../components/Icon'
import Pagination from '../components/Pagination'
import ScanProgress from '../components/ScanProgress'
import Segmented from '../components/Segmented'
import GeneratorStatus from '../components/song/GeneratorStatus'
import { arrowKeys } from '../hooks/arrowKeys'
import { useGenerator } from '../hooks/generate'
import { useImports } from '../hooks/imports'
import { songKey, stopItem } from '../hooks/player'
import { PAGE_SIZES, useLibrary } from '../hooks/useLibrary'
import { useScanStatus } from '../hooks/useScanStatus'
import { useScoreSummaries } from '../hooks/useScoreSummaries'
import { t } from '../i18n'
import ConfirmDialog from './ConfirmDialog'
import GenerateMissing from './library/GenerateMissing'
import LibraryRow from './library/LibraryRow'
import RecentlyPlayed from './library/RecentlyPlayed'
import ScoreCardStudio from './scorecard/ScoreCardStudio'
import SongEditor from './SongEditor'

export default function LibraryView({ isAdmin }: { isAdmin: boolean }) {
  const [error, setError] = useState('')
  const { data, load, setPage, size, chooseSize, filter, setFilter, query, show, choose } = useLibrary(setError)
  // A function, so that the message follows a language change.
  const [notice, setNotice] = useState<{ text: () => string }>()
  const [busy, setBusy] = useState(false)
  const [doomed, setDoomed] = useState<{ song: Song; mode: DeleteMode }>()
  const [rescanning, setRescanning] = useState(false)
  const [editing, setEditing] = useState<Song>()
  const [sharing, setSharing] = useState<{ song: Song; score?: SongScore }>()
  // Asked again on coming back from the recent list, as there may be new ones.
  const scores = useScoreSummaries(show === 'recent' ? undefined : data?.songs)
  const [writable, setWritable] = useState(false)

  useEffect(() => {
    if (isAdmin) api.configStatus().then((s) => setWritable(!s.read_only), (e) => setError(errorText(e)))
  }, [isAdmin])
  const scan = useScanStatus(rescanning, load)
  // A batch changes many songs: list them anew once it ends.
  const batched = useGenerator().batch?.finished
  useEffect(() => {
    if (batched) void load()
  }, [batched, load])

  // Lists what an import has added, as it lands.
  const { revision } = useImports()
  const listed = useRef(revision)
  useEffect(() => {
    if (listed.current === revision) return
    listed.current = revision
    void load()
  }, [revision, load])

  async function run(action: () => Promise<() => string>) {
    setBusy(true)
    setError('')
    setNotice(undefined)
    try {
      setNotice({ text: await action() })
      await load()
    } catch (e) {
      setError(errorText(e))
    } finally {
      setBusy(false)
      setDoomed(undefined)
    }
  }

  // Read each time, as Settings may have changed it. Unknown: the stronger warning.
  async function askDelete(song: Song) {
    const mode = await api.deleteMode().then((d) => d.mode, () => 'permanent' as const)
    setDoomed({ song, mode })
  }

  async function rescan() {
    setRescanning(true)
    // Not through run: the library stays usable while the scan goes on.
    setError('')
    setNotice(undefined)
    try {
      const { synced } = await api.rescan()
      setNotice({ text: () => t('library.rescanDone', { count: synced }) })
      await load()
    } catch (e) {
      setError(errorText(e))
    } finally {
      setRescanning(false)
    }
  }

  const scanning = busy || rescanning || !!scan

  // Only where difficulties can be generated is there a list of the songs lacking them.
  const views: [typeof show, string][] = [['all', t('library.view.all')], ['recent', t('library.view.recent')], ['scored', t('library.view.scored')]]
  if (isAdmin && writable) views.push(['missing', t('library.view.missing')])

  return (
    <section className="flex flex-col gap-3">
      <ErrorBanner message={error} onDismiss={() => setError('')} onRetry={() => { setError(''); void load() }} />
      <div onKeyDown={arrowKeys}>
        <Segmented label={t('library.show')} className={views.length > 3 ? 'grid-cols-2 sm:grid-cols-4' : undefined} options={views} value={show} onChange={choose} />
      </div>
      <GeneratorStatus />
      {show === 'recent' ? <RecentlyPlayed isAdmin={isAdmin} onShare={(song, score) => setSharing({ song, score })} /> : (
        <>
          <div className="flex gap-2">
            <div className="relative min-w-0 flex-1">
              <Icon name="Search" className="pointer-events-none absolute top-3.5 left-3 size-5 text-muted" />
              <input className="input pl-10" type="search" data-focusable aria-label={t('library.filter')} placeholder={t('library.filterPlaceholder')} value={filter} onChange={(e) => setFilter(e.target.value)} />
            </div>
            {isAdmin && (
              // aria-disabled rather than disabled, which would drop the focus.
              <button className="btn-secondary shrink-0 px-3" data-focusable aria-label={t('library.rescan')} aria-disabled={scanning || undefined} onClick={() => !scanning && void rescan()}>
                <Icon name="refresh" />
                <span className="hidden sm:inline">{t('library.rescan')}</span>
              </button>
            )}
            {isAdmin && <ImportButton compact />}
          </div>
          {scan && <ScanProgress indexing={scan} />}
          {/* Always there: a live region that appears with its text may go unread. */}
          <p role="status" className={notice ? 'text-success' : 'sr-only'}>{notice?.text()}</p>
          {!data && !error && <p>{t('common.loading')}</p>}
          {data && (
            <div className="flex flex-wrap items-center justify-between gap-2">
              <p className="eyebrow">
                {t(query || show !== 'all' ? 'library.filtered' : 'library.count', { shown: data.total, count: data.library_total })}
              </p>
              <label className="flex items-center gap-2 text-sm font-semibold">
                {t('library.pageSize')}
                <select className="input w-auto" data-focusable value={size} onChange={(e) => chooseSize(Number(e.target.value))}>
                  {PAGE_SIZES.map((n) => <option key={n} value={n}>{n}</option>)}
                </select>
              </label>
            </div>
          )}
          <p role="status" className={data?.pending ? 'text-sm text-muted' : 'sr-only'}>
            {data?.pending ? t('played.matching', { count: data.pending }) : ''}
          </p>
          {show === 'missing' && data && (
            <>
              <p role="status" className={data.charts_pending ? 'text-sm text-muted' : 'sr-only'}>
                {data.charts_pending ? t('library.readingCharts', { count: data.charts_pending }) : ''}
              </p>
              {!data.total && !data.charts_pending && !query && <p className="card text-muted">{t('library.noMissing')}</p>}
              {data.total > 1 && !data.charts_pending && <GenerateMissing query={query} count={data.total} onError={setError} />}
            </>
          )}
          {show === 'scored' && data && !data.total && !data.pending && !query && (
            <p className="card text-muted">
              {data.score_status && data.score_status !== 'ok' ? `${t(`scoredata.${data.score_status}`, { count: 0 })}. ${t('played.setPath')}` : t('played.noScored')}
            </p>
          )}
          <ul className="flex flex-col gap-2" aria-label={t('library.songs')}>
            {data?.songs.map((song) => (
              <LibraryRow
                key={song.id} song={song} isAdmin={isAdmin} scores={scores[song.id]} onShare={() => setSharing({ song })}
                manage={isAdmin ? { busy, onEdit: () => setEditing(song), onDelete: () => void askDelete(song) } : undefined}
              />
            ))}
          </ul>
          {data && data.total > 0 && (
            <div className="flex flex-col items-center gap-2">
              {data.total_pages > 1 && <Pagination page={data.page} pages={data.total_pages} onPage={setPage} />}
              <p role="status" className="text-sm text-muted">{t('library.pageInfo', { page: data.page, pages: data.total_pages, count: data.total })}</p>
            </div>
          )}
        </>
      )}
      {sharing && <ScoreCardStudio song={sharing.song} score={sharing.score} onClose={() => setSharing(undefined)} />}
      {editing && <SongEditor songId={editing.id} title={editing.title} onClose={() => setEditing(undefined)} onSaved={() => void load()} />}
      {doomed && (
        <ConfirmDialog
          title={t('song.deleteTitle')}
          message={t(doomed.mode === 'recycle' ? 'song.recycleMessage' : 'song.deleteMessage', { title: doomed.song.title, artist: doomed.song.artist })}
          busy={busy}
          onCancel={() => setDoomed(undefined)}
          onConfirm={() => void run(async () => {
            stopItem(songKey(doomed.song.id))
            await api.deleteSong(doomed.song.id)
            return () => t(doomed.mode === 'recycle' ? 'library.recycled' : 'library.deleted', { title: doomed.song.title })
          })}
        />
      )}
    </section>
  )
}
