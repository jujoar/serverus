import { useId, useState, type KeyboardEvent, type ReactNode, type Ref } from 'react'
import { t } from '../../i18n'
import type { ChartInstrument } from '../../types'
import Icon from '../Icon'
import AlbumArt from '../search/AlbumArt'
import SongDetail from './SongDetail'

interface Props {
  title: string
  artist?: string
  charter?: string
  art?: string // the cover's address
  instruments?: ChartInstrument[] | null
  leading?: ReactNode // before the cover, outside what opens the card
  status?: ReactNode // what cannot wait for the card to be opened
  banners?: ReactNode
  children: ReactNode // what an opened card adds: details and actions
  open?: boolean // given where it must outlast the card
  onOpenChange?: (open: boolean) => void
  className?: string
  ref?: Ref<HTMLLIElement>
  'data-item'?: string
  'data-download'?: string
}

/**
 * A song in any list: a summary that opens into its details and actions. A
 * button lies over the summary, so that the whole of it is one stop to press.
 */
export default function SongCard({ title, artist, charter, art, instruments, leading, status, banners, children, open, onOpenChange, className = '', ref, ...data }: Props) {
  const [own, setOwn] = useState(false)
  const opened = open ?? own
  const id = useId()
  const line = opened ? 'w-full break-words' : 'w-full truncate'

  function set(next: boolean, from: HTMLElement) {
    setOwn(next)
    onOpenChange?.(next)
    // Brings what opened into view, once it is there.
    const card = from.closest('li')
    if (next) setTimeout(() => card?.scrollIntoView({ block: 'nearest' }), 180)
  }

  function onKeyDown(e: KeyboardEvent<HTMLLIElement>) {
    // Not the Escape of a dialog or a list opened from the card.
    if (!opened || e.key !== 'Escape' || e.defaultPrevented || (e.target as Element).closest('dialog, [data-popup]')) return
    e.preventDefault()
    const toggle = e.currentTarget.querySelector<HTMLElement>('[data-song-toggle]')!
    toggle.focus()
    set(false, toggle)
  }

  return (
    <li ref={ref} className={`card flex scroll-mb-24 flex-col gap-2 p-2 sm:p-3 ${className}`} data-song data-row tabIndex={-1} onKeyDown={onKeyDown} {...data}>
      {banners}
      <div className="flex items-center gap-2">
        {leading}
        <div className="relative flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1.5 rounded-md sm:flex-nowrap" data-song-summary>
          <span className="size-12 shrink-0 sm:size-14"><AlbumArt key={art} url={art} /></span>
          <div className="flex min-w-0 flex-1 flex-col items-start">
            <p id={`${id}title`} className={`font-semibold ${line}`} title={title}>{title}</p>
            {artist && <p id={`${id}artist`} className={`text-sm ${line}`}>{artist}</p>}
            {charter && <p id={`${id}charter`} className={`text-xs text-muted ${line}`}>{t('song.chartedBy', { charter })}</p>}
            {status && <div id={`${id}status`} className="w-full">{status}</div>}
          </div>
          <Icon name="chevron" className={`song-chevron size-5 shrink-0 text-muted sm:order-1 ${opened ? 'rotate-180' : ''}`} />
          {/* Under the text when narrow, beside it when there is room. */}
          <div id={`${id}chart`} className="basis-full empty:hidden sm:basis-auto">
            <SongDetail instruments={instruments} />
          </div>
          <button
            type="button" className="absolute inset-0 z-1 w-full cursor-pointer rounded-md hover:bg-fg/5" data-focusable data-song-toggle
            aria-expanded={opened} aria-controls={opened ? `${id}more` : undefined}
            aria-labelledby={artist ? `${id}title ${id}artist` : `${id}title`} aria-describedby={`${id}charter ${id}status ${id}chart`}
            onClick={(e) => set(!opened, e.currentTarget)}
          />
        </div>
      </div>
      {opened && <div id={`${id}more`} className="song-more flex flex-col gap-2 border-t border-line pt-2" data-song-more>{children}</div>}
    </li>
  )
}
