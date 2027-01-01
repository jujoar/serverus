import { formatNumber, t } from '../../i18n'
import type { ChartInstrument } from '../../types'
import Icon, { type IconName } from '../Icon'
import { difficultyName, formatDuration, instrumentName } from '../search/chart'

// Clone Hero's difficulty codes, easiest first.
const LEVELS = [['easy', 'E'], ['medium', 'M'], ['hard', 'H'], ['expert', 'X']] as const

// The instruments every row shows. Color only decorates: each has its own icon.
const METERS: { name: IconName; color: string }[] = [
  { name: 'guitar', color: 'text-(--fret-green)' },
  { name: 'bass', color: 'text-(--fret-red)' },
  { name: 'drums', color: 'text-(--fret-orange)' },
  { name: 'keys', color: 'text-(--fret-blue)' },
  { name: 'vocals', color: 'text-(--fret-yellow)' },
]
const DOTS = [1, 2, 3, 4, 5, 6]

function Meter({ name, color, instrument }: { name: string; color: string; instrument?: ChartInstrument }) {
  const level = instrument?.intensity
  const what = { instrument: instrumentName(instrument ?? { name }), level: formatNumber(level ?? 0) }
  const text = t(!instrument ? 'chart.absent' : level === undefined ? 'chart.unrated' : 'chart.intensityOf', what)

  return (
    <li className={`flex flex-col items-center gap-1 ${instrument ? '' : 'opacity-35'}`} title={text}>
      <Icon name={name as IconName} className={`size-5 ${instrument ? color : 'text-muted'}`} />
      {/* Filled or hollow, so that the count does not rest on color. */}
      <span aria-hidden className={`flex gap-px ${color}`}>
        {DOTS.map((dot) => (
          <span key={dot} className={`size-1.5 rounded-full border border-current ${level !== undefined && dot <= level ? 'bg-current' : ''}`} />
        ))}
      </span>
      <span className="sr-only">{text}</span>
    </li>
  )
}

interface Props {
  instruments?: ChartInstrument[] | null // null: not read yet, so nothing is said
  durationMs?: number
  /** Some part lacks difficulties; said when the pills alone would not show it. */
  incomplete?: boolean
}

/**
 * What every list of songs shows of a chart: its length, which difficulties are
 * charted, and how hard each main instrument is.
 */
export default function SongDetail({ instruments, durationMs, incomplete }: Props) {
  if (!instruments && !durationMs) return null
  const charted = LEVELS.filter(([id]) => instruments?.some((i) => i.tracks?.some((track) => track.difficulty === id)))
  const levels = charted.map(([id]) => difficultyName(id)).join(', ')
  const described = levels ? t('search.charted', { levels }) : t('search.noLevels')

  return (
    <div data-song-detail className="flex flex-wrap items-center gap-x-4 gap-y-2 sm:flex-col sm:items-end">
      <div className="flex items-center gap-2">
        {!!durationMs && (
          <p className="badge text-secondary tabular-nums" title={t('chart.duration')}>
            <span className="sr-only">{t('chart.duration')} </span>
            {formatDuration(durationMs)}
          </p>
        )}
        {instruments && (
          <p className="flex gap-1" title={described}>
            {LEVELS.map(([id, code]) => (
              <span key={id} aria-hidden className={`grid size-6 place-items-center rounded-full border font-mono text-xs font-bold ${charted.some(([c]) => c === id) ? 'border-accent bg-accent text-accent-ink' : 'border-dashed border-line-strong text-muted'}`}>
                {code}
              </span>
            ))}
            <span className="sr-only">{described}</span>
          </p>
        )}
      </div>
      {instruments && (
        <ul className="flex gap-1.5" aria-label={t('chart.meters')}>
          {METERS.map(({ name, color }) => <Meter key={name} name={name} color={color} instrument={instruments.find((i) => i.name === name)} />)}
        </ul>
      )}
      {incomplete && charted.length === LEVELS.length && <p className="badge border-warning/50 text-warning">{t('downchart.missing')}</p>}
    </div>
  )
}
