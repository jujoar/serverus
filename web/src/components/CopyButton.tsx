import { useState } from 'react'

// navigator.clipboard only exists on localhost and HTTPS, not on a LAN address.
async function copy(text: string) {
  if (navigator.clipboard) return navigator.clipboard.writeText(text)
  const area = document.createElement('textarea')
  area.value = text
  document.body.append(area)
  area.select()
  const ok = document.execCommand('copy')
  area.remove()
  if (!ok) throw new Error('copy failed')
}

export default function CopyButton({ text }: { text: string }) {
  const [label, setLabel] = useState('Copy')
  return (
    <button
      type="button"
      className="btn-secondary"
      onClick={() => void copy(text).then(() => setLabel('Copied'), () => setLabel('Copy failed'))}
    >
      {label}
    </button>
  )
}
