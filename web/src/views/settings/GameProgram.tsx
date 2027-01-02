import type { Game } from '../../api'
import Icon from '../../components/Icon'
import { useLauncherSettings, useRescan, type Launcher } from '../../hooks/useLauncher'
import { t } from '../../i18n'
import LauncherGame from './LauncherGame'

/** Where one game's program is on the Serverus PC, and whether it runs. */
export default function GameProgram({ game, launcher }: { game: Game; launcher: Launcher }) {
  const { error, saved, save } = useLauncherSettings(launcher)
  const scan = useRescan(launcher)
  const data = launcher.data
  if (!data) return launcher.error ? <p role="alert" className="notice text-sm">{launcher.error}</p> : null
  const found = data.games.find((g) => g.id === game)
  if (!data.supported || !found) return null

  return (
    <div className="card flex flex-col gap-3" data-program={game}>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('launcher.program')}</h3>
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      <LauncherGame game={found} save={save} />
      <button type="button" className="btn-secondary" data-focusable data-rescan aria-label={t('launcher.rescanFor', { game: found.name })} aria-disabled={scan.busy || undefined} onClick={() => void scan.rescan()}>
        <Icon name="refresh" /> {t('launcher.rescan')}
      </button>
      <p role="status" className="text-sm text-muted empty:hidden">{scan.done && t('launcher.rescanned')}</p>
      {!data.enabled && <p className="text-sm text-muted">{t('launcher.offHint')}</p>}
      {(error || scan.error) && <p role="alert" className="notice text-sm">{error || scan.error}</p>}
      <p role="status" className="sr-only">{saved && t('launcher.saved')}</p>
    </div>
  )
}
