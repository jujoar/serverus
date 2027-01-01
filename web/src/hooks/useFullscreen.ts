import { useEffect, useState } from 'react'

// The bridge to the Serverus window; see internal/window.
interface ShellWebView {
  postMessage(message: 'fullscreen:toggle' | 'fullscreen:query'): void
  addEventListener(type: 'message', listener: (event: { data: unknown }) => void): void
  removeEventListener(type: 'message', listener: (event: { data: unknown }) => void): void
}

declare global {
  interface Window {
    __serverusShell?: boolean // set by the Serverus window before the page runs
    chrome?: { webview?: ShellWebView }
  }
}

// Its own window goes fullscreen by itself, which no gamepad press is refused.
const shell = window.__serverusShell ? window.chrome?.webview : undefined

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
