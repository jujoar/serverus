import { useEffect, useRef, useState } from 'react'
import { api, type User } from '../api'
import { useUiScale } from '../hooks/useUiScale'
import DownchartSetting from './DownchartSetting'
import Icon from './Icon'
import ModalHeader from './ModalHeader'
import PasswordDialog from './PasswordDialog'
import Segmented from './Segmented'

const SCALES = [['auto', 'Auto'], ['desktop', 'Desktop'], ['tv', 'TV']] as const

export default function AccountMenu({ user, onSignOut }: { user: User; onSignOut: () => void }) {
  const [open, setOpen] = useState(false)
  const [changing, setChanging] = useState(false)

  return (
    <>
      <button className="icon-btn" data-focusable aria-label="Menu" title="Menu" aria-haspopup="dialog" onClick={() => setOpen(true)}>
        <Icon name="menu" />
      </button>
      {open && <Menu user={user} onClose={() => setOpen(false)} onPassword={() => setChanging(true)} onSignOut={onSignOut} />}
      {changing && <PasswordDialog username={user.username} onClose={() => setChanging(false)} />}
    </>
  )
}

interface MenuProps {
  user: User
  onClose: () => void
  onPassword: () => void
  onSignOut: () => void
}

function Menu({ user, onClose, onPassword, onSignOut }: MenuProps) {
  const ref = useRef<HTMLDialogElement>(null)
  const [scale, setScale] = useUiScale()
  const [node, setNode] = useState<{ name: string; readOnly: boolean }>()

  useEffect(() => {
    ref.current?.showModal()
    // Informative only: the menu works without it.
    Promise.all([api.accessUrls(), api.configStatus()]).then(
      ([access, status]) => setNode({ name: access.node_name, readOnly: !!status.read_only }),
      () => {},
    )
  }, [])

  // close() first, so that focus returns to the menu button.
  const close = () => ref.current?.close()

  return (
    <dialog ref={ref} className="popover" aria-labelledby="menu-title" onClose={onClose} onClick={(e) => e.target === e.currentTarget && close()}>
      <div className="flex max-h-[inherit] flex-col">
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
        <div className="flex min-h-0 flex-col gap-3 overflow-y-auto p-3">
          {user.role === 'admin' && (
            <div className="flex flex-col gap-1.5">
              <p className="eyebrow">Missing difficulties</p>
              <DownchartSetting />
            </div>
          )}
          <div className="flex flex-col gap-1.5">
            <p className="eyebrow">UI scale</p>
            <Segmented label="UI scale" options={SCALES} value={scale} onChange={setScale} />
          </div>
          <button type="button" className="btn-secondary justify-start" data-focusable aria-haspopup="dialog" onClick={() => { close(); onPassword() }}>
            <Icon name="key" /> Change password
          </button>
          <hr className="border-line" />
          <button type="button" className="btn-secondary justify-start text-danger" data-focusable onClick={() => { close(); onSignOut() }}>
            <Icon name="logout" /> Sign out
          </button>
          <p className="text-center font-mono text-xs text-muted">Serverus v1.0</p>
        </div>
      </div>
    </dialog>
  )
}
