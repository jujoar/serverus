import { useRef, useState, type ReactNode } from 'react'
import { t } from '../i18n'

interface Props {
  accept: string
  multiple?: boolean
  busy?: boolean
  className?: string
  label?: string // the accessible name, where the text may be hidden
  onPick: (files: File[]) => void
  children: ReactNode
}

/** A button that opens the file dialog, or says why a gamepad press cannot. */
export default function PickButton({ accept, multiple, busy, className = 'btn-secondary', label, onPick, children }: Props) {
  const input = useRef<HTMLInputElement>(null)
  const [refused, setRefused] = useState(false)

  function pick() {
    if (busy) return
    // A browser opens no file dialog for a gamepad: say so rather than do nothing.
    const denied = !!navigator.userActivation && !navigator.userActivation.isActive
    setRefused(denied)
    if (!denied) input.current?.click()
  }

  return (
    <>
      <button type="button" className={className} data-focusable aria-label={label} title={label} aria-disabled={busy || undefined} onClick={pick}>
        {children}
      </button>
      <input ref={input} type="file" hidden accept={accept} multiple={multiple} onChange={(e) => {
        const files = [...(e.target.files ?? [])]
        e.target.value = '' // so that the same file can be picked again
        if (files.length) onPick(files)
      }} />
      <p role="status" className={refused ? 'order-last w-full text-sm text-warning' : 'sr-only'}>{refused && t('import.needsPointer')}</p>
    </>
  )
}
