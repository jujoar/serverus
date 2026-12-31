import { useState } from 'react'
import { t } from '../i18n'

// navigator.clipboard only exists on localhost and HTTPS, not on a LAN address.
async function copy(text: string) {
  if (navigator.clipboard) return navigator.clipboard.writeText(text)
  const area = document.createElement('textarea')
  area.value = text
  // Outside an open modal dialog the page is inert, so nothing could be selected.
  ;(document.querySelector('dialog[open]') ?? document.body).append(area)
  area.select()
  const ok = document.execCommand('copy')
  area.remove()
  if (!ok) throw new Error('copy failed')
}

export default function CopyButton({ text }: { text: string }) {
  // A key rather than text, so that it follows a language change.
  const [result, setResult] = useState<'action.copy' | 'action.copied' | 'action.copyFailed'>('action.copy')
  return (
    <>
      <button
        type="button"
        className="btn-secondary"
        data-focusable
        onClick={() => void copy(text).then(() => setResult('action.copied'), () => setResult('action.copyFailed'))}
      >
        {t(result)}
      </button>
      {/* A button's new label is not reliably read out. */}
      <span role="status" className="sr-only">{result !== 'action.copy' && t(result)}</span>
    </>
  )
}
