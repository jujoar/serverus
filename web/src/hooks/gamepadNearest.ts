// Where the D-pad goes: the closest control in the direction pressed.
import { stops } from './focus'

// What floats over the page: the player, the import notices, and the batch bar
// once it has stuck to the top.
export const LAYERS = '[data-player], [data-toasts], [data-sticky]'

function layerOf(el: Element) {
  const layer = el.closest<HTMLElement>(LAYERS)
  if (!layer?.matches('[data-sticky]')) return layer
  return layer.getBoundingClientRect().top <= (parseFloat(getComputedStyle(layer).top) || 0) + 1 ? layer : null
}

// How far apart the spans a..b and c..d are; 0 if they overlap.
const gap = (a: number, b: number, c: number, d: number) => Math.max(0, c - b, a - d)

// How wide a control counts for a move up or down: as its whole row if it is
// alone there, so that a cover at the left end of one row and a button at the
// right end of the next are still one below the other.
function span(el: Element) {
  const row = el.closest('[data-row]')
  return (row && stops(row).length === 1 ? row : el).getBoundingClientRect()
}

/** The closest of items from current in the direction (dx, dy), if any lies that way. */
export function nearest(current: HTMLElement, items: HTMLElement[], dx: number, dy: number) {
  const from = current.getBoundingClientRect()
  const wide = dy ? span(current) : from
  // A bar fixed to the bottom is the last stop on the way down, not a shortcut.
  const nav = document.querySelector('nav')
  const fixedNav = dy > 0 && nav && !nav.contains(current) && getComputedStyle(nav).position === 'fixed'
  const inLayer = layerOf(current)
  let best: HTMLElement | undefined
  let bestScore = Infinity
  for (const el of items) {
    if (el === current) continue
    const to = el.getBoundingClientRect()
    // The spans along the way (a, b) and across it (c, d).
    const [a0, a1, b0, b1, c0, c1, d0, d1] = dy
      ? [from.top, from.bottom, to.top, to.bottom, wide.left, wide.right, span(el).left, span(el).right]
      : [from.left, from.right, to.left, to.right, from.top, from.bottom, to.top, to.bottom]
    const ahead = ((b0 + b1 - a0 - a1) / 2) * (dx + dy)
    if (ahead <= 1) continue
    // A neighbor a few pixels lower is not below: the two must mostly clear each
    // other, unless one holds the other, as a row does its button.
    const overlap = Math.min(a1, b1) - Math.max(a0, b0)
    if (overlap > Math.min(a1 - a0, b1 - b0) / 2 && !current.contains(el) && !el.contains(current)) continue
    // Measured edge to edge, so that a wide row and a button at its end are as
    // close as they look. The centers only break ties.
    const tie = (ahead + Math.abs(d0 + d1 - c0 - c1) / 2) / 1000
    // A layer floats over the page, so distance says nothing across its edge: it
    // is entered or left only when nothing on this side lies that way.
    const floating = layerOf(el) !== inLayer
    // Beside, in a layer, is on the same row: the volume below is not beside Pause.
    if (inLayer && !floating && dx && gap(c0, c1, d0, d1) > 0) continue
    const score = gap(a0, a1, b0, b1) + gap(c0, c1, d0, d1) * 2 + tie + (fixedNav && nav.contains(el) ? 1e6 : 0) + (floating ? 5e5 : 0)
    if (score < bestScore) [best, bestScore] = [el, score]
  }
  return best
}
