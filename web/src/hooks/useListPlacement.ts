import { useLayoutEffect, useRef, type RefObject } from 'react'

const GAP = 8
const LEAST = 96 // two options, and the list scrolls

/**
 * Keeps an open list on the screen: below its button, or above it where there is
 * more room, and clear of the bars fixed to the bottom. The button stays where
 * it is on screen while a preview changes how long the text above it is.
 */
export function useListPlacement(open: boolean, anchor: RefObject<HTMLElement | null>, list: RefObject<HTMLElement | null>) {
  const held = useRef<number>(undefined) // the button's place on screen

  // After every render, as a previewed language draws the page anew.
  useLayoutEffect(() => {
    if (!open) return void (held.current = undefined)
    const moved = held.current === undefined ? 0 : anchor.current!.getBoundingClientRect().top - held.current
    if (Math.abs(moved) >= 1) window.scrollBy(0, moved)
    held.current = anchor.current!.getBoundingClientRect().top
  })

  useLayoutEffect(() => {
    if (!open) return
    let up: boolean | undefined // settled on opening, so that the list does not jump
    function place() {
      const el = list.current!
      const button = anchor.current!.getBoundingClientRect()
      // The controller bar, and the tabs on a phone, which sit on it.
      let floor = window.innerHeight
      for (const bar of document.querySelectorAll<HTMLElement>('[data-controller-bar], nav[data-main-nav]')) {
        if (getComputedStyle(bar).position === 'fixed') floor -= bar.offsetHeight
      }
      const below = floor - button.bottom - GAP
      const above = button.top - GAP
      el.style.maxHeight = ''
      up ??= el.scrollHeight > below && above > below
      el.dataset.placement = up ? 'up' : 'down'
      el.style.maxHeight = `${Math.max(LEAST, up ? above : below)}px`
    }
    place()
    // The controller bar may come with the list, and makes the page longer.
    const size = new ResizeObserver(place)
    size.observe(document.body, { box: 'border-box' })
    // Scrolled by hand: that is where the button is to stay now.
    function scrolled() {
      held.current = anchor.current!.getBoundingClientRect().top
      place()
    }
    function resized() {
      up = undefined
      place()
    }
    window.addEventListener('resize', resized)
    window.addEventListener('scroll', scrolled)
    return () => {
      size.disconnect()
      window.removeEventListener('resize', resized)
      window.removeEventListener('scroll', scrolled)
    }
  }, [open])
}
