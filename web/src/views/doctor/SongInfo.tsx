import type { DoctorSong } from '../../api'
import { difficultyName, instrumentName } from '../../components/search/chart'
import { formatBytes, t, type Key } from '../../i18n'

export const reasonText = (reason: string) => t(`doctor.reason.${reason}` as Key)

/** Why a song is broken, one badge each. */
export function Reasons({ reasons }: { reasons: string[] }) {
  return reasons.map((reason) => (
    <span key={reason} className="badge border-warning/60 text-warning normal-case">{reasonText(reason)}</span>
  ))
}

function extras(song: DoctorSong) {
  return [
    song.stems > 1 && t('doctor.stems', { count: song.stems }),
    song.art && t('doctor.art'),
    song.video && t('doctor.video'),
    song.lyrics && t('feature.lyrics'),
  ].filter(Boolean)
}

const track = ({ instrument, difficulties }: DoctorSong['tracks'][number]) =>
  instrumentName({ name: instrument }) + (difficulties.length ? ` (${difficulties.map(difficultyName).join(', ')})` : '')

/** What tells one copy of a song from another. */
export default function SongInfo({ song }: { song: DoctorSong }) {
  const rows = [
    [t('search.field.charter'), song.charter || t('chart.unknown')],
    [t('chart.instruments'), song.tracks.map(track).join(' · ') || t('doctor.none')],
    [t('doctor.extras'), extras(song).join(' · ') || t('doctor.none')],
    [t('doctor.size'), formatBytes(song.size)],
  ]
  return (
    <dl className="grid grid-cols-[minmax(0,auto)_minmax(0,1fr)] gap-x-3 gap-y-1 text-sm">
      {rows.map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="break-words text-muted">{label}</dt>
          <dd className="min-w-0 break-words">{value}</dd>
        </div>
      ))}
    </dl>
  )
}
