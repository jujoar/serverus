import { useState } from 'react'
import type { User } from '../../api'
import Icon from '../../components/Icon'
import PasswordDialog from '../../components/PasswordDialog'

export default function Account({ user, onSignOut }: { user: User; onSignOut: () => void }) {
  const [changing, setChanging] = useState(false)

  return (
    <>
      <div className="card flex flex-col gap-3">
        <h3 className="eyebrow">Password</h3>
        <p className="text-sm text-muted">Changing it signs out your other sessions.</p>
        <button type="button" className="btn-secondary justify-start" data-focusable aria-haspopup="dialog" onClick={() => setChanging(true)}>
          <Icon name="key" /> Change password
        </button>
      </div>
      <div className="card flex flex-col gap-3">
        <h3 className="eyebrow">Session</h3>
        <p className="text-sm text-muted">Signed in as <span className="font-semibold break-all text-fg">{user.username}</span></p>
        <button type="button" className="btn-secondary justify-start text-danger" data-focusable onClick={onSignOut}>
          <Icon name="logout" /> Sign out
        </button>
      </div>
      {changing && <PasswordDialog username={user.username} onClose={() => setChanging(false)} />}
    </>
  )
}
