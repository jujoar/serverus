import { useEffect, useState } from 'react'
import { codeText, type LauncherChange, type LauncherGame as Game } from '../../api'
import { pathChange } from '../../hooks/useLauncher'
import { t } from '../../i18n'

/** One game: whether it can be started, and where its program is. */
export default function LauncherGame({ game, save }: { game: Game; save: (change: LauncherChange) => Promise<void> }) {
  const [path, setPath] = useState(game.path)
  // Only a save changes it, so polling leaves what is being typed alone.
  useEffect(() => setPath(game.path), [game.path])
  const [state, tone] = game.running ? (['launcher.running', 'border-success/50 text-success'] as const) : game.available ? (['launcher.ready', 'border-success/50 text-success'] as const) : (['launcher.missing', 'border-warning/50 text-warning'] as const)

  return (
    <form className="flex flex-col gap-2" data-launcher-game={game.id} onSubmit={(e) => { e.preventDefault(); void save(pathChange(game.id, path)) }}>
      <div className="flex flex-wrap items-center gap-2">
        <h4 className="mr-auto font-semibold">{game.name}</h4>
        <span className={`badge ${tone}`}>{t(state)}</span>
      </div>
      <p className="text-xs break-all text-muted">{game.detected_path ? t('launcher.detected', { path: game.detected_path }) : t('launcher.notDetected', { file: game.exe })}</p>
      {game.error && <p className="text-sm font-semibold text-warning">{codeText(game.error) ?? game.error}</p>}
      <label className="field">
        {t('launcher.path', { file: game.exe })}
        <input className="input font-mono" data-focusable spellCheck={false} placeholder={game.detected_path} value={path} onChange={(e) => setPath(e.target.value)} />
      </label>
      <div className="flex flex-wrap gap-2">
        <button type="submit" className="btn-secondary flex-1" data-focusable aria-label={t('launcher.savePath', { game: game.name })}>{t('action.save')}</button>
        <button type="button" className="btn-secondary flex-1" data-focusable aria-label={t('launcher.useDetectedFor', { game: game.name })} aria-disabled={!game.path || undefined} onClick={() => game.path && void save(pathChange(game.id, ''))}>{t('launcher.useDetected')}</button>
      </div>
    </form>
  )
}
