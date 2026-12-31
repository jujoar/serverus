import { toggle, usePlayer, type PlayItem } from '../hooks/player'
import { t } from '../i18n'
import Icon from './Icon'
import AlbumArt from './search/AlbumArt'

/** A song's cover, which plays and pauses it. */
export default function CoverButton({ art, item }: { art?: string; item: PlayItem }) {
  const player = usePlayer()
  const current = player.item?.key === item.key && player.status !== 'error'
  const playing = current && player.status !== 'paused'
  const label = t(playing ? 'player.pauseNamed' : item.previewMs === undefined ? 'player.playNamed' : 'player.previewNamed', { title: item.title })

  return (
    // The click itself starts the audio, so that a phone does not block it.
    <button type="button" className="relative size-16 shrink-0 cursor-pointer self-start rounded-md sm:size-20" data-focusable aria-label={label} title={label} onClick={() => toggle(item)}>
      <AlbumArt key={art} url={art} />
      <span aria-hidden className={`absolute right-1 bottom-1 grid size-7 place-items-center rounded-full border-2 border-page bg-accent text-accent-ink ${current ? 'ring-2 ring-accent' : ''}`}>
        <Icon name={playing ? 'pause' : 'play'} className="size-3.5 fill-current" />
      </span>
    </button>
  )
}
