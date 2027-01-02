import { useRef } from 'react'
import type { LauncherGame } from '../api'
import { launchable, useLaunch, type Launcher } from '../hooks/useLauncher'
import { useModal } from '../hooks/useModal'
import { dismiss } from '../hooks/motion'
import { t } from '../i18n'
import Icon from './Icon'
import ModalHeader from './ModalHeader'

interface Props {
  launcher: Launcher
  open: boolean
  onOpen: () => void
  onClose: () => void
}

/**
 * The header button that starts games; nothing unless the launcher is on here
 * and has one. On the narrowest screens the account menu opens it instead.
 */
export default function LaunchControl({ launcher, open, onOpen, onClose }: Props) {
  const games = launchable(launcher.data)
  if (!games.length) return null
  const running = games.filter((g) => g.running)
  const label = running.length ? t('launcher.openRunning', { games: running.map((g) => g.name).join(', ') }) : t('launcher.open')

  return (
    <>
      <button type="button" className="icon-btn max-[24rem]:hidden" data-focusable data-launcher-button aria-label={label} title={label} aria-haspopup="dialog" aria-expanded={open} aria-controls={open ? 'launcher-menu' : undefined} onClick={onOpen}>
        <Icon name="gamepad" />
        {running.length > 0 && <span data-running className="absolute top-1 right-1 size-2.5 rounded-full border border-page bg-success" aria-hidden />}
      </button>
      {open && <Menu launcher={launcher} games={games} onClose={onClose} />}
    </>
  )
}

function Menu({ launcher, games, onClose }: { launcher: Launcher; games: LauncherGame[]; onClose: () => void }) {
  const first = useRef<HTMLButtonElement>(null)
  const ref = useModal(first)
  const { busy, message, error, launch } = useLaunch(launcher)
  const close = () => ref.current?.close()

  return (
    <dialog ref={ref} id="launcher-menu" className="popover" aria-modal="true" aria-labelledby="launcher-title" onClose={onClose} onClick={(e) => e.target === e.currentTarget && dismiss(e.currentTarget)}>
      <div className="flex max-h-[inherit] flex-col">
        <div className="border-b border-line p-3">
          <ModalHeader id="launcher-title" title={t('launcher.title')} onClose={close} />
          <p className="mt-1 text-sm text-muted">{t('launcher.onPc')}</p>
        </div>
        <div className="flex min-h-0 flex-col gap-2 overflow-y-auto p-3">
          {games.map((game, i) => (
            <button key={game.id} ref={i === 0 ? first : undefined} type="button" className={`${game.running ? 'btn-secondary' : 'btn-primary'} justify-between`} data-focusable data-game={game.id} aria-disabled={busy || undefined} onClick={() => void launch(game)}>
              <span className="min-w-0 break-words">{t(game.running ? 'launcher.show' : 'launcher.start', { game: game.name })}</span>
              {game.running && <span className="badge shrink-0 border-success/50 text-success">{t('launcher.running')}</span>}
            </button>
          ))}
          <p role="status" className="text-sm empty:hidden">{message}</p>
          {error && <p role="alert" className="notice text-sm">{error}</p>}
        </div>
      </div>
    </dialog>
  )
}
