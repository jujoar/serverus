import { useEffect } from 'react'

/** Calls onEscape for Escape, unless a dialog or a form field has a use for it. */
export function useEscape(onEscape: () => void) {
  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      if (e.key !== 'Escape' || e.defaultPrevented) return
      if (document.querySelector('dialog[open]') || document.activeElement?.matches('input, select, textarea')) return
      onEscape()
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [onEscape])
}
