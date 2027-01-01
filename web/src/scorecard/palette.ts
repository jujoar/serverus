import type { CardStyle } from './card'

export interface Palette {
  canvas: string
  surface: string
  line: string
  text: string
  secondary: string
  muted: string
  accent: string
  onAccent: string
  warning: string
  star: string
  frets: string[]
}

/** Reads the tokens of a theme in themes.css, whichever theme the app is in. */
export function paletteFor(style: CardStyle): Palette {
  const probe = document.createElement('div')
  probe.dataset.theme = style
  probe.hidden = true
  document.body.append(probe)
  const css = getComputedStyle(probe)
  const token = (name: string) => css.getPropertyValue(`--${name}`).trim()
  const palette = {
    canvas: token('bg-canvas'),
    surface: token('bg-surface'),
    line: token('border-strong'),
    text: token('text-primary'),
    secondary: token('text-secondary'),
    muted: token('text-muted'),
    accent: token('accent-primary'),
    onAccent: token('text-on-accent'),
    warning: token('status-warning'),
    star: token('fret-yellow'),
    frets: ['green', 'red', 'yellow', 'blue', 'orange'].map((fret) => token(`fret-${fret}`)),
  }
  probe.remove()
  return palette
}
