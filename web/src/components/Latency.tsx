import type { Peer } from '../api'
import { formatDate, formatMillis, t } from '../i18n'
import Icon from './Icon'

// The bars and the word carry the level too, so color is never alone.
const LEVELS = {
  good: { bars: 3, tone: 'text-success' },
  moderate: { bars: 2, tone: 'text-warning' },
  high: { bars: 1, tone: 'text-danger' },
  offline: { bars: 0, tone: 'text-danger' },
}

const level = (ms?: number) => (ms === undefined ? 'offline' : ms < 60 ? 'good' : ms < 150 ? 'moderate' : 'high')

/** A peer's round trip time, or that it did not answer. */
export default function Latency({ peer }: { peer: Peer }) {
  if (!peer.latency_checked_at) {
    return (
      <span title={t('latency.unmeasured')}>
        <span aria-hidden>—</span>
        <span className="sr-only">{t('latency.unmeasured')}</span>
      </span>
    )
  }
  const ms = peer.latency_ms
  const name = level(ms)
  const { bars, tone } = LEVELS[name]
  return (
    <span className={`inline-flex flex-wrap items-center gap-x-1.5 font-semibold ${tone}`} title={t('latency.checked', { date: formatDate(peer.latency_checked_at) })}>
      {bars ? (
        <svg aria-hidden viewBox="0 0 14 12" className="h-3 w-3.5 shrink-0" stroke="currentColor">
          {[0, 1, 2].map((i) => (
            <rect key={i} x={i * 5 + 0.5} y={8.5 - i * 4} width="3" height={3 + i * 4} fill={i < bars ? 'currentColor' : 'none'} />
          ))}
        </svg>
      ) : <Icon name="close" className="size-3.5" />}
      {ms !== undefined && <span>{formatMillis(ms)} ·</span>}
      <span>{t(`latency.${name}`)}</span>
    </span>
  )
}
