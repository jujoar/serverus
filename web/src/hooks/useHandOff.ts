import { useCallback, useLayoutEffect, useRef } from 'react'

/**
 * A ref for a control, or a row of them, that can go away. If it holds the focus
 * then, onLost moves the focus on, so that keyboard and gamepad users are not sent back to the top.
 */
export function useHandOff(onLost: () => void) {
  const latest = useRef(onLost)
  useLayoutEffect(() => {
    latest.current = onLost
  })
  return useCallback((node: HTMLElement | null) => () => {
    if (!node || !node.contains(document.activeElement)) return
    // After the commit, when what replaces the control is in the page.
    queueMicrotask(() => {
      if (!document.activeElement || document.activeElement === document.body) latest.current()
    })
  }, [])
}
