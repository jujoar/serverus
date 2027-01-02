// The two panes of Settings: a rail of categories, and the panel of the one
// chosen. Up and down stay in a pane; B, or left from the panel's edge, goes back
// to the rail.
import { focus, openDialog, openPopup, stops } from './focus'
import { nearest } from './gamepadNearest'

const pane = (name: 'rail' | 'panel') => document.querySelector<HTMLElement>(`[data-pane="${name}"]`)

export const inRail = (el: Element) => !!el.closest('[data-pane="rail"]')
export const inPanel = (el: Element) => !!el.closest('[data-pane="panel"]')

/** The chosen category in the rail. */
export const category = () => pane('rail')?.querySelector<HTMLElement>('[aria-pressed="true"]') ?? undefined

/** Goes to the panel's first control, once it has one: a panel may load first. */
export function enterPanel() {
  const from = document.activeElement
  let tries = 20
  function enter() {
    // Not after the person has moved on.
    if (document.activeElement !== from || openDialog() || openPopup()) return
    const panel = pane('panel')
    const first = panel && stops(panel)[0]
    if (first) focus(first)
    else if (tries--) window.setTimeout(enter, 50)
  }
  // A category just chosen takes a moment to draw and to fetch what it shows.
  window.setTimeout(enter, from?.getAttribute('aria-pressed') === 'true' ? 0 : 150)
}

function moveInRail(current: HTMLElement, dx: number, dy: number) {
  const rail = pane('rail')!
  const panel = pane('panel')!
  const next = nearest(current, stops(rail), dx, dy)
  if (next) {
    focus(next)
    // Moving along the rail shows each category, as the keyboard's arrows do.
    if (next.getAttribute('aria-pressed') === 'false') next.click()
    return
  }
  // On a phone the rail lies above the panel, and down goes into it.
  const stacked = panel.getBoundingClientRect().top >= rail.getBoundingClientRect().bottom - 1
  if (dx > 0 || (dy > 0 && stacked)) return enterPanel()
  // Up from the rail leaves it, to Back and the header.
  if (dy < 0) focus(nearest(current, stops(document).filter((el) => !panel.contains(el)), 0, dy))
}

// On the same row: they mostly share their height.
function beside(a: DOMRect, b: DOMRect) {
  return Math.min(a.bottom, b.bottom) - Math.max(a.top, b.top) > Math.min(a.height, b.height) / 2
}

function moveInPanel(current: HTMLElement, dx: number, dy: number) {
  const items = stops(pane('panel')!)
  if (dy) {
    const next = nearest(current, items, 0, dy)
    if (next) return focus(next)
    // Past the last control there may still be text to read.
    return window.scrollBy({ top: (dy * window.innerHeight) / 3 })
  }
  const from = current.getBoundingClientRect()
  const row = items.filter((el) => beside(from, el.getBoundingClientRect()))
  const next = nearest(current, row, dx, 0)
  if (next) focus(next)
  else if (dx < 0) focus(category())
}

/** Moves within the pane that holds current; false if neither does. */
export function movePane(current: HTMLElement, dx: number, dy: number) {
  if (inRail(current)) moveInRail(current, dx, dy)
  else if (inPanel(current)) moveInPanel(current, dx, dy)
  else return false
  return true
}
