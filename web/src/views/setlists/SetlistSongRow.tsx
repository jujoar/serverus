import { useContext, useEffect, useState } from 'react'
import { artUrl, songAudio, type SetlistItem } from '../../api'
import Icon from '../../components/Icon'
import PlayButton from '../../components/song/PlayButton'
import SongCard from '../../components/song/SongCard'
import SongFacts from '../../components/song/SongFacts'
import { asGenerated, useGenerator } from '../../hooks/generate'
import { songKey } from '../../hooks/player'
import { EditVideo } from '../../hooks/songVideo'
import { t } from '../../i18n'

const MIN_SPEED = 5
const MAX_SPEED = 5000
const STEP = 5

const clamp = (speed: number) => Math.min(Math.max(Math.round(speed), MIN_SPEED), MAX_SPEED)

/** The name a setlist entry goes by, installed here or not. */
export const itemTitle = (item: SetlistItem) => item.title || t('setlists.unknownSong')

function Speed({ value, title, busy, onChange }: { value: number; title: string; busy: boolean; onChange: (speed: number) => void }) {
  const [draft, setDraft] = useState(String(value))
  useEffect(() => setDraft(String(value)), [value])

  function commit(next: number) {
    const speed = Number.isFinite(next) && next > 0 ? clamp(next) : value
    setDraft(String(speed))
    if (speed !== value && !busy) onChange(speed)
  }

  const step = (by: number, label: 'setlists.slower' | 'setlists.faster', off: boolean) => (
    <button type="button" className="icon-btn aria-disabled:cursor-default aria-disabled:opacity-(--disabled-opacity)" data-focusable data-action={label} aria-label={t(label, { title })} aria-disabled={off || busy || undefined} onClick={() => !off && commit(value + by)}>
      <span aria-hidden className="text-xl leading-none font-bold">{by < 0 ? '−' : '+'}</span>
    </button>
  )

  return (
    <div role="group" aria-label={t('setlists.speedFor', { title })} className="flex items-center gap-1">
      {step(-STEP, 'setlists.slower', value <= MIN_SPEED)}
      <input
        className="input h-11 min-h-11 w-18 px-1 text-center font-mono tabular-nums" type="number" inputMode="numeric" min={MIN_SPEED} max={MAX_SPEED} step={STEP}
        data-focusable aria-label={t('setlists.speedFor', { title })} value={draft}
        onChange={(e) => setDraft(e.target.value)} onBlur={() => commit(Number(draft))}
        onKeyDown={(e) => e.key === 'Enter' && commit(Number(draft))}
      />
      <span aria-hidden className="text-sm text-muted">%</span>
      {step(STEP, 'setlists.faster', value >= MAX_SPEED)}
    </div>
  )
}

interface Props {
  item: SetlistItem
  id: string // tells this entry from another of the same song
  position: number // from 1
  count: number
  matching: boolean // the library has not all been looked through
  busy: boolean
  // Absent where the setlist cannot be edited.
  edit?: {
    onMove: (by: -1 | 1) => void
    onSpeed: (speed: number) => void
    onRemove: () => void
  }
}

export default function SetlistSongRow({ item, id, position, count, matching, busy, edit }: Props) {
  const generator = useGenerator()
  const editVideo = useContext(EditVideo)
  const song = item.song && asGenerated(item.song, generator)
  const title = itemTitle(item)

  const move = (by: -1 | 1, off: boolean) => (
    <button type="button" className="icon-btn aria-disabled:cursor-default aria-disabled:opacity-(--disabled-opacity)" data-focusable data-action={by < 0 ? 'up' : 'down'} aria-label={t(by < 0 ? 'setlists.moveUp' : 'setlists.moveDown', { title })} aria-disabled={off || busy || undefined} onClick={() => !off && !busy && edit?.onMove(by)}>
      <Icon name={by < 0 ? 'up' : 'chevron'} />
    </button>
  )

  const place = (
    <span className="w-6 shrink-0 text-center font-mono text-sm text-muted tabular-nums">
      <span className="sr-only">{t('setlists.position', { position })} </span>
      <span aria-hidden>{position}</span>
    </span>
  )

  return (
    <SongCard
      title={title} artist={item.artist} charter={song?.charter} art={song && artUrl(song.id, song.file_hash)} instruments={song?.instruments}
      leading={place} data-item={id}
      status={!song && <p className={`badge ${matching ? '' : 'border-warning/50 text-warning'}`}>{t(matching ? 'setlists.matching' : 'setlists.notHere')}</p>}
    >
      {song && <SongFacts album={song.album} year={song.year} genre={song.genre} durationMs={song.duration_ms} fileType={song.file_type} fileSize={song.file_size} video={song.video} />}
      {song?.needs_downchart && <p><span className="badge border-warning/50 text-warning">{t('downchart.missing')}</span></p>}
      {!song && !item.title && <p className="font-mono text-xs break-all text-muted">{item.song_md5 || item.song_sha1}</p>}
      <div className="flex flex-wrap items-center justify-between gap-2">
        {song && <PlayButton item={{ key: songKey(song.id), title: song.title, artist: song.artist, source: songAudio(song.id) }} />}
        {song && editVideo && (
          <button type="button" className="btn-secondary px-3 text-sm" data-focusable data-video aria-haspopup="dialog" aria-label={t('video.manageFor', { title })} onClick={() => editVideo(song)}>{t('video.manage')}</button>
        )}
        {edit ? <Speed value={item.speed_pct} title={title} busy={busy} onChange={edit.onSpeed} /> : <span className="badge">{t('setlists.speedValue', { speed: item.speed_pct })}</span>}
        {edit && (
          <div className="ml-auto flex gap-2">
            {move(-1, position === 1)}
            {move(1, position === count)}
            <button type="button" className="btn-secondary px-3 text-sm text-danger" data-focusable data-quick-delete="remove" aria-label={t('action.removeNamed', { name: title })} aria-disabled={busy || undefined} onClick={() => !busy && edit.onRemove()}>{t('action.remove')}</button>
          </div>
        )}
      </div>
    </SongCard>
  )
}
