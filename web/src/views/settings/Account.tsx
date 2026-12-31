import { useState } from 'react'
import type { User } from '../../api'
import Icon from '../../components/Icon'
import PasswordDialog from '../../components/PasswordDialog'
import { t, tNode } from '../../i18n'

export default function Account({ user, onSignOut }: { user: User; onSignOut: () => void }) {
  const [changing, setChanging] = useState(false)

  return (
    <>
      <div className="card flex flex-col gap-3">
        <h3 className="eyebrow">{t('account.password')}</h3>
        <p className="text-sm text-muted">{t('account.passwordHint')}</p>
        <button type="button" className="btn-secondary justify-start" data-focusable aria-haspopup="dialog" onClick={() => setChanging(true)}>
          <Icon name="key" /> {t('account.changePassword')}
        </button>
      </div>
      <div className="card flex flex-col gap-3">
        <h3 className="eyebrow">{t('account.session')}</h3>
        <p className="text-sm text-muted">{tNode('account.signedInAs', { name: <span className="font-semibold break-all text-fg">{user.username}</span> })}</p>
        <button type="button" className="btn-secondary justify-start text-danger" data-focusable onClick={onSignOut}>
          <Icon name="logout" /> {t('header.signOut')}
        </button>
      </div>
      {changing && <PasswordDialog username={user.username} onClose={() => setChanging(false)} />}
    </>
  )
}
