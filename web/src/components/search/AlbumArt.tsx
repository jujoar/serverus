import { useState } from 'react'
import Icon from '../Icon'

const FRETS = ['bg-(--fret-green)', 'bg-(--fret-red)', 'bg-(--fret-yellow)', 'bg-(--fret-blue)', 'bg-(--fret-orange)']

/** Decorative: the title beside it names the song. */
export default function AlbumArt({ url }: { url?: string }) {
  const [failed, setFailed] = useState(false)

  return (
    <div aria-hidden className="size-16 shrink-0 overflow-hidden rounded-md border border-line-strong bg-page sm:size-20">
      {url && !failed ? (
        <img src={url} alt="" className="size-full object-cover" loading="lazy" decoding="async" referrerPolicy="no-referrer" onError={() => setFailed(true)} />
      ) : (
        <div className="flex size-full flex-col items-center justify-center gap-2">
          <Icon name="note" className="size-7 text-muted" />
          <span className="flex gap-1">
            {FRETS.map((color) => <span key={color} className={`size-1.5 rounded-full ${color}`} />)}
          </span>
        </div>
      )}
    </div>
  )
}
