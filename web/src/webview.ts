// The bridge to the Serverus window; see internal/window.
interface ShellWebView {
  postMessage(message: 'fullscreen:toggle' | 'fullscreen:query' | `copy:${string}`): void
  addEventListener(type: 'message', listener: (event: { data: unknown }) => void): void
  removeEventListener(type: 'message', listener: (event: { data: unknown }) => void): void
}

declare global {
  interface Window {
    __serverusShell?: boolean // set by the Serverus window before the page runs
    chrome?: { webview?: ShellWebView }
  }
}

// Undefined in a browser.
export const shell = window.__serverusShell ? window.chrome?.webview : undefined

/** Has the window copy text, which a page may not do after a gamepad press. */
export function copyInShell(view: ShellWebView, text: string) {
  return new Promise<void>((resolve, reject) => {
    const answer = ({ data }: { data: unknown }) => {
      if (data !== 'copy:done' && data !== 'copy:failed') return
      view.removeEventListener('message', answer)
      if (data === 'copy:done') resolve()
      else reject(new Error('copy failed'))
    }
    view.addEventListener('message', answer)
    view.postMessage(`copy:${text}`)
  })
}
