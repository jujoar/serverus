import { formatNumber, t } from '../../i18n'
import type { ChartInstrument } from '../../types'
import Icon from '../Icon'
import { difficultyName, instrumentName } from './chart'

// The color only decorates: the name is always written out.
const DOTS: Record<string, string> = {
  guitar: 'bg-(--fret-green)', guitarghl: 'bg-(--fret-green)', guitarcoop: 'bg-(--fret-blue)', guitarcoopghl: 'bg-(--fret-blue)',
  rhythm: 'bg-(--fret-yellow)', rhythmghl: 'bg-(--fret-yellow)', bass: 'bg-(--fret-red)', bassghl: 'bg-(--fret-red)',
  drums: 'bg-(--fret-orange)', keys: 'bg-(--fret-blue)', vocals: 'bg-(--fret-yellow)',
}
// Clone Hero's difficulty codes, easiest first.
const CODES = [['easy', 'E'], ['medium', 'M'], ['hard', 'H'], ['expert', 'X']] as const

function Badge({ instrument }: { instrument: ChartInstrument }) {
  const levels = CODES.filter(([id]) => instrument.tracks?.some((track) => track.difficulty === id))
  const names = levels.map(([id]) => difficultyName(id)).join(', ')
  const intensity = instrument.intensity === undefined ? '' : t('chart.intensity', { level: formatNumber(instrument.intensity) })

  return (
    <li className="flex max-w-full flex-wrap items-center gap-x-1.5 rounded-md border border-line-strong bg-page px-2 py-1 text-xs" title={[names, intensity].filter(Boolean).join(' · ')}>
      <span aria-hidden className={`size-2 shrink-0 rounded-full ${DOTS[instrument.name] ?? 'bg-muted'}`} />
      <span className="font-semibold break-words">{instrumentName(instrument)}</span>
      {levels.length > 0 && (
        <>
          <span aria-hidden className="font-mono font-bold tracking-wider text-secondary">{levels.map(([, code]) => code).join(' ')}</span>
          <span className="sr-only">: {names}</span>
        </>
      )}
      {instrument.intensity !== undefined && (
        <>
          <span aria-hidden className="flex items-center gap-0.5 border-l border-line-strong pl-1.5 font-mono font-bold">
            <Icon name="intensity" className="size-3" />
            {formatNumber(instrument.intensity)}
          </span>
          <span className="sr-only">, {intensity}</span>
        </>
      )}
    </li>
  )
}

export default function InstrumentBadges({ instruments, missing }: { instruments: ChartInstrument[]; missing?: boolean }) {
  return (
    <ul className="flex flex-wrap gap-1.5" aria-label={t('chart.instruments')}>
      {instruments.map((instrument) => <Badge key={instrument.name} instrument={instrument} />)}
      {missing && <li className="badge self-center border-warning/50 text-warning">{t('downchart.missing')}</li>}
    </ul>
  )
}
