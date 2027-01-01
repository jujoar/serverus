import { useState } from 'react'
import { t, type Key } from '../i18n'
import { copyInShell, shell } from '../webview'

// A browser may refuse the clipboard to a press that is not the user's own, as a
// gamepad's is not, or never answer it.
function inTime(written: Promise<void>) {
  return Promise.race([written, new Promise<never>((_, reject) => setTimeout(() => reject(new Error('no answer')), 1500))])
}

// navigator.clipboard only exists on localhost and HTTPS, not on a LAN address,
// so the older way is tried too.
async function copy(text: string) {
  // The Serverus window copies for any press.
  if (shell) return copyInShell(shell, text)
  try {
    await inTime(navigator.clipboard.writeText(text))
  } catch {
    const from = document.activeElement as HTMLElement | null
    const area = document.createElement('textarea')
    area.value = text
    area.readOnly = true // no on-screen keyboard
    area.style.position = 'fixed' // no scroll to it
    // Outside an open modal dialog the page is inert, so nothing could be selected.
    ;(document.querySelector('dialog[open]') ?? document.body).append(area)
    area.select()
    const ok = document.execCommand('copy')
    area.remove()
    from?.focus({ preventScroll: true })
    if (!ok) throw new Error('copy failed')
  }
}

interface Props {
  text: string
  label?: Key
  /** A fuller accessible name, which starts with the label. */
  name?: string
  /** For a web address: shows it, to be copied by hand if this fails. Never for a secret. */
  address?: boolean
  className?: string
}

export default function CopyButton({ text, label = 'action.copy', name, address, className = '' }: Props) {
  // A key rather than text, so that it follows a language change.
  const [result, setResult] = useState<'action.copied' | 'action.copyFailed'>()
  return (
    <>
      <button
        type="button"
        className={`btn-secondary ${className}`}
        data-focusable
        title={address ? text : undefined}
        aria-label={result ? undefined : name}
        onClick={() => void copy(text).then(() => setResult('action.copied'), () => setResult('action.copyFailed'))}
      >
        {t(result ?? label)}
      </button>
      {/* A button's new label is not reliably read out. */}
      <span role="status" className="sr-only">{result && t(result)}</span>
      {address && result === 'action.copyFailed' && (
        <label className="field w-full min-w-0 basis-full">
          {t('action.copyByHand')}
          <textarea className="input font-mono text-xs break-all" data-focusable readOnly rows={3} value={text} onFocus={(e) => e.currentTarget.select()} />
        </label>
      )}
    </>
  )
}
