import { useEffect, useRef, useState, type RefObject } from 'react'

// Tracked here because a button that disables itself while it works loses focus
// to <body> before the dialog it asked for appears.
let lastFocused: Element | null = null
document.addEventListener('focusin', (e) => (lastFocused = e.target as Element))

/**
 * Shows the <dialog> holding the returned ref as a modal, which gives the focus
 * trap, Escape and backdrop natively. close() hands focus back to the opener by
 * itself; this also does so when React removes a dialog that was never closed.
 */
export function useModal(initialFocus?: RefObject<HTMLElement | null>) {
  const ref = useRef<HTMLDialogElement>(null)
  const [opener] = useState(() => lastFocused) // read before the dialog takes focus

  useEffect(() => {
    const dialog = ref.current!
    dialog.showModal()
    initialFocus?.current?.focus()
    return () => {
      // Deferred, so that an opener that was disabled has been re-enabled.
      setTimeout(() => {
        if (!dialog.isConnected && document.activeElement === document.body) (opener as HTMLElement | null)?.focus()
      })
    }
  }, [])

  return ref
}
