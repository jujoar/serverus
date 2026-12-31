import { useEffect, useState } from 'react'
import { openDialog } from '../../hooks/focus'
import { addImports } from '../../hooks/imports'
import { t } from '../../i18n'
import Icon from '../Icon'

// A file held still over the page is reported this often, at the least.
const GONE_AFTER = 600

/**
 * Takes files dropped anywhere on the window while active. When not, it still
 * stops the browser from leaving the app to open them.
 */
export default function DropTarget({ active }: { active: boolean }) {
  const [over, setOver] = useState(false)

  useEffect(() => {
    let timer: number | undefined
    const files = (e: DragEvent) => !!e.dataTransfer?.types.includes('Files')
    const hide = () => {
      window.clearTimeout(timer)
      setOver(false)
    }

    function drag(e: DragEvent) {
      if (!files(e)) return
      e.preventDefault()
      const takes = active && !openDialog()
      e.dataTransfer!.dropEffect = takes ? 'copy' : 'none'
      if (!takes) return
      window.clearTimeout(timer)
      timer = window.setTimeout(hide, GONE_AFTER)
      setOver(true)
    }
    function leave(e: DragEvent) {
      if (!e.relatedTarget) hide() // out of the window
    }
    function drop(e: DragEvent) {
      if (!files(e)) return
      e.preventDefault()
      hide()
      if (active && !openDialog()) addImports(e.dataTransfer!.files)
    }

    window.addEventListener('dragenter', drag)
    window.addEventListener('dragover', drag)
    window.addEventListener('dragleave', leave)
    window.addEventListener('drop', drop)
    return () => {
      hide()
      window.removeEventListener('dragenter', drag)
      window.removeEventListener('dragover', drag)
      window.removeEventListener('dragleave', leave)
      window.removeEventListener('drop', drop)
    }
  }, [active])

  if (!over) return null
  return (
    // Lets the pointer through, so that the drag stays with the page below.
    <div data-drop-overlay aria-hidden className="drop-overlay pointer-events-none fixed inset-0 z-40 grid place-items-center bg-backdrop p-4">
      <div className="card flex max-w-sm flex-col items-center gap-3 border-2 border-dashed border-accent p-8 text-center">
        <Icon name="upload" className="size-10 text-accent" />
        <p className="font-semibold">{t('import.drop')}</p>
      </div>
    </div>
  )
}
