// DOM actions behind the gamepad buttons.
import { focus, openDialog, stops } from './focus'

const focused = () => (document.activeElement instanceof HTMLElement ? document.activeElement : null)

// What floats over the page: the player, the import notices, and the batch bar
// once it has stuck to the top.
const LAYERS = '[data-player], [data-toasts], [data-sticky]'

function layerOf(el: Element) {
  const layer = el.closest<HTMLElement>(LAYERS)
  if (!layer?.matches('[data-sticky]')) return layer
  return layer.getBoundingClientRect().top <= (parseFloat(getComputedStyle(layer).top) || 0) + 1 ? layer : null
}

// The text field B left, so that the D-pad goes on from there.
let left: HTMLElement | undefined

// How far apart the spans a..b and c..d are; 0 if they overlap.
const gap = (a: number, b: number, c: number, d: number) => Math.max(0, c - b, a - d)

// How wide a control counts for a move up or down: as its whole row if it is
// alone there, so that a cover at the left end of one row and a button at the
// right end of the next are still one below the other.
function span(el: Element) {
  const row = el.closest('[data-row]')
  return (row && stops(row).length === 1 ? row : el).getBoundingClientRect()
}

/** Moves focus to the closest element in the direction (dx, dy). */
export function move(dx: number, dy: number) {
  const slider = focused()
  if (dx && slider instanceof HTMLInputElement && slider.type === 'range') {
    if (dx > 0) slider.stepUp()
    else slider.stepDown()
    slider.dispatchEvent(new Event('input', { bubbles: true }))
    return
  }
  const dialog = openDialog()
  const items = stops(dialog ?? document)
  const current = focused() === document.body && left?.isConnected ? left : focused()
  // From nowhere, or behind a dialog, start at the top.
  if (!current || current === document.body || (dialog && !dialog.contains(current))) return focus(items[0])
  // The page's content as a whole, after the skip link: enter it at its top.
  if (current.tagName === 'MAIN') return focus(items.find((el) => current.contains(el)))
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
  focus(best)
}

export function activate() {
  const el = focused()
  if (el instanceof HTMLSelectElement) {
    // A native dropdown cannot be opened by script, so cycle its options.
    el.selectedIndex = (el.selectedIndex + 1) % el.options.length
    el.dispatchEvent(new Event('change', { bubbles: true }))
    return
  }
  el?.click()
}

export function back() {
  const dialog = openDialog()
  if (dialog) return dialog.close()
  const el = focused()
  // Dismisses an on-screen keyboard.
  if (el?.matches('input, textarea')) {
    left = el
    return el.blur()
  }
  // A view opened over the tabs, such as Settings.
  document.querySelector<HTMLButtonElement>('[data-back]')?.click()
}

/** Clicks the delete button of the focused card; it always asks for confirmation. */
export function quickDelete() {
  if (openDialog()) return
  focused()?.closest('li')?.querySelector<HTMLButtonElement>('[data-quick-delete]:not(:disabled)')?.click()
}

// Where Y came from, to go back there.
let beforeLayer: HTMLElement | null = null

/** Before a layer closes under the focus: back to where Y came from. */
export function leaveLayer() {
  if (focused()?.closest(LAYERS) && beforeLayer?.isConnected) focus(beforeLayer)
  beforeLayer = null
}

/** Goes through the floating layers' controls, and then back. */
export function visitLayers() {
  if (openDialog()) return
  const layers = [...document.querySelectorAll(LAYERS)].filter((layer) => stops(layer).length)
  const current = focused()
  const at = layers.findIndex((layer) => layer.contains(current))
  if (at < 0) {
    if (!layers.length) return
    beforeLayer = current
  }
  const next = layers[at + 1]
  focus(next ? stops(next)[0] : beforeLayer?.isConnected ? beforeLayer : stops(document)[0])
}

export function switchTab(step: number) {
  if (openDialog()) return
  const tabs = [...document.querySelectorAll<HTMLElement>('[data-tab]')]
  const current = tabs.findIndex((t) => t.dataset.tab === 'current')
  if (current < 0) return
  const next = tabs[(current + step + tabs.length) % tabs.length]
  next.click()
  focus(next)
}
