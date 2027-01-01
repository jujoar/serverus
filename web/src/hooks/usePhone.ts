import { useSyncExternalStore } from 'react'
import { useUiScale } from './useUiScale'

const narrow = window.matchMedia('(max-width: 639.98px)')
// By what the browser says of itself, so that a phone on its side stays one.
// userAgentData is absent over plain HTTP, and in Safari and Firefox.
const handset =
  (navigator as { userAgentData?: { mobile?: boolean } }).userAgentData?.mobile === true ||
  /Android.+Mobile|iPhone|iPod/.test(navigator.userAgent)

function subscribe(notify: () => void) {
  narrow.addEventListener('change', notify)
  return () => narrow.removeEventListener('change', notify)
}

/**
 * Whether this is a phone, which alone is offered the score card: never the
 * Serverus window, nor a screen with the TV scale, and else a phone's browser or
 * one as narrow as a phone.
 */
export function usePhone() {
  const [scale] = useUiScale()
  const small = useSyncExternalStore(subscribe, () => narrow.matches)
  return !window.__serverusShell && scale !== 'tv' && (handset || small)
}
