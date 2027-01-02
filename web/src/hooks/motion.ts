// The movements CSS cannot make by itself (the rest are in motion.css).
import { useLayoutEffect, type RefObject } from 'react'

const EASE = 'cubic-bezier(0.2, 0.8, 0.2, 1)'
const still = window.matchMedia('(prefers-reduced-motion: reduce)')

// Runs once, unlike a CSS animation, which starts over when its element is shown anew.
function animate(el: Element, from: Keyframe, duration: number) {
  if (!still.matches) el.animate([from, { opacity: 1, transform: 'none' }], { duration, easing: EASE })
}

/** A ref callback for what appears in the controller bar. */
export function fadeIn(el: Element | null) {
  if (el) animate(el, { opacity: 0, transform: 'translateY(4px)' }, 160)
}

export function useSlideIn(ref: RefObject<HTMLElement | null>) {
  useLayoutEffect(() => animate(ref.current!, { opacity: 0, transform: 'translateY(100%)' }, 180), [])
}

/** The give of a button pressed with a gamepad, which has no :active. */
export const press = (el: Element) => animate(el, { transform: 'scale(0.98)' }, 140)

/**
 * Fades a dialog that is being dismissed, and then closes it. Code that closes a
 * dialog to go on with something else calls close(), which is immediate.
 */
export function dismiss(dialog: HTMLDialogElement, close = () => dialog.close()) {
  if (still.matches) return close()
  if (dialog.dataset.closing !== undefined) return
  dialog.dataset.closing = ''
  window.setTimeout(() => {
    delete dialog.dataset.closing
    close()
  }, 120)
}

// Escape dismisses a modal dialog by itself; let it fade too.
document.addEventListener('cancel', (e) => {
  const dialog = e.target
  // A file input has a cancel event of its own.
  if (!(dialog instanceof HTMLDialogElement) || e.defaultPrevented || !e.cancelable || still.matches) return
  e.preventDefault()
  dismiss(dialog)
}, true)
