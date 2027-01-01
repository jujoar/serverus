import { useEffect, useState } from 'react'
import { shell as bridge } from '../webview'

// Its own window goes fullscreen by itself, which no gamepad press is refused.
const shell = bridge // a local constant stays narrowed inside the callbacks

/** The fullscreen state of the window or page. Safari on iPhone has none to offer. */
export function useFullscreen() {
  const [active, setActive] = useState(() => !shell && !!document.fullscreenElement)

  useEffect(() => {
    if (shell) {
      const update = ({ data }: { data: unknown }) => {
        if (data === 'fullscreen:on' || data === 'fullscreen:off') setActive(data === 'fullscreen:on')
      }
      shell.addEventListener('message', update)
      shell.postMessage('fullscreen:query')
      return () => shell.removeEventListener('message', update)
    }
    const update = () => setActive(!!document.fullscreenElement)
    document.addEventListener('fullscreenchange', update)
    return () => document.removeEventListener('fullscreenchange', update)
  }, [])

  // The browser rejects if it does not take the press as the user's own.
  const toggle = async () => {
    if (shell) shell.postMessage('fullscreen:toggle')
    else if (document.fullscreenElement) await document.exitFullscreen()
    else await document.documentElement.requestFullscreen()
  }

  return { supported: !!shell || !!document.fullscreenEnabled, active, toggle }
}
