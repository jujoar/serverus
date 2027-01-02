import { useRef, useState } from 'react'
import type { User } from '../api'
import { useModal } from '../hooks/useModal'
import { useNodeInfo } from '../hooks/useNodeInfo'
import type { Tab } from '../hooks/useShellNav'
import { dismiss } from '../hooks/motion'
import { t, tValue } from '../i18n'
import Icon from './Icon'
import ModalHeader from './ModalHeader'

interface Props {
  user: User
  views: readonly Tab[] // all of this user's, pinned to the bar or not
  current?: Tab // unset while Settings covers it
  pending: Partial<Record<Tab, number>>
  onShow: (view: Tab) => void
  onPhone: () => void
  onGames?: () => void // set while there are games to start
  gameRunning?: boolean
  onSettings: () => void
  onSignOut: () => void
}

/** The app's menu: the way to every view, whatever the bar holds. */
export default function AccountMenu(props: Props) {
  const [open, setOpen] = useState(false)

  return (
    <>
      <button className="icon-btn" data-focusable data-menu aria-label={t('header.menu')} title={t('header.menu')} aria-haspopup="dialog" aria-expanded={open} aria-controls={open ? 'account-menu' : undefined} onClick={() => setOpen(true)}>
        <Icon name="menu" />
      </button>
      {open && <Menu {...props} onClose={() => setOpen(false)} />}
    </>
  )
}

function Menu({ user, views, current, pending, onShow, onPhone, onGames, gameRunning, onSettings, onSignOut, onClose }: Props & { onClose: () => void }) {
  // The D-pad starts where the user is.
  const here = useRef<HTMLButtonElement>(null)
  const ref = useModal(here)
  const node = useNodeInfo()

  // close() first, so that focus returns to the menu button.
  const close = () => ref.current?.close()
  const pick = (action: () => void) => () => {
    close()
    action()
  }

  return (
    <dialog ref={ref} id="account-menu" className="popover overflow-y-auto" aria-modal="true" aria-label={t('header.menu')} onClose={onClose} onClick={(e) => e.target === e.currentTarget && dismiss(e.currentTarget)}>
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
      <nav className="grid grid-cols-2 gap-2 border-b border-line p-3 min-[23rem]:[@media(max-height:34rem)]:grid-cols-3" aria-label={t('nav.views')} data-views>
        {views.map((view) => (
          <button key={view} ref={view === (current ?? views[0]) ? here : undefined} type="button" className="btn-secondary min-w-0 justify-start px-2 text-left text-sm aria-[current=page]:border-accent aria-[current=page]:text-accent" data-focusable data-view={view} aria-current={current === view ? 'page' : undefined} onClick={pick(() => onShow(view))}>
            <Icon name={view} className="size-5 shrink-0" />
            <span className="min-w-0 break-words">{t(`tabs.${view}`)}</span>
            {(pending[view] ?? 0) > 0 && (
              <>
                <span className="ml-auto size-2.5 shrink-0 rounded-full bg-badge-alert" aria-hidden />
                <span className="sr-only"> {t('common.actionNeeded')}</span>
              </>
            )}
          </button>
        ))}
      </nav>
      {/* Two abreast, so that a handheld screen holds the menu without scrolling. */}
      <div className="grid grid-cols-2 gap-2 p-3">
        {/* In the header where it has room, which the games button takes some of. */}
        <button type="button" className={`btn-secondary min-w-0 justify-start px-2 text-left text-sm ${onGames ? 'min-[26rem]:hidden' : 'min-[23rem]:hidden'}`} data-focusable aria-haspopup="dialog" onClick={pick(onPhone)}>
          <Icon name="phone" /> {t('header.phone')}
        </button>
        {onGames && (
          <button type="button" className="btn-secondary min-w-0 justify-start px-2 text-left text-sm min-[24rem]:hidden" data-focusable data-games aria-haspopup="dialog" onClick={pick(onGames)}>
            <Icon name="gamepad" /> {t('launcher.open')}
            {gameRunning && <span className="badge ml-auto border-success/50 text-success">{t('launcher.running')}</span>}
          </button>
        )}
        <button type="button" className="btn-secondary min-w-0 justify-start px-2 text-left text-sm" data-focusable onClick={pick(onSettings)}>
          <Icon name="settings" /> {t('header.settings')}
        </button>
        <button type="button" className="btn-secondary min-w-0 justify-start px-2 text-left text-sm text-danger" data-focusable onClick={pick(onSignOut)}>
          <Icon name="logout" /> {t('header.signOut')}
        </button>
      </div>
    </dialog>
  )
}
