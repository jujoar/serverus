import { useEffect, useRef, useState } from 'react'
import { useLocale } from '../i18n'
import { fileName, SIZES, type Aspect, type CardData, type CardStyle } from '../scorecard/card'
import { drawCard } from '../scorecard/draw'
import { paletteFor } from '../scorecard/palette'

/**
 * Draws the card on the returned canvas and keeps its PNG ready, so that copying
 * and sharing still happen within the click that asked. art is undefined while
 * it loads.
 */
export function useCardImage(data: CardData, art: ImageBitmap | null | undefined, aspect: Aspect, style: CardStyle) {
  const canvas = useRef<HTMLCanvasElement>(null)
  const [file, setFile] = useState<File>()
  const locale = useLocale()
  const content = JSON.stringify(data)

  useEffect(() => {
    const el = canvas.current
    if (!el || art === undefined) return
    setFile(undefined)
    const { width, height } = SIZES[aspect]
    if (el.width !== width || el.height !== height) Object.assign(el, { width, height })
    drawCard(el.getContext('2d')!, data, art, aspect, paletteFor(style))
    let stale = false
    // Waits for typing to pause before encoding.
    const timer = window.setTimeout(() => {
      el.toBlob((blob) => {
        if (blob && !stale) setFile(new File([blob], fileName(data.artist, data.title, aspect), { type: 'image/png' }))
      }, 'image/png')
    }, 150)
    return () => {
      stale = true
      window.clearTimeout(timer)
    }
  }, [content, art, aspect, style, locale])

  return { canvas, file }
}
