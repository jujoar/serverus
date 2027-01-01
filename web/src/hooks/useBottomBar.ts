import { useEffect, type RefObject } from 'react'

/**
 * Keeps a manual popover above every modal dialog, and its height in
 * --controller-bar, for the page to stay clear of it.
 */
export function useBottomBar(ref: RefObject<HTMLElement | null>) {
  useEffect(() => {
    const bar = ref.current!
    const root = document.documentElement.style
    const size = new ResizeObserver(() => root.setProperty('--controller-bar', `${bar.offsetHeight}px`))
    size.observe(bar)

    // The top layer stacks in the order shown, so show it again over a new dialog.
    let open: Element[] = []
    function raise() {
      if (!bar.showPopover) return
      if (bar.matches(':popover-open')) bar.hidePopover()
      bar.showPopover()
    }
    const dialogs = new MutationObserver(() => {
      const now = [...document.querySelectorAll('dialog[open]')]
      const added = now.some((dialog) => !open.includes(dialog))
      open = now
      if (added) raise()
    })
    dialogs.observe(document.body, { subtree: true, childList: true, attributes: true, attributeFilter: ['open'] })
    raise()

    return () => {
      size.disconnect()
      dialogs.disconnect()
      root.removeProperty('--controller-bar')
    }
  }, [])
}
