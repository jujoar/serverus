import { useLayoutEffect, type RefObject } from 'react'

const GAP = 8
const LEAST = 96 // two options, and the list scrolls

/**
 * Keeps an open list on the screen: below its button, or above it where there is
 * more room, and clear of the bars fixed to the bottom.
 */
export function useListPlacement(open: boolean, anchor: RefObject<HTMLElement | null>, list: RefObject<HTMLElement | null>) {
  useLayoutEffect(() => {
    if (!open) return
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
      const up = el.scrollHeight > below && above > below
      el.dataset.placement = up ? 'up' : 'down'
      el.style.maxHeight = `${Math.max(LEAST, up ? above : below)}px`
    }
    place()
    // The controller bar may come with the list, and makes the page longer.
    const size = new ResizeObserver(place)
    size.observe(document.body, { box: 'border-box' })
    window.addEventListener('resize', place)
    window.addEventListener('scroll', place)
    return () => {
      size.disconnect()
      window.removeEventListener('resize', place)
      window.removeEventListener('scroll', place)
    }
  }, [open])
}
