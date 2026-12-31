import { useEffect, useState } from 'react'

/** The page's fullscreen state. Safari on iPhone has none to offer. */
export function useFullscreen() {
  const [active, setActive] = useState(() => !!document.fullscreenElement)

  useEffect(() => {
    const update = () => setActive(!!document.fullscreenElement)
    document.addEventListener('fullscreenchange', update)
    return () => document.removeEventListener('fullscreenchange', update)
  }, [])

  // Rejects if the browser does not take the press as the user's own.
  const toggle = () => (document.fullscreenElement ? document.exitFullscreen() : document.documentElement.requestFullscreen())

  return { supported: !!document.fullscreenEnabled, active, toggle }
}
