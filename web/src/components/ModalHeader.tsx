import type { Ref } from 'react'
import { dismiss } from '../hooks/motion'
import { t } from '../i18n'
import Icon from './Icon'

interface Props {
  id: string
  title: string
  onClose: () => void
  closeRef?: Ref<HTMLButtonElement>
  children?: React.ReactNode // actions before the close button
}

export default function ModalHeader({ id, title, onClose, closeRef, children }: Props) {
  return (
    <div className="flex items-center gap-2">
      <h2 id={id} className="mr-auto min-w-0 text-lg font-bold break-words">{title}</h2>
      {children}
      <button ref={closeRef} type="button" className="icon-btn" data-focusable aria-label={t('action.close')} onClick={(e) => dismiss(e.currentTarget.closest('dialog')!, onClose)}>
        <Icon name="close" />
      </button>
    </div>
  )
}
