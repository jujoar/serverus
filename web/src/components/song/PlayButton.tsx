import { toggle, usePlayer, type PlayItem } from '../../hooks/player'
import { t } from '../../i18n'
import Icon from '../Icon'

/** Plays and pauses a song, or a preview of one. */
export default function PlayButton({ item }: { item: PlayItem }) {
  const player = usePlayer()
  const current = player.item?.key === item.key && player.status !== 'error'
  const playing = current && player.status !== 'paused'
  const preview = item.previewMs !== undefined
  const label = t(playing ? 'player.pauseNamed' : preview ? 'player.previewNamed' : 'player.playNamed', { title: item.title })

  return (
    // The click itself starts the audio, so that a phone does not block it.
    <button type="button" className="btn-secondary px-3 text-sm" data-focusable data-play aria-label={label} onClick={() => toggle(item)}>
      <Icon name={playing ? 'pause' : 'play'} className="size-4 fill-current" />
      {t(playing ? 'player.pause' : preview ? 'player.preview' : 'player.resume')}
    </button>
  )
}
