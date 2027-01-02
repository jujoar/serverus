import { useState } from 'react'
import type { User } from '../api'
import { useModal } from '../hooks/useModal'
import { useNodeInfo } from '../hooks/useNodeInfo'
import { dismiss } from '../hooks/motion'
import { t, tValue } from '../i18n'
import Icon from './Icon'
import ModalHeader from './ModalHeader'

interface Props {
  user: User
  onPhone: () => void
  onGames?: () => void // set while there are games to start
  gameRunning?: boolean
  onSettings: () => void
  onSignOut: () => void
}

export default function AccountMenu(props: Props) {
  const [open, setOpen] = useState(false)

  return (
    <>
      <button className="icon-btn" data-focusable aria-label={t('header.accountMenu')} title={t('header.accountMenu')} aria-haspopup="dialog" aria-expanded={open} aria-controls={open ? 'account-menu' : undefined} onClick={() => setOpen(true)}>
        <Icon name="menu" />
      </button>
      {open && <Menu {...props} onClose={() => setOpen(false)} />}
    </>
  )
}

/** Short on purpose, so that it never scrolls; the rest is in Settings. */
function Menu({ user, onPhone, onGames, gameRunning, onSettings, onSignOut, onClose }: Props & { onClose: () => void }) {
  const ref = useModal()
  const node = useNodeInfo()

  // close() first, so that focus returns to the menu button.
  const close = () => ref.current?.close()

  return (
    <dialog ref={ref} id="account-menu" className="popover" aria-modal="true" aria-label={t('header.accountMenu')} onClose={onClose} onClick={(e) => e.target === e.currentTarget && dismiss(e.currentTarget)}>
      <div className="border-b border-line p-3">
        <ModalHeader id="menu-title" title={user.username} onClose={close}>
          <span className={`badge ${user.role === 'admin' ? 'border-accent/50 text-accent' : ''}`}>{tValue('role', user.role)}</span>
        </ModalHeader>
        {node && (
          <p className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted">
            <span className="min-w-0 font-mono break-all">{node.name || t('common.thisNode')}</span>
            <span className={`badge ${node.readOnly ? 'text-warning' : 'text-success'}`}>{t(node.readOnly ? 'common.readOnly' : 'common.writable')}</span>
          </p>
        )}
      </div>
      <div className="flex flex-col gap-2 p-3">
        {/* In the header where it has room, which the games button takes some of. */}
        <button type="button" className={`btn-secondary justify-start ${onGames ? 'min-[26rem]:hidden' : 'min-[23rem]:hidden'}`} data-focusable aria-haspopup="dialog" onClick={() => { close(); onPhone() }}>
          <Icon name="phone" /> {t('header.phone')}
        </button>
        {onGames && (
          <button type="button" className="btn-secondary justify-start min-[24rem]:hidden" data-focusable data-games aria-haspopup="dialog" onClick={() => { close(); onGames() }}>
            <Icon name="gamepad" /> {t('launcher.open')}
            {gameRunning && <span className="badge ml-auto border-success/50 text-success">{t('launcher.running')}</span>}
          </button>
        )}
        <button type="button" className="btn-secondary justify-start" data-focusable onClick={() => { close(); onSettings() }}>
          <Icon name="settings" /> {t('header.settings')}
        </button>
        <button type="button" className="btn-secondary justify-start text-danger" data-focusable onClick={() => { close(); onSignOut() }}>
          <Icon name="logout" /> {t('header.signOut')}
        </button>
      </div>
    </dialog>
  )
}
