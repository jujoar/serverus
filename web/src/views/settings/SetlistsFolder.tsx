import { useSetlistsFolder } from '../../hooks/useSetlistsFolder'
import { t } from '../../i18n'

/** The folder this node writes setlists to; admins only. */
export default function SetlistsFolder() {
  const { data, path, setPath, save, error, saved } = useSetlistsFolder()

  return (
    <div className="card flex flex-col gap-3" data-setlists-folder>
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="eyebrow mr-auto">{t('setlistsFolder.title')}</h3>
        <span className="badge">{t('common.thisNode')}</span>
      </div>
      <p className="text-sm text-muted">{t('setlistsFolder.hint')}</p>
      {data && (
        <>
          <p className={`text-sm font-semibold ${data.status === 'ok' ? 'text-success' : 'text-warning'}`}>{t(`setlistsFolder.${data.status}`)}</p>
          <form className="flex flex-col gap-2" onSubmit={(e) => { e.preventDefault(); void save(path) }}>
            <label className="field">
              {t('setlistsFolder.path')}
              <input className="input font-mono" data-focusable spellCheck={false} placeholder={data.default_path} value={path} onChange={(e) => setPath(e.target.value)} />
            </label>
            {data.default_path && <p className="text-xs break-all text-muted">{t('scoredata.default', { path: data.default_path })}</p>}
            <div className="flex flex-wrap gap-2">
              <button type="submit" className="btn-primary flex-1" data-focusable>{t('action.save')}</button>
              <button type="button" className="btn-secondary flex-1" data-focusable aria-disabled={!data.path || undefined} onClick={() => data.path && void save('')}>{t('scoredata.useDefault')}</button>
            </div>
          </form>
        </>
      )}
      {error && <p role="alert" className="notice text-sm">{error}</p>}
      <p role="status" className="sr-only">{saved && t('setlistsFolder.saved')}</p>
    </div>
  )
}
