import Icon from '../../components/Icon'
import { t } from '../../i18n'
import type { SetlistTarget } from '../../api'

/** Shown while a game runs on the Serverus PC. Nothing is blocked by it. */
export default function GameNotice({ game = 'clone-hero' }: { game?: SetlistTarget }) {
  return (
    <div role="status" data-game-running={game} className="notice flex gap-3">
      <Icon name="warning" className="size-5 text-warning" />
      <p className="min-w-0 text-sm break-words">{t(game === 'yarg' ? 'setlists.yargRunning' : 'setlists.gameRunning')}</p>
    </div>
  )
}
