import Icon from '../../components/Icon'
import { t } from '../../i18n'

/** Shown while Clone Hero runs on the Serverus PC. Nothing is blocked by it. */
export default function GameNotice() {
  return (
    <div role="status" data-game-running className="notice flex gap-3">
      <Icon name="warning" className="size-5 text-warning" />
      <p className="min-w-0 text-sm break-words">{t('setlists.gameRunning')}</p>
    </div>
  )
}
