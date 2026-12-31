import { useState } from 'react'
import { formatNumber, t } from '../../i18n'
import type { SearchResult } from '../../types'
import Icon from '../Icon'
import { difficultyName, formatDuration, formatNps, formatOffset, instrumentName } from './chart'

const FEATURES = ['solo_sections', 'lyrics', 'forced_notes', 'tap_notes', 'open_notes', 'video_background'] as const

interface PickProps {
  label: string
  options: (readonly [string, string])[]
  value: string
  onChange: (value: string) => void
}

/** A compact choice, as text when there is nothing to choose. The gamepad's A cycles it. */
function Pick({ label, options, value, onChange }: PickProps) {
  if (options.length < 2) return <p className="flex min-h-12 items-center px-1 text-sm font-semibold">{options[0]?.[1]}</p>
  return (
    <select className="input text-sm" data-focusable aria-label={label} value={value} onChange={(e) => onChange(e.target.value)}>
      {options.map(([id, text]) => <option key={id} value={id}>{text}</option>)}
    </select>
  )
}

function Metric({ label, value, note }: { label: string; value?: string; note?: string }) {
  return (
    <div className="lcd min-w-0">
      <dt className="font-sans text-xs break-words text-muted">{label}</dt>
      <dd className="text-lg font-semibold">
        {value ?? (
          <>
            <span aria-hidden>—</span>
            <span className="sr-only">{t('chart.unknown')}</span>
          </>
        )}
      </dd>
      {note && <dd className="font-sans text-xs break-words text-muted">{note}</dd>}
    </div>
  )
}

export default function ChartDetails({ song }: { song: SearchResult }) {
  const [picked, setPicked] = useState({ instrument: '', difficulty: '' })
  const playable = song.instruments?.filter((i) => i.tracks?.length) ?? []
  const instrument = playable.find((i) => i.name === picked.instrument) ?? playable[0]
  // Tracks come hardest first, so the default is the Expert of the first instrument.
  const track = instrument?.tracks?.find((tr) => tr.difficulty === picked.difficulty) ?? instrument?.tracks?.[0]

  const known = FEATURES.filter((id) => song.features[id] !== undefined)
  const present = known.filter((id) => song.features[id])

  return (
    <div className="flex flex-col gap-3 border-t border-line pt-3">
      {/* Whose numbers follow: they differ per instrument and difficulty. */}
      {track && (
        <div className="grid gap-2 min-[30rem]:grid-cols-2">
          <Pick label={t('chart.instrument')} options={playable.map((i) => [i.name, instrumentName(i)] as const)}
            value={instrument.name} onChange={(name) => setPicked({ ...picked, instrument: name })} />
          <Pick label={t('chart.difficulty')} options={[...instrument.tracks!].reverse().map((tr) => [tr.difficulty, difficultyName(tr.difficulty)] as const)}
            value={track.difficulty} onChange={(difficulty) => setPicked({ instrument: instrument.name, difficulty })} />
        </div>
      )}
      <dl className="grid grid-cols-2 gap-2 sm:grid-cols-4">
        <Metric label={t('chart.duration')} value={song.duration_ms ? formatDuration(song.duration_ms) : undefined}
          note={song.offset_ms ? t('chart.offset', { value: formatOffset(song.offset_ms) }) : undefined} />
        <Metric label={t('chart.avgNps')} value={track?.avg_nps === undefined ? undefined : formatNps(track.avg_nps)} />
        <Metric label={t('chart.maxNps')} value={track?.max_nps === undefined ? undefined : formatNps(track.max_nps)} />
        <Metric label={t('chart.notes')} value={track && formatNumber(track.notes)} />
      </dl>
      {present.length > 0 ? (
        <ul className="flex flex-wrap gap-1.5" aria-label={t('chart.features')}>
          {present.map((id) => (
            <li key={id} className="flex items-center gap-1 rounded-md border border-line-strong bg-surface-hover px-2 py-1 text-xs font-semibold">
              <Icon name="check" className="size-3.5 text-accent" />
              {t(`feature.${id}`)}
            </li>
          ))}
        </ul>
      ) : (
        <p className="text-sm text-muted">{known.length ? t('chart.noFeatures') : `${t('chart.features')}: ${t('chart.unknown')}`}</p>
      )}
    </div>
  )
}
