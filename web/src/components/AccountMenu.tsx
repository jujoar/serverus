import { useState } from 'react'
import type { User } from '../api'
import { useModal } from '../hooks/useModal'
import { useNodeInfo } from '../hooks/useNodeInfo'
import Icon from './Icon'
import ModalHeader from './ModalHeader'

interface Props {
  user: User
  onSettings: () => void
  onSignOut: () => void
}

export default function AccountMenu(props: Props) {
  const [open, setOpen] = useState(false)

  return (
    <>
      <button className="icon-btn" data-focusable aria-label="Account menu" title="Account menu" aria-haspopup="dialog" aria-expanded={open} aria-controls={open ? 'account-menu' : undefined} onClick={() => setOpen(true)}>
        <Icon name="menu" />
      </button>
      {open && <Menu {...props} onClose={() => setOpen(false)} />}
    </>
  )
}

/** Short on purpose, so that it never scrolls; the rest is in Settings. */
function Menu({ user, onSettings, onSignOut, onClose }: Props & { onClose: () => void }) {
  const ref = useModal()
  const node = useNodeInfo()

  // close() first, so that focus returns to the menu button.
  const close = () => ref.current?.close()

  return (
    <dialog ref={ref} id="account-menu" className="popover" aria-modal="true" aria-label="Account menu" onClose={onClose} onClick={(e) => e.target === e.currentTarget && close()}>
      <div className="border-b border-line p-3">
        <ModalHeader id="menu-title" title={user.username} onClose={close}>
          <span className={`badge ${user.role === 'admin' ? 'border-accent/50 text-accent' : ''}`}>{user.role}</span>
        </ModalHeader>
        {node && (
          <p className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted">
            <span className="min-w-0 font-mono break-all">{node.name || 'This node'}</span>
            <span className={`badge ${node.readOnly ? 'text-warning' : 'text-success'}`}>{node.readOnly ? 'Read-only' : 'Writable'}</span>
          </p>
        )}
      </div>
      <div className="flex flex-col gap-2 p-3">
        <button type="button" className="btn-secondary justify-start" data-focusable onClick={() => { close(); onSettings() }}>
          <Icon name="settings" /> Settings
        </button>
        <button type="button" className="btn-secondary justify-start text-danger" data-focusable onClick={() => { close(); onSignOut() }}>
          <Icon name="logout" /> Sign out
        </button>
      </div>
    </dialog>
  )
}
