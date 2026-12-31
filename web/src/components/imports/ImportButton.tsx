import { useRef } from 'react'
import { addImports, noPicker } from '../../hooks/imports'
import { t } from '../../i18n'
import Icon from '../Icon'

/** Picks chart files to import, for those who cannot or would not drag them. */
export default function ImportButton({ compact }: { compact?: boolean }) {
  const input = useRef<HTMLInputElement>(null)

  function pick() {
    // A browser opens no file dialog for a gamepad: say so rather than do nothing.
    if (navigator.userActivation && !navigator.userActivation.isActive) return noPicker()
    input.current?.click()
  }

  return (
    <>
      <button type="button" className="btn-secondary shrink-0 px-3" data-focusable aria-label={t('import.button')} title={t('import.button')} onClick={pick}>
        <Icon name="upload" />
        <span className={compact ? 'hidden sm:inline' : ''}>{t('import.button')}</span>
      </button>
      <input ref={input} type="file" multiple hidden accept=".zip,.sng" onChange={(e) => {
        if (e.target.files) addImports(e.target.files)
        e.target.value = '' // so that the same file can be picked again
      }} />
    </>
  )
}
