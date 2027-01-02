// The song cards: A opens and closes one from its header, Right and Down go from
// the header into what is open, and B closes it from anywhere inside.
import { focus, stops } from './focus'
import { nearest } from './gamepadNearest'

/** The header of the open card that holds el, if one does. */
export const openCard = (el: Element | null) =>
  el?.closest('[data-song]')?.querySelector<HTMLElement>('[data-song-toggle][aria-expanded="true"]') ?? null

export function collapseCard(toggle: HTMLElement) {
  // Focus first, so that nothing has it inside what goes.
  focus(toggle)
  toggle.click()
}

/** Makes the moves that are the card's own; false leaves them to the page. */
export function moveFromHeader(current: HTMLElement, dx: number, dy: number) {
  if (!current.matches('[data-song-toggle]')) return false
  const card = current.closest('[data-song]')!
  const panel = card.querySelector<HTMLElement>('[data-song-more]')
  const first = panel && (dx > 0 || dy > 0) ? stops(panel)[0] : undefined
  if (first) {
    focus(first)
    return true
  }
  if (!dx) return false
  // Sideways stays on this card: the batch checkbox beside it, if there is one.
  focus(nearest(current, stops(card).filter((el) => !panel?.contains(el)), dx, 0))
  return true
}
