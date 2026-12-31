import type { SearchResult } from '../../api'
import { chartKey } from '../../hooks/useBatch'
import { SOURCE_NAMES } from '../../hooks/useSources'
import { downloadable, picked, type Row } from '../../hooks/useSpotifyImport'
import { t } from '../../i18n'
import Check from '../Check'
import ManualLink from '../search/ManualLink'
import { formatDuration } from '../search/chart'

const LEVELS = [['easy', 'E'], ['medium', 'M'], ['hard', 'H'], ['expert', 'X']] as const

/** What tells the versions of a song apart, in one line. */
function version(chart: SearchResult) {
  const levels = LEVELS.filter(([id]) => chart.instruments?.some((i) => i.tracks?.some((track) => track.difficulty === id)))
  return [
    chart.charter || t('spotify.unknownCharter'),
    SOURCE_NAMES[chart.provider_id] ?? chart.provider_id,
    levels.map(([, code]) => code).join(' '),
    chart.duration_ms ? formatDuration(chart.duration_ms) : '',
    chart.owned === 'exact' ? t('song.owned.exact') : '',
  ].filter(Boolean).join(' · ')
}

function status(row: Row): [string, string] | undefined {
  switch (row.status) {
    case 'waiting': return [t('spotify.waiting'), 'text-muted']
    case 'searching': return [t('spotify.searching'), 'border-info/60 text-info']
    case 'library': return [t('song.owned.exact'), 'border-success/60 text-success']
    case 'queued': return [t('spotify.queued'), 'border-success/60 text-success']
    case 'failed': return [t('spotify.failed'), 'border-danger/60 text-danger']
  }
  if (!row.candidates.length) return [t('spotify.unmatched'), 'border-warning/60 text-warning']
  if (!downloadable(row).length) return [t('spotify.manualOnly'), 'border-warning/60 text-warning']
  if (picked(row)?.owned === 'exact') return [t('song.owned.exact'), 'border-success/60 text-success']
}

interface Props {
  row: Row
  onCheck: () => void
  onChoose: (key: string) => void
  onFind: () => void // searches for a song the library has
}

export default function TrackRow({ row, onCheck, onChoose, onFind }: Props) {
  const { track } = row
  const versions = row.status === 'done' ? downloadable(row) : []
  const manual = row.status === 'done' && !versions.length ? row.candidates.find((c) => c.external_url) : undefined
  const badge = status(row)
  const title = { title: track.title }

  return (
    <li className="flex flex-col gap-1.5 rounded-md border border-line p-2" data-row tabIndex={-1}>
      <div className="flex flex-wrap items-start gap-x-2 gap-y-1">
        <Check checked={row.checked} disabled={!versions.length} label={t(versions.length ? 'batch.select' : 'spotify.cannotSelect', title)} onClick={onCheck} className="h-11 w-8" />
        {/* The basis sends the badge to its own line before the title is squeezed. */}
        <div className="min-w-0 flex-1 basis-32">
          <p className="font-semibold break-words">{track.title}</p>
          <p className="text-sm break-words text-muted">{[track.artist, track.duration_ms ? formatDuration(track.duration_ms) : ''].filter(Boolean).join(' · ')}</p>
        </div>
        {badge && <span className={`badge normal-case ${badge[1]}`}>{badge[0]}</span>}
      </div>
      {versions.length > 1 ? (
        <select className="input text-sm" data-focusable aria-label={t('spotify.version', title)} value={row.pick} onChange={(e) => onChoose(e.target.value)}>
          {versions.map((chart) => <option key={chartKey(chart)} value={chartKey(chart)}>{version(chart)}</option>)}
        </select>
      ) : versions.length === 1 && <p className="pl-10 text-xs break-words text-muted">{version(versions[0])}</p>}
      {manual?.external_url && (
        <div className="flex flex-wrap items-center gap-2 pl-10">
          <p className="min-w-0 flex-1 basis-40 text-xs break-words text-muted">{version(manual)}</p>
          <ManualLink url={manual.external_url} title={track.title} className="text-sm" />
        </div>
      )}
      {row.status === 'library' && (
        <button type="button" className="btn-ghost self-start px-3 text-sm" data-focusable aria-label={t('spotify.findAnywayNamed', title)} onClick={onFind}>
          {t('spotify.findAnyway')}
        </button>
      )}
    </li>
  )
}
