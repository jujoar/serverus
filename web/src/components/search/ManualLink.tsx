import { useState } from 'react'
import { t } from '../../i18n'

/** The page where a chart that Serverus cannot download is fetched by hand. */
export default function ManualLink({ url, title, className = '' }: { url: string; title: string; className?: string }) {
  const [blocked, setBlocked] = useState(false)

  return (
    <>
      <a className={`btn-secondary ${className}`} data-focusable href={url} target="_blank" rel="noopener noreferrer"
        aria-label={t('song.openPageNamed', { title })}
        onClick={(e) => {
          // A browser opens no tab for a gamepad press: say so rather than do nothing.
          if (!navigator.userActivation || navigator.userActivation.isActive) return setBlocked(false)
          e.preventDefault()
          setBlocked(true)
        }}>
        {t('song.openPage')}
      </a>
      <p role="status" className={blocked ? 'basis-full text-sm text-warning' : 'sr-only'}>{blocked && t('song.openPageGamepad')}</p>
    </>
  )
}
