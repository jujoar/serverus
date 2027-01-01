import Segmented from '../../components/Segmented'
import { arrowKeys } from '../../hooks/arrowKeys'
import { useYarg } from '../../hooks/useYarg'
import { t } from '../../i18n'

const CHANNELS = ['', 'release', 'nightly'] as const

/** Where this node finds YARG and writes its playlists; admins only. */
export default function Yarg() {
  const { data, path, setPath, save, error, saved } = useYarg()
  const status = !data ? '' : !data.active_path ? 'yarg.none' : data.status === 'ok' ? 'setlistsFolder.ok' : data.status === 'missing' ? 'yarg.missing' : 'setlistsFolder.unwritable'

  return (
    <div className="card flex flex-col gap-3" data-yarg>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('yarg.title')}</h3>
        {data?.running && <span className="badge border-warning/50 text-warning">{t('yarg.running')}</span>}
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      <p className="text-sm text-muted">{t('yarg.hint')}</p>
      {data && status && (
        <>
          <p className={`text-sm font-semibold ${status === 'setlistsFolder.ok' ? 'text-success' : 'text-warning'}`}>{t(status)}</p>
          {data.active_path && <p className="text-xs break-all text-muted">{t('yarg.active', { path: data.active_path })}</p>}
          {data.installs.length > 1 && !data.path && (
            <div className="flex flex-col gap-1" onKeyDown={arrowKeys}>
              <span className="text-sm font-semibold">{t('yarg.channel')}</span>
              <Segmented label={t('yarg.channel')} options={CHANNELS.map((id) => [id, t(`yarg.channel.${id || 'auto'}`)] as const)} value={data.channel} onChange={(channel) => void save({ channel })} />
            </div>
          )}
          {data.installs.map((install) => (
            <dl key={install.channel} className="text-sm [&_dd]:break-all [&_dt]:text-muted">
              <dt>{t('yarg.dataPath', { channel: t(`yarg.channel.${install.channel}`) })}</dt>
              <dd className="font-mono text-xs">{install.data_path}</dd>
              <dt className="mt-1">{t('yarg.songFolders')}</dt>
              {install.song_folders.length === 0 && <dd>{t('yarg.noSongFolders')}</dd>}
              {install.song_folders.map((folder) => (
                <dd key={folder} className="font-mono text-xs">{folder}</dd>
              ))}
            </dl>
          ))}
          <form className="flex flex-col gap-2" onSubmit={(e) => { e.preventDefault(); void save({ path }) }}>
            <label className="field">
              {t('yarg.path')}
              <input className="input font-mono" data-focusable spellCheck={false} value={path} onChange={(e) => setPath(e.target.value)} />
            </label>
            <div className="flex flex-wrap gap-2">
              <button type="submit" className="btn-primary flex-1" data-focusable>{t('action.save')}</button>
              <button type="button" className="btn-secondary flex-1" data-focusable aria-disabled={!data.path || undefined} onClick={() => data.path && void save({ path: '' })}>{t('yarg.useDetected')}</button>
            </div>
          </form>
        </>
      )}
      {error && <p role="alert" className="notice text-sm">{error}</p>}
      <p role="status" className="sr-only">{saved && t('yarg.saved')}</p>
    </div>
  )
}
