import { useState } from 'react'
import { leavePlayer } from '../hooks/gamepadActions'
import { canSetVolume, pause, resume, setVolume, stop, usePlayer } from '../hooks/player'
import { t } from '../i18n'
import Icon from './Icon'

/** The floating controls of whatever is playing. */
export default function PlayerBar() {
  const { item, status, error, volume } = usePlayer()
  const [adjustable] = useState(canSetVolume)
  if (!item) return null
  const paused = status === 'paused'

  return (
    <div data-player role="region" aria-label={t('player.label')} className="player-bar card fixed z-20 flex flex-col gap-2 p-3 shadow-2xl shadow-overlay-shadow">
      <div className="flex items-center gap-2">
        {status !== 'error' && (
          // aria-disabled rather than disabled, which would drop the focus.
          <button type="button" className="icon-btn" data-focusable aria-label={t(paused ? 'player.resume' : 'player.pause')} title={t(paused ? 'player.resume' : 'player.pause')}
            aria-disabled={status === 'loading' || undefined} onClick={paused ? resume : pause}>
            <Icon name={paused ? 'play' : 'pause'} />
          </button>
        )}
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-semibold" title={item.title}>{item.title}</p>
          <p className="truncate text-xs text-muted">{item.artist}</p>
        </div>
        <button type="button" className="icon-btn" data-focusable aria-label={t('player.stop')} title={t('player.stop')} onClick={() => { leavePlayer(); stop() }}>
          <Icon name="stop" />
        </button>
      </div>
      {status === 'loading' && <p role="status" className="text-xs text-muted">{t('player.loading')}</p>}
      {status === 'error' && <p role="alert" className="text-sm text-danger">{typeof error === 'string' ? t(error) : error?.text}</p>}
      {adjustable && status !== 'error' && (
        <label className="flex min-h-8 items-center gap-2">
          <Icon name="volume" className="size-4 text-muted" />
          <span className="sr-only">{t('player.volume')}</span>
          {/* The gamepad's D-pad moves it left and right. */}
          <input type="range" className="h-8 min-w-0 flex-1 cursor-pointer accent-(--accent-primary)" data-focusable min={0} max={1} step={0.05} value={volume}
            aria-valuetext={`${Math.round(volume * 100)}%`} onChange={(e) => setVolume(Number(e.target.value))} />
        </label>
      )}
    </div>
  )
}
