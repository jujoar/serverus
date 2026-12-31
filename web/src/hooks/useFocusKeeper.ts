import { useEffect } from 'react'
import { focus, openDialog, stops } from './focus'

// Where a focused element was: its index under each of its ancestors.
interface Place {
  el: HTMLElement
  trail: [Element, number][]
  dialog: Element | null
}

function placeOf(el: HTMLElement): Place {
  const trail: Place['trail'] = []
  for (let node: Element = el; node.parentElement; node = node.parentElement) {
    trail.push([node.parentElement, [...node.parentElement.children].indexOf(node)])
  }
  return { el, trail, dialog: el.closest('dialog') }
}

const touch = window.matchMedia('(pointer: coarse)')
// On a touch screen, focusing a text field may bring up the keyboard.
const usable = (el: HTMLElement) => !(touch.matches && el.matches('input:not([type="checkbox"])'))

/** The stop nearest to where an element was: what took its place, else what is before. */
function neighbor({ trail }: Place, within?: Element) {
  for (const [parent, at] of trail) {
    if (!parent.isConnected || (within && !within.contains(parent))) continue
    const kids = [...parent.children]
    for (const kid of kids.slice(at)) {
      const found = stops(kid).find(usable)
      if (found) return found
    }
    for (const kid of kids.slice(0, at).reverse()) {
      const found = stops(kid).filter(usable)
      // In a selector, the picked option: pressing it again changes nothing.
      const last = found.find((el) => el.getAttribute('aria-pressed') === 'true') ?? found.at(-1)
      if (last) return last
    }
  }
}

/**
 * Keeps keyboard, gamepad and screen reader users from being dropped on <body>.
 * A control that is removed hands focus to its neighbor; one that is disabled
 * while it works gets it back afterwards.
 */
export function useFocusKeeper() {
  useEffect(() => {
    let places: Place[] = [] // newest last
    let waiting: HTMLElement | undefined // had focus when it was disabled
    let timer: number | undefined

    function restore() {
      const active = document.activeElement
      if (active instanceof HTMLElement && active !== document.body && active.tagName !== 'DIALOG' && !active.matches(':disabled')) {
        // Still fine: note where it is now, as lists change around it.
        const at = places.findIndex((p) => p.el === active)
        if (at >= 0) places[at] = placeOf(active)
        return
      }
      const dialog = openDialog()
      for (let i = places.length - 1; i >= 0; i--) {
        const place = places[i]
        // The buttons of a closed dialog give way to what opened it.
        if (dialog ? !(place.dialog === dialog) : place.dialog) continue
        const { el } = place
        if (!el.isConnected || !el.checkVisibility()) {
          const next = neighbor(place, dialog)
          if (next) return focus(next)
          continue
        }
        if (el.matches(':disabled')) {
          waiting = el
          return
        }
        // In place and enabled: it is back, or its focus was let go on purpose.
        if (el === waiting || i < places.length - 1) focus(el)
        waiting = undefined
        return
      }
    }

    function onFocus(e: FocusEvent) {
      const el = e.target as HTMLElement
      waiting = undefined
      places = [...places.filter((p) => p.el !== el), placeOf(el)].slice(-8)
    }
    // A click on nothing lets go of the focus, so there is nothing to keep.
    function onPointerDown(e: PointerEvent) {
      if (!(e.target as Element).closest('button, input, select, a, label, [data-row]')) places = []
    }

    const observer = new MutationObserver(() => {
      // Noted at once: a quick request enables the control again before restore runs.
      const last = places.at(-1)?.el
      if (last?.matches(':disabled')) waiting = last
      window.clearTimeout(timer)
      // After the commit, and after the hand-offs that know better where to go.
      timer = window.setTimeout(restore, 50)
    })
    observer.observe(document.body, { subtree: true, childList: true, attributes: true, attributeFilter: ['disabled', 'hidden', 'open'] })
    document.addEventListener('focusin', onFocus)
    document.addEventListener('pointerdown', onPointerDown)
    return () => {
      observer.disconnect()
      window.clearTimeout(timer)
      document.removeEventListener('focusin', onFocus)
      document.removeEventListener('pointerdown', onPointerDown)
    }
  }, [])
}
