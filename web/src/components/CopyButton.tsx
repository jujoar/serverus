import { useState } from 'react'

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

export default function CopyButton({ text, label = 'Copy' }: { text: string; label?: string }) {
  const [result, setResult] = useState('')
  return (
    <button
      type="button"
      className="btn-secondary"
      data-focusable
      onClick={() => void copy(text).then(() => setResult('Copied'), () => setResult('Copy failed'))}
    >
      {result || label}
    </button>
  )
}
