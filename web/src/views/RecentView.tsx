import { useState } from 'react'
import { api, type Song, type SongScore } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import Segmented from '../components/Segmented'
import GeneratorStatus from '../components/song/GeneratorStatus'
import { arrowKeys } from '../hooks/arrowKeys'
import { songKey, stopItem } from '../hooks/player'
import { useVideoChanges } from '../hooks/songVideo'
import { usePhone } from '../hooks/usePhone'
import { usePlayHistory } from '../hooks/usePlayHistory'
import { useAction } from '../hooks/usePolled'
import { useStoredFlag } from '../hooks/useStoredFlag'
import { t } from '../i18n'
import DeleteSongDialog, { askDelete, deletedText, type Doomed } from './DeleteSongDialog'
import RecentRow from './recent/RecentRow'
import ScoreCardStudio from './scorecard/ScoreCardStudio'
import SongEditor from './SongEditor'

// How many rows are listed at first, and how many more each time.
const STEP = 50

export default function RecentView({ isAdmin }: { isAdmin: boolean }) {
  const [device, setDevice] = useState('')
  const [allHistory, setAllHistory] = useStoredFlag('serverus.recentAll')
  const [limit, setLimit] = useState(STEP)
  const { data, error, refresh } = usePlayHistory(device, allHistory ? undefined : 24, limit)
  const { busy, error: failed, run, dismiss } = useAction(refresh)
  const [notice, setNotice] = useState<{ text: () => string }>()
  const [doomed, setDoomed] = useState<Doomed>()
  const [editing, setEditing] = useState<Song>()
  const [sharing, setSharing] = useState<{ song: Song; score?: SongScore; players?: SongScore[] }>()
  const phone = usePhone()
  useVideoChanges(refresh)

  function chooseDevice(key: string) {
    setDevice(key)
    setLimit(STEP)
  }

  function chooseWindow(value: 'day' | 'all') {
    setAllHistory(value === 'all')
    setLimit(STEP)
  }

  async function remove(target: Doomed) {
    setNotice(undefined)
    stopItem(songKey(target.song.id))
    if (await run(() => api.deleteSong(target.song.id))) setNotice({ text: deletedText(target) })
    setDoomed(undefined)
  }

  const empty = data?.total === 0 && !data.pending
  // Badges only where there is something to tell apart from Clone Hero.
  const showGame = !!data?.games.includes('yarg')

  return (
    <section className="flex flex-col gap-3">
      <ErrorBanner message={failed || error} onDismiss={failed ? dismiss : undefined} onRetry={refresh} />
      <GeneratorStatus />
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
        <select className="input min-w-0 sm:flex-1" data-focusable aria-label={t('recent.filter')} value={device} onChange={(e) => chooseDevice(e.target.value)}>
          <option value="">{t('recent.allDevices')}</option>
          {data?.devices.map((d) => <option key={d.key} value={d.key}>{d.name}</option>)}
        </select>
        <div onKeyDown={arrowKeys}>
          <Segmented label={t('recent.window')} options={[['day', t('recent.last24h')], ['all', t('recent.allHistory')]]} value={allHistory ? 'all' : 'day'} onChange={chooseWindow} />
        </div>
      </div>
      {!data && !error && <p>{t('common.loading')}</p>}
      {/* Always there: a live region that appears with its text may go unread. */}
      <p role="status" className={notice ? 'text-success' : 'sr-only'}>{notice?.text()}</p>
      <p role="status" className={data?.pending ? 'text-sm text-muted' : 'sr-only'}>
        {data?.pending ? t('played.matching', { count: data.pending }) : ''}
      </p>
      {empty && (data.devices.length === 0 ? (
        <div className="card flex flex-col gap-2 text-muted">
          <p>{t('recent.empty')}</p>
          {data.score_status && data.score_status !== 'ok' && data.yarg_status !== 'ok' && (
            <p className="text-sm">{t(`scoredata.${data.score_status}`, { count: 0 })}. {t('played.setPath')}</p>
          )}
        </div>
      ) : (
        !allHistory && <p className="card text-muted">{t('recent.noneRecent')}</p>
      ))}
      <ul className="flex flex-col gap-2">
        {data?.plays.map((play, i) => (
          <RecentRow
            key={play.id} play={play} showGame={showGame} last={i === 0} isAdmin={isAdmin} busy={busy}
            onShare={phone ? (song) => setSharing({ song, score: play.score, players: play.players }) : undefined}
            onEdit={setEditing}
            onDelete={(song) => void askDelete(song).then(setDoomed)}
          />
        ))}
      </ul>
      {data && data.total > data.plays.length && (
        <button type="button" className="btn-secondary self-center" data-focusable onClick={() => setLimit(limit + STEP)}>{t('search.loadMore')}</button>
      )}
      {sharing && <ScoreCardStudio {...sharing} onClose={() => setSharing(undefined)} />}
      {editing && <SongEditor songId={editing.id} title={editing.title} onClose={() => setEditing(undefined)} onSaved={refresh} />}
      {doomed && <DeleteSongDialog doomed={doomed} busy={busy} onCancel={() => setDoomed(undefined)} onConfirm={() => void remove(doomed)} />}
    </section>
  )
}
