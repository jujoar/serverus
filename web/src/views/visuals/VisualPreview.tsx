import { useEffect, useRef, useState } from 'react'
import type { Visual } from '../../api'
import Icon from '../../components/Icon'
import { useVideoThumb } from '../../hooks/useVideoThumb'
import { t } from '../../i18n'

// Only one video plays at a time.
let playing: (() => void) | undefined

/**
 * A still of a video, which plays muted while pointed at, and on a press. A
 * video this browser cannot show says so.
 */
function VideoPreview({ visual }: { visual: Visual }) {
  const box = useRef<HTMLDivElement>(null)
  const still = useVideoThumb(visual.url, box)
  const [on, setOn] = useState(false)
  const [broken, setBroken] = useState(false)
  const halt = useRef(() => setOn(false))

  function play() {
    if (playing !== halt.current) playing?.()
    playing = halt.current
    setBroken(false)
    setOn(true)
  }
  useEffect(() => () => {
    if (playing === halt.current) playing = undefined
  }, [])

  return (
    <div ref={box} className="relative aspect-video overflow-hidden rounded-md bg-page" onMouseEnter={play} onMouseLeave={halt.current}>
      {still && !on && <img src={still} alt="" className="size-full object-cover" />}
      {on && !broken && <video src={visual.url} className="size-full object-cover" autoPlay muted loop playsInline onError={() => setBroken(true)} />}
      {(broken || (still === '' && !on)) && <p className="grid size-full place-items-center p-2 text-center text-xs text-muted">{t('visuals.noPreview')}</p>}
      <button
        type="button" className="absolute inset-0 grid w-full cursor-pointer place-items-center rounded-md" data-focusable data-preview
        aria-label={t('visuals.previewNamed', { name: visual.name })} aria-pressed={on}
        onClick={() => (on ? setOn(false) : play())} onBlur={halt.current}
      >
        {!on && still !== '' && <span className="grid size-11 place-items-center rounded-full bg-page/80"><Icon name="play" /></span>}
      </button>
    </div>
  )
}

export default function VisualPreview({ visual, contain }: { visual: Visual; contain: boolean }) {
  const [broken, setBroken] = useState(false)
  if (visual.kind === 'video') return <VideoPreview visual={visual} />
  return (
    <div className="aspect-video overflow-hidden rounded-md bg-page">
      {broken ? (
        <p className="grid size-full place-items-center p-2 text-center text-xs text-muted">{t('visuals.noPreview')}</p>
      ) : (
        // A highway is a tall strip: shown whole.
        <img src={visual.url} alt="" loading="lazy" decoding="async" className={`size-full ${contain ? 'object-contain' : 'object-cover'}`} onError={() => setBroken(true)} />
      )}
    </div>
  )
}
