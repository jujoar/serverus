import { useState } from 'react'
import { api, type SetlistSummary, type SetlistTarget } from '../api'
import ErrorBanner from '../components/ErrorBanner'
import { useAction } from '../hooks/usePolled'
import { useSetlists } from '../hooks/useSetlists'
import { formatNumber, t } from '../i18n'
import ConfirmDialog from './ConfirmDialog'
import FileBadge from './setlists/FileBadge'
import GameNotice from './setlists/GameNotice'
import ImportYargDialog from './setlists/ImportYargDialog'
import NameDialog from './setlists/NameDialog'
import SetlistPage from './setlists/SetlistPage'

export default function SetlistsView() {
  const { data, error, refresh } = useSetlists()
  const { busy, error: failed, run, dismiss } = useAction(refresh)
  const [open, setOpen] = useState<string>()
  const [naming, setNaming] = useState<{ list?: SetlistSummary }>() // no list: a new one
  const [doomed, setDoomed] = useState<{ id: string; name: string }>()
  const [notice, setNotice] = useState<{ text: () => string }>()
  const [importingYarg, setImportingYarg] = useState(false)
  const yarg = data?.yarg
  // Without Clone Hero here, its badges and its missing folder say nothing.
  const cloneHero = data && !(data.folder === 'missing' && yarg)

  async function remove(target: { id: string; name: string }) {
    setNotice(undefined)
    if (await run(() => api.deleteSetlist(target.id))) {
      setOpen(undefined)
      setNotice({ text: () => t('setlists.deleted', { name: target.name }) })
    }
    setDoomed(undefined)
  }

  function importFiles(source: SetlistTarget, favorites = false) {
    setNotice(undefined)
    void run(async () => {
      const { imported, skipped } = await api.importSetlists(source, favorites)
      setNotice({ text: () => [t('setlists.imported', { count: imported }), skipped.length ? t('setlists.importSkipped', { files: skipped.join(', ') }) : ''].join(' ').trim() })
    })
  }

  async function save(name: string) {
    const list = naming?.list
    if (list) await api.renameSetlist(list.id, name)
    else setOpen((await api.createSetlist(name)).id)
    setNotice(undefined)
    refresh()
  }

  const confirm = doomed && (
    <ConfirmDialog
      title={t('setlists.deleteTitle')} message={t('setlists.deleteMessage', { name: doomed.name })} busy={busy}
      onCancel={() => setDoomed(undefined)} onConfirm={() => void remove(doomed)}
    />
  )

  if (open) {
    return (
      <>
        <ErrorBanner message={failed} onDismiss={dismiss} />
        <SetlistPage id={open} onBack={() => { setOpen(undefined); refresh() }} onDelete={(name) => setDoomed({ id: open, name })} />
        {confirm}
      </>
    )
  }

  return (
    <section className="flex flex-col gap-3" aria-labelledby="setlists-title">
      <div className="flex flex-wrap items-center gap-2">
        <h2 id="setlists-title" className="mr-auto text-xl font-bold max-sm:basis-full">{t('tabs.Setlists')}</h2>
        {!!data?.importable && (
          <button type="button" className="btn-secondary px-3 text-sm max-sm:flex-1 max-sm:basis-32" data-focusable data-import-setlists aria-disabled={busy || undefined} onClick={() => !busy && importFiles('clone-hero')}>
            {t('setlists.import', { count: formatNumber(data.importable) })}
          </button>
        )}
        {!!(yarg?.importable || yarg?.favorites) && (
          <button type="button" className="btn-secondary px-3 text-sm max-sm:flex-1 max-sm:basis-32" data-focusable data-import-yarg aria-haspopup="dialog" aria-disabled={busy || undefined} onClick={() => !busy && setImportingYarg(true)}>
            {t('setlists.importYarg')}
          </button>
        )}
        {data?.writable && (
          <button type="button" className="btn-primary px-3 text-sm max-sm:flex-1 max-sm:basis-32" data-focusable data-new-setlist aria-haspopup="dialog" onClick={() => setNaming({})}>{t('setlists.new')}</button>
        )}
      </div>
      <ErrorBanner message={failed || error} onDismiss={failed ? dismiss : undefined} onRetry={refresh} />
      {data?.game_running && <GameNotice />}
      {data?.yarg_running && <GameNotice game="yarg" />}
      {cloneHero && data.folder !== 'ok' && (
        <div className="notice text-sm">
          <p>{t(data.folder === 'missing' ? 'setlists.noFolder' : 'setlists.folderUnwritable')} {t('setlists.folderSettings')}</p>
        </div>
      )}
      {yarg && yarg.folder !== 'ok' && (
        <div className="notice text-sm">
          <p>{t(yarg.folder === 'missing' ? 'setlists.noPlaylists' : 'setlists.playlistsUnwritable')} {t('setlists.folderSettings')}</p>
        </div>
      )}
      {/* Always there: a live region that appears with its text may go unread. */}
      <p role="status" className={notice ? 'break-words text-success' : 'sr-only'}>{notice?.text()}</p>
      {!data && !error && <p>{t('common.loading')}</p>}
      {data?.setlists.length === 0 && (
        <p className="card text-muted">{t(data.writable ? 'setlists.emptyHint' : 'setlists.empty')}</p>
      )}
      <ul className="flex flex-col gap-2" aria-label={t('tabs.Setlists')}>
        {data?.setlists.map((list) => (
          <li key={list.id} className="card flex flex-wrap items-center gap-2 p-3" data-row tabIndex={-1}>
            <button type="button" className="btn-ghost min-w-0 flex-1 basis-40 flex-col items-start gap-0.5 px-2 py-1 text-left text-fg" data-focusable data-open-setlist aria-label={t('setlists.open', { name: list.name })} onClick={() => { setNotice(undefined); setOpen(list.id) }}>
              <span className="max-w-full text-lg break-words">{list.name}</span>
              <span className="text-sm font-normal text-muted">{t('setlists.count', { count: list.count })}</span>
            </button>
            <span className="flex flex-wrap gap-1 empty:hidden">
              {cloneHero && <FileBadge file={list.file} game="clone-hero" />}
              {list.yarg_file && <FileBadge file={list.yarg_file} game="yarg" />}
            </span>
            {data.writable && (
              <div className="ml-auto flex gap-2">
                <button type="button" className="btn-secondary min-h-11 px-3 text-sm" data-focusable aria-label={t('setlists.renameNamed', { name: list.name })} onClick={() => setNaming({ list })}>{t('setlists.rename')}</button>
                <button type="button" className="btn-secondary min-h-11 px-3 text-sm text-danger" data-focusable data-quick-delete aria-label={t('action.deleteNamed', { name: list.name })} onClick={() => setDoomed(list)}>{t('action.delete')}</button>
              </div>
            )}
          </li>
        ))}
      </ul>
      {data && !data.writable && <p className="text-sm text-muted">{t('setlists.readOnly')}</p>}
      {importingYarg && yarg && (
        <ImportYargDialog playlists={yarg.importable} favorites={yarg.favorites} onClose={() => setImportingYarg(false)} onImport={(favorites) => importFiles('yarg', favorites)} />
      )}
      {naming && (
        <NameDialog
          title={t(naming.list ? 'setlists.renameTitle' : 'setlists.new')} initial={naming.list?.name}
          confirmLabel={t(naming.list ? 'action.save' : 'setlists.create')} onClose={() => setNaming(undefined)} onSave={save}
        />
      )}
      {confirm}
    </section>
  )
}
