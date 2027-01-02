// The right stick scrolls what is in front: the open list or dialog, else what
// holds the focus, else the page. The focus stays where it is.
import { openDialog, openPopup } from './focus'

const AXIS = 3 // the right stick, up and down, in the standard mapping
const DEADZONE = 0.2 // wider than a worn stick drifts
const CURVE = 1.6 // fine at a slight tilt, fast at a full one
const TOP_SPEED = 1500 // px a second at full tilt with a 16px root font
const LONGEST_FRAME = 50 // ms, so that a stalled frame does not jump

/** From -1 to 1: how fast a tilt of v scrolls; 0 within the deadzone. */
function speed(v: number) {
  const past = (Math.abs(v) - DEADZONE) / (1 - DEADZONE)
  return past > 0 ? Math.sign(v) * Math.min(1, past) ** CURVE : 0
}

// Whether el scrolls, and has further to go in the direction of step.
function canScroll(el: Element, step: number) {
  const room = el.scrollHeight - el.clientHeight
  if (room <= 2 || (step > 0 ? el.scrollTop >= room - 1 : el.scrollTop <= 0)) return false
  return /auto|scroll/.test(getComputedStyle(el).overflowY)
}

// Like a wheel: the nearest around the focus that can still move. An open list or
// dialog keeps the stick to itself, so the page under it never moves.
function target(step: number) {
  const overlay = openPopup() ?? openDialog()
  for (let el = document.activeElement; el && el !== document.body && el !== document.documentElement; el = el.parentElement) {
    if (overlay && !overlay.contains(el)) break
    if (canScroll(el, step)) return el
  }
  if (overlay) return [overlay, ...overlay.querySelectorAll('*')].find((el) => canScroll(el, step))
  return document.scrollingElement
}

/**
 * Returns what to call on every frame, with the pads to read (none to stop). It
 * scrolls, and answers the pad whose stick is tilted, if one is.
 */
export function createScroller() {
  let last: number | undefined
  let carry = 0 // whole pixels only, or the slowest tilt would be rounded away
  return (pads: Gamepad[], now: number) => {
    const seconds = Math.max(0, Math.min(now - (last ?? now), LONGEST_FRAME)) / 1000
    last = now
    // Only a standard pad's axis 3 is surely a stick: on others it may rest at -1.
    const pad = pads.find((p) => p.mapping === 'standard' && speed(p.axes[AXIS] ?? 0))
    if (!pad) {
      carry = 0
      return
    }
    // The TV scale enlarges everything, so it also has further to go.
    const scale = parseFloat(getComputedStyle(document.documentElement).fontSize) / 16
    carry += speed(pad.axes[AXIS]) * TOP_SPEED * scale * seconds
    const step = Math.trunc(carry)
    if (step) {
      // 'instant' also where the CSS glides, which would restart on every frame.
      target(step)?.scrollBy({ top: step, behavior: 'instant' })
      carry -= step
    }
    return pad
  }
}
